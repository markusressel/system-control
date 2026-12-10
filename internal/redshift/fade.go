package redshift

import (
	"log"
	"math"
	"sync"
	"time"

	"github.com/markusressel/system-control/internal/configuration"
	"github.com/markusressel/system-control/internal/daemon"
	"github.com/markusressel/system-control/internal/util"
)

// fadeTick is how often a running fade moves the brightness. Applying spawns redshift, so
// a step may take longer: the position follows the clock, slow steps are just larger.
var fadeTick = 40 * time.Millisecond

// inDaemon reports whether this process is the daemon, which keeps fades running.
var inDaemon = daemon.Running

// now is the clock of the fades.
var now = time.Now

// fadeLockWait bounds how long a fade step waits for the redshift lock before it tries again.
var fadeLockWait = time.Second

// fadeTolerance is how far the stored brightness may be from the one the fade applied last
// before the fade assumes somebody else set it and stops.
const fadeTolerance = 0.005

// fade moves the brightness of one display along a curve to its target.
type fade struct {
	display util.DisplayInfo
	// current is the brightness the fade applied last
	current float64
	// curve is the way to the target, a new change replaces it
	curve fadeCurve
}

// fader runs the brightness fades of the daemon, one per display.
var fader = struct {
	mu    sync.Mutex
	fades map[string]*fade
	// running counts the goroutines of the fades
	running sync.WaitGroup
}{fades: map[string]*fade{}}

// fadeDuration is how long a fade over the whole configured brightness range takes, see
// newFadeCurve for shorter ones. 0 sets the brightness at once.
func fadeDuration() time.Duration {
	return max(configuration.Get().Redshift.BrightnessFadeDuration, 0)
}

// brightnessSpan is the size of the configured brightness range.
func brightnessSpan() float64 {
	config := configuration.Get().Redshift.Brightness
	return config.MaximumBrightness - config.MinimumBrightness
}

// BrightnessTarget returns the brightness the display is fading to, or the last applied one
// if it doesn't fade. Relative changes start from it, so steps during a fade add up.
func BrightnessTarget(display util.DisplayInfo) float64 {
	fader.mu.Lock()
	defer fader.mu.Unlock()
	if f, ok := fader.fades[display.Name]; ok {
		return f.curve.to
	}
	return LastBrightness(display)
}

// SetBrightness changes the brightness of the display to value (already clamped). The daemon
// fades to it in the background (see newFadeCurve) and returns at once; a fade that is
// already running turns towards the new value from where it is, at the speed it has.
// Everywhere else, and to end a blackout, the brightness is set at once. The caller holds
// the redshift lock.
func SetBrightness(display util.DisplayInfo, value float64) error {
	duration := fadeDuration()
	if !inDaemon() || duration == 0 || BlackedOut(display) {
		stopFade(display)
		return Apply(display, -1, value, -1)
	}

	fader.mu.Lock()
	defer fader.mu.Unlock()
	t := now()
	if f, ok := fader.fades[display.Name]; ok {
		position, velocity := f.curve.at(t)
		f.curve = newFadeCurve(t, position, velocity, value, duration, brightnessSpan())
		return nil
	}
	current := LastBrightness(display)
	if current == value {
		return nil
	}
	f := &fade{display: display, current: current, curve: newFadeCurve(t, current, 0, value, duration, brightnessSpan())}
	fader.fades[display.Name] = f
	fader.running.Go(f.run)
	return nil
}

// SetBrightnessNow changes the brightness of the display to value (already clamped) at once,
// also in the daemon, and ends a fade that runs for the display: the new value wins. The caller
// holds the redshift lock.
func SetBrightnessNow(display util.DisplayInfo, value float64) error {
	stopFade(display)
	return Apply(display, -1, value, -1)
}

// fading reports whether a fade runs for the display.
func fading(display util.DisplayInfo) bool {
	fader.mu.Lock()
	defer fader.mu.Unlock()
	_, ok := fader.fades[display.Name]
	return ok
}

// stopFade ends a running fade of the display where it is.
func stopFade(display util.DisplayInfo) {
	fader.mu.Lock()
	defer fader.mu.Unlock()
	delete(fader.fades, display.Name)
}

// run moves the brightness step by step until it reaches the target, or until somebody else
// (a blackout, a CLI run without the daemon) took over the brightness.
func (f *fade) run() {
	ticker := time.NewTicker(fadeTick)
	defer ticker.Stop()
	for range ticker.C {
		if !f.step() {
			return
		}
	}
}

// step moves the brightness to where the curve is now and reports whether the fade goes on.
func (f *fade) step() bool {
	unlock, ok, err := daemon.AcquireLockWithin(LockName, fadeLockWait)
	if err != nil || !ok {
		if err != nil {
			log.Printf("brightness fade of %s: %v", f.display.Name, err)
		}
		return f.active()
	}
	defer unlock()

	fader.mu.Lock()
	if fader.fades[f.display.Name] != f {
		fader.mu.Unlock()
		return false
	}
	target := f.curve.to
	stored := LastBrightness(f.display)
	if math.Abs(stored-f.current) > fadeTolerance || BlackedOut(f.display) {
		// somebody else set the brightness meanwhile, or a blackout keeps the display black:
		// keep only the target for the way back, never show it
		delete(fader.fades, f.display.Name)
		fader.mu.Unlock()
		if BlackedOut(f.display) {
			if err := saveLastSetBrightness(f.display, target); err != nil {
				log.Printf("brightness fade of %s: %v", f.display.Name, err)
			}
			daemon.Notify("display.")
		}
		return false
	}

	position, _ := f.curve.at(now())
	done := position == target
	next := ClampBrightnessToConfig(position)
	if done {
		delete(fader.fades, f.display.Name)
	}
	fader.mu.Unlock()

	if next != f.current {
		if err := Apply(f.display, -1, next, -1); err != nil {
			log.Printf("brightness fade of %s: %v", f.display.Name, err)
			stopFade(f.display)
			return false
		}
		f.current = next
	}
	return !done
}

// active reports whether the fade is still the one of its display.
func (f *fade) active() bool {
	fader.mu.Lock()
	defer fader.mu.Unlock()
	return fader.fades[f.display.Name] == f
}

// fadeCurve is one way of a fade: a cubic from a position and speed to a target where it
// comes to rest. It eases in and out, and a new target changes direction without a jump.
type fadeCurve struct {
	start    time.Time
	from     float64
	velocity float64 // per second, at start
	to       float64
	duration time.Duration
}

// newFadeCurve plans the way from `from` (moving at velocity per second) to `to`.
//
// It takes fullDuration for the whole range (span) and the square root of the share for
// less: a tenth of the range takes about a third of fullDuration. Small changes, like a
// fader moving, so stay quick but still ease, and big jumps don't drag on. A fade that is
// already moving towards the target arrives sooner, so that it never overshoots.
func newFadeCurve(start time.Time, from, velocity, to float64, fullDuration time.Duration, span float64) fadeCurve {
	c := fadeCurve{start: start, from: from, velocity: velocity, to: to}
	distance := math.Abs(to - from)
	if distance == 0 || span <= 0 || fullDuration <= 0 {
		return c
	}
	seconds := fullDuration.Seconds() * math.Sqrt(min(distance/span, 1))
	// a cubic that comes to rest at the target overshoots it if it starts faster than
	// three times the average speed, so it has to be quicker then
	if velocity*(to-from) > 0 {
		seconds = min(seconds, 3*distance/math.Abs(velocity))
	}
	c.duration = time.Duration(seconds * float64(time.Second))
	return c
}

// at returns position and velocity (per second) of the curve at t.
func (c fadeCurve) at(t time.Time) (position, velocity float64) {
	elapsed := t.Sub(c.start)
	if elapsed >= c.duration || c.duration <= 0 {
		return c.to, 0
	}
	if elapsed < 0 {
		elapsed = 0
	}
	d := c.duration.Seconds()
	s := elapsed.Seconds() / d
	s2, s3 := s*s, s*s*s
	// cubic Hermite with the speed velocity at the start and 0 at the end
	position = (2*s3-3*s2+1)*c.from + (s3-2*s2+s)*d*c.velocity + (-2*s3+3*s2)*c.to
	velocity = ((6*s2-6*s)*c.from + (3*s2-4*s+1)*d*c.velocity + (-6*s2+6*s)*c.to) / d
	return position, velocity
}
