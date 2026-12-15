package redshift

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/markusressel/system-control/internal/configuration"
	"github.com/markusressel/system-control/internal/daemon"
	"github.com/markusressel/system-control/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fadingDaemon makes this test process act as the daemon, with a brightness range of 0.1 to
// 1.0 that is faded across in duration, and fast fade ticks. It returns the brightness values
// redshift was run with, in order.
func fadingDaemon(t *testing.T, duration time.Duration) func() []float64 {
	var mu sync.Mutex
	var applied []float64
	pattern := regexp.MustCompile(`-b (\S+)`)

	fakeDisplays(t)
	restore := util.SetRunner(func(ctx context.Context, command string, args ...string) (string, error) {
		if command == "xrandr" && len(args) == 1 && args[0] == "--listmonitors" {
			return "Monitors: 2\n 0: +*DP-1 3840/600x2160/340+0+0  DP-1\n 1: +DP-2 3840/600x2160/340+3840+0  DP-2", nil
		}
		if m := pattern.FindStringSubmatch(strings.Join(args, " ")); command == "redshift" && m != nil {
			value, _ := strconv.ParseFloat(m[1], 64)
			mu.Lock()
			applied = append(applied, value)
			mu.Unlock()
		}
		return "", nil
	})
	t.Cleanup(restore)

	previousConfig := configuration.CurrentConfig
	configuration.CurrentConfig.Redshift.Brightness.MinimumBrightness = 0.1
	configuration.CurrentConfig.Redshift.Brightness.MaximumBrightness = 1.0
	configuration.CurrentConfig.Redshift.BrightnessFadeDuration = duration
	previousTick, previousInDaemon := fadeTick, inDaemon
	fadeTick = 5 * time.Millisecond
	inDaemon = func() bool { return true }
	t.Cleanup(func() {
		waitForFades(t)
		configuration.CurrentConfig = previousConfig
		fadeTick, inDaemon = previousTick, previousInDaemon
	})

	return func() []float64 {
		mu.Lock()
		defer mu.Unlock()
		return append([]float64(nil), applied...)
	}
}

func waitForFades(t *testing.T) {
	done := make(chan struct{})
	go func() {
		fader.running.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("fades did not end")
	}
}

// setLocked changes the brightness like an op does: with the redshift lock held.
func setLocked(t *testing.T, d util.DisplayInfo, value float64) {
	unlock, err := daemon.AcquireLock(LockName)
	require.NoError(t, err)
	defer unlock()
	require.NoError(t, SetBrightness(d, value))
}

func assertMonotonic(t *testing.T, values []float64, rising bool) {
	for i := 1; i < len(values); i++ {
		if rising {
			assert.GreaterOrEqual(t, values[i], values[i-1], "step %d of %v", i, values)
		} else {
			assert.LessOrEqual(t, values[i], values[i-1], "step %d of %v", i, values)
		}
	}
}

func TestFadeCurve_DurationGrowsWithTheRootOfTheDistance(t *testing.T) {
	start := time.Unix(1000, 0)
	for _, tc := range []struct {
		name     string
		from, to float64
		want     time.Duration
	}{
		{"whole range", 1.0, 0.1, time.Second},
		{"a tenth", 0.5, 0.59, 316 * time.Millisecond},
		{"a hundredth", 0.5, 0.509, 100 * time.Millisecond},
		{"nothing", 0.5, 0.5, 0},
	} {
		c := newFadeCurve(start, tc.from, 0, tc.to, time.Second, 0.9)
		assert.InDelta(t, tc.want.Seconds(), c.duration.Seconds(), 0.001, tc.name)
	}
}

func TestFadeCurve_EasesInAndOut(t *testing.T) {
	start := time.Unix(1000, 0)
	c := newFadeCurve(start, 1.0, 0, 0.1, time.Second, 0.9)

	position, velocity := c.at(start)
	assert.Equal(t, 1.0, position)
	assert.Zero(t, velocity, "starts at rest")

	position, velocity = c.at(start.Add(500 * time.Millisecond))
	assert.InDelta(t, 0.55, position, 1e-9, "halfway at half the time")
	assert.InDelta(t, -1.35, velocity, 1e-9, "fastest in the middle")

	early, _ := c.at(start.Add(100 * time.Millisecond))
	assert.Less(t, 1.0-early, 0.9*0.1, "slower than linear at the start")

	position, velocity = c.at(start.Add(time.Second))
	assert.Equal(t, 0.1, position)
	assert.Zero(t, velocity, "comes to rest")
}

func TestFadeCurve_RetargetKeepsPositionAndSpeed(t *testing.T) {
	start := time.Unix(1000, 0)
	for _, tc := range []struct {
		name string
		to   float64
	}{
		{"further on", 0.1},
		{"turning back", 0.9},
		{"just ahead", 0.48},
	} {
		first := newFadeCurve(start, 0.8, 0, 0.2, time.Second, 0.9)
		turn := start.Add(400 * time.Millisecond)
		position, velocity := first.at(turn)
		second := newFadeCurve(turn, position, velocity, tc.to, time.Second, 0.9)

		p, v := second.at(turn)
		assert.InDelta(t, position, p, 1e-9, tc.name)
		assert.InDelta(t, velocity, v, 1e-9, tc.name)

		// never past the target, and it arrives
		low, high := min(position, tc.to), max(position, tc.to)
		if velocity*(tc.to-position) < 0 {
			// it has to stop before it can turn, which takes it a little further first
			overrun := velocity * second.duration.Seconds() * 4 / 27
			low, high = min(low, position+overrun), max(high, position+overrun)
		}
		for ms := 0; ms <= int(second.duration.Milliseconds()); ms += 5 {
			p, _ := second.at(turn.Add(time.Duration(ms) * time.Millisecond))
			assert.GreaterOrEqual(t, p, low-1e-9, "%s at %dms", tc.name, ms)
			assert.LessOrEqual(t, p, high+1e-9, "%s at %dms", tc.name, ms)
		}
		p, v = second.at(turn.Add(second.duration))
		assert.Equal(t, tc.to, p, tc.name)
		assert.Zero(t, v, tc.name)
	}
}

func TestFadeCurve_FasterThanPlannedArrivesSoonerWithoutOvershoot(t *testing.T) {
	start := time.Unix(1000, 0)
	// moving at -2/s, 0.02 before the target: 3*0.02/2 = 30ms instead of ~150ms
	c := newFadeCurve(start, 0.5, -2, 0.48, time.Second, 0.9)
	assert.InDelta(t, 0.03, c.duration.Seconds(), 1e-9)
	previous := 0.5
	for ms := 0; ms <= 30; ms++ {
		p, _ := c.at(start.Add(time.Duration(ms) * time.Millisecond))
		assert.LessOrEqual(t, p, previous+1e-12, "monotonic at %dms", ms)
		assert.GreaterOrEqual(t, p, 0.48-1e-9, "not past the target at %dms", ms)
		previous = p
	}
}

func TestSetBrightness_OutsideTheDaemonAtOnce(t *testing.T) {
	applied := fadingDaemon(t, time.Second)
	inDaemon = func() bool { return false }
	dp1 := util.DisplayInfo{Name: "DP-1"}

	setLocked(t, dp1, 0.3)
	assert.Equal(t, []float64{0.3}, applied())
	assert.Equal(t, 0.3, LastBrightness(dp1))
}

func TestSetBrightness_NoDurationAtOnce(t *testing.T) {
	applied := fadingDaemon(t, 0)
	dp1 := util.DisplayInfo{Name: "DP-1"}

	setLocked(t, dp1, 0.3)
	assert.Equal(t, []float64{0.3}, applied())
}

func TestSetBrightness_FadesInTheBackground(t *testing.T) {
	applied := fadingDaemon(t, 200*time.Millisecond)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	setLocked(t, dp1, 0.3)
	assert.Equal(t, 0.3, BrightnessTarget(dp1), "relative changes start from the target")
	waitForFades(t)

	values := applied()[1:]
	assert.Greater(t, len(values), 3, "fades in steps: %v", values)
	assertMonotonic(t, values, false)
	assert.Equal(t, 0.3, values[len(values)-1])
	assert.Equal(t, 0.3, LastBrightness(dp1))
	assert.Equal(t, 0.3, BrightnessTarget(dp1))
}

func TestSetBrightness_RetargetContinuesFromWhereItIs(t *testing.T) {
	applied := fadingDaemon(t, 400*time.Millisecond)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	setLocked(t, dp1, 0.1)
	require.Eventually(t, func() bool { return LastBrightness(dp1) < 0.8 }, 5*time.Second, time.Millisecond)
	setLocked(t, dp1, 1.0)
	waitForFades(t)

	values := applied()[1:]
	lowest := 0
	for i, v := range values {
		if v < values[lowest] {
			lowest = i
		}
	}
	assert.Greater(t, values[lowest], 0.1, "turned back before the first target: %v", values)
	assertMonotonic(t, values[:lowest+1], false)
	assertMonotonic(t, values[lowest:], true)
	assert.Equal(t, 1.0, LastBrightness(dp1))
}

func TestSetBrightness_StepsDuringAFadeAddUp(t *testing.T) {
	fadingDaemon(t, time.Second)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	for range 3 {
		_, err := brightnessChannel.apply(dp1, -0.1, true)
		require.NoError(t, err)
	}
	assert.InDelta(t, 0.7, BrightnessTarget(dp1), 1e-9)
	waitForFades(t)
	assert.InDelta(t, 0.7, LastBrightness(dp1), 1e-9)
}

func TestSetBrightness_BlackoutDuringAFadeStaysBlack(t *testing.T) {
	applied := fadingDaemon(t, 400*time.Millisecond)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	setLocked(t, dp1, 0.2)
	require.Eventually(t, func() bool { return LastBrightness(dp1) < 0.9 }, 5*time.Second, time.Millisecond)
	unlock, err := daemon.AcquireLock(LockName)
	require.NoError(t, err)
	require.NoError(t, SetBlackout(dp1, true))
	unlock()
	waitForFades(t)
	count := len(applied())

	assert.True(t, BlackedOut(dp1))
	assert.Equal(t, 0.2, LastBrightness(dp1), "the target is kept for the way back")
	time.Sleep(20 * time.Millisecond)
	assert.Len(t, applied(), count, "no step after the blackout")
}

func TestSetBrightness_EndingABlackoutIsAtOnce(t *testing.T) {
	applied := fadingDaemon(t, time.Second)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))
	require.NoError(t, SetBlackout(dp1, true))

	setLocked(t, dp1, 0.4)
	assert.False(t, BlackedOut(dp1))
	assert.Equal(t, []float64{1.0, 0.4}, applied())
}

func TestSetBrightness_AnotherWriterStopsTheFade(t *testing.T) {
	fadingDaemon(t, 400*time.Millisecond)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	setLocked(t, dp1, 0.1)
	require.Eventually(t, func() bool { return LastBrightness(dp1) < 0.9 }, 5*time.Second, time.Millisecond)
	// a CLI run without the daemon sets it directly
	unlock, err := daemon.AcquireLock(LockName)
	require.NoError(t, err)
	require.NoError(t, Apply(dp1, -1, 0.95, -1))
	unlock()
	waitForFades(t)

	assert.Equal(t, 0.95, LastBrightness(dp1))
}

func TestSetBrightness_InstantWithoutFade(t *testing.T) {
	tests := []struct {
		name string
		// setup runs with the redshift lock held, the brightness being 1.0
		setup   func(t *testing.T, d util.DisplayInfo)
		value   float64
		daemon  bool
		wantOut string
		// wantRuns is the number of redshift runs after the setup
		wantRuns int
	}{
		{name: "in the daemon without a fade", daemon: true, value: 0.3, wantOut: "0.30", wantRuns: 1},
		{name: "without the daemon", daemon: false, value: 0.3, wantOut: "0.30", wantRuns: 1},
		{
			name: "ends a fade towards another value", daemon: true, value: 0.5, wantOut: "0.50", wantRuns: 1,
			setup: func(t *testing.T, d util.DisplayInfo) { require.NoError(t, SetBrightness(d, 0.1)) },
		},
		{
			name: "ends a fade towards the same value", daemon: true, value: 0.1, wantOut: "0.10", wantRuns: 1,
			setup: func(t *testing.T, d util.DisplayInfo) { require.NoError(t, SetBrightness(d, 0.1)) },
		},
		{
			name: "ends a blackout", daemon: true, value: 1.0, wantOut: "1.00", wantRuns: 1,
			setup: func(t *testing.T, d util.DisplayInfo) { require.NoError(t, SetBlackout(d, true)) },
		},
		{name: "same value does nothing", daemon: true, value: 1.0, wantOut: "1.00", wantRuns: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			applied := fadingDaemon(t, 10*time.Second)
			inDaemon = func() bool { return tt.daemon }
			dp1 := util.DisplayInfo{Name: "DP-1"}
			require.NoError(t, Apply(dp1, -1, 1.0, -1))
			var before int
			var out []string
			func() {
				unlock, err := daemon.AcquireLock(LockName)
				require.NoError(t, err)
				defer unlock()
				if tt.setup != nil {
					tt.setup(t, dp1)
				}
				before = len(applied())

				out, err = setBrightness("DP-1", tt.value, "%.2f", false)
				require.NoError(t, err)
				assert.False(t, fading(dp1), "no fade runs")
			}()
			assert.Equal(t, []string{tt.wantOut}, out)
			assert.Equal(t, tt.value, LastBrightness(dp1))
			assert.Equal(t, tt.value, BrightnessTarget(dp1))

			// the ended fade does not move the brightness any more
			waitForFades(t)
			assert.Len(t, applied(), before+tt.wantRuns)
		})
	}
}

func TestSetBrightness_WithFadeFades(t *testing.T) {
	applied := fadingDaemon(t, 200*time.Millisecond)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	func() {
		unlock, err := daemon.AcquireLock(LockName)
		require.NoError(t, err)
		defer unlock()
		out, err := setBrightness("DP-1", 0.3, "%.2f", true)
		require.NoError(t, err)
		assert.Equal(t, []string{"0.30"}, out, "prints the target")
		assert.True(t, fading(dp1))
	}()
	waitForFades(t)

	assert.Greater(t, len(applied()), 3, "fades in steps: %v", applied())
	assert.Equal(t, 0.3, LastBrightness(dp1))
}

func TestStep_WithoutFadeIsAtOnce(t *testing.T) {
	applied := fadingDaemon(t, time.Second)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	line, err := brightnessChannel.apply(dp1, -0.1, false)
	require.NoError(t, err)
	waitForFades(t)

	assert.Equal(t, "0.90", line)
	// one apply, no steps of a fade in between
	assert.Equal(t, []float64{1.0, 0.9}, applied())
	assert.InDelta(t, 0.9, LastBrightness(dp1), 1e-9)
}

func TestStep_WithoutFadeEndsARunningFade(t *testing.T) {
	fadingDaemon(t, time.Second)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, -1, 1.0, -1))

	_, err := brightnessChannel.apply(dp1, -0.5, true)
	require.NoError(t, err)
	// from the target of the fade, at once
	_, err = brightnessChannel.apply(dp1, -0.1, false)
	require.NoError(t, err)
	waitForFades(t)

	assert.InDelta(t, 0.4, LastBrightness(dp1), 1e-9)
	assert.False(t, fading(dp1))
}
