package redshift

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/markusressel/system-control/internal/daemon"
	"github.com/markusressel/system-control/internal/persistence"
	"github.com/markusressel/system-control/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeDisplays stores in a temp dir, keeps the real daemon out of reach and records the tools
// that run, with DP-1 and DP-2 as displays.
func fakeDisplays(t *testing.T) *[]string {
	previous := persistence.BaseDir
	persistence.BaseDir = filepath.Join(t.TempDir(), "persistence")
	t.Cleanup(func() { persistence.BaseDir = previous })
	t.Setenv(daemon.EnvRuntimeDir, t.TempDir())

	var ran []string
	restore := util.SetRunner(func(ctx context.Context, command string, args ...string) (string, error) {
		if command == "xrandr" && len(args) == 1 && args[0] == "--listmonitors" {
			return "Monitors: 2\n 0: +*DP-1 3840/600x2160/340+0+0  DP-1\n 1: +DP-2 3840/600x2160/340+3840+0  DP-2", nil
		}
		ran = append(ran, command+" "+strings.Join(args, " "))
		return "", nil
	})
	t.Cleanup(restore)
	return &ran
}

func blackout(t *testing.T, display string, pos ...string) []string {
	lines, err := runBlackout(context.Background(), daemon.Args{Flags: map[string]string{"display": display}, Pos: pos})
	require.NoError(t, err)
	return lines
}

func TestBlackout_ToggleKeepsTheValuesForTheWayBack(t *testing.T) {
	ran := fakeDisplays(t)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	require.NoError(t, Apply(dp1, 4000, 0.7, 1.0))
	*ran = nil

	assert.Equal(t, []string{"on"}, blackout(t, "DP-1", "toggle"))
	assert.Equal(t, []string{"xrandr --output DP-1 --brightness 0"}, *ran)
	assert.Equal(t, []string{"on"}, blackout(t, "DP-1"))
	assert.Equal(t, []string{"off"}, blackout(t, "DP-2"), "the other display stays")

	// a color temperature while black (e.g. redshift update) is remembered, the display stays black
	*ran = nil
	require.NoError(t, Apply(dp1, 3500, -1, -1))
	assert.Empty(t, *ran)
	assert.True(t, BlackedOut(dp1))

	assert.Equal(t, []string{"off"}, blackout(t, "DP-1", "toggle"))
	assert.Equal(t, []string{"redshift -x -P -o -m randr:crtc=0 -O 3500 -b 0.7 -g 1"}, *ran)
	assert.Equal(t, 0.7, LastBrightness(dp1))
}

func TestBlackout_EndsWithABrightnessOrAReset(t *testing.T) {
	ran := fakeDisplays(t)
	dp1 := util.DisplayInfo{Name: "DP-1"}

	blackout(t, "DP-1", "on")
	*ran = nil
	require.NoError(t, Apply(dp1, -1, 0.5, -1))
	assert.False(t, BlackedOut(dp1))
	assert.Len(t, *ran, 1)
	assert.Contains(t, (*ran)[0], "-b 0.5")

	blackout(t, "DP-1", "on")
	require.NoError(t, Reset(dp1))
	assert.False(t, BlackedOut(dp1))
}

func TestBlackout_OnTwiceAndOffWhenNotBlackRunNothing(t *testing.T) {
	ran := fakeDisplays(t)

	assert.Equal(t, []string{"off"}, blackout(t, "DP-1", "off"))
	blackout(t, "DP-1", "on")
	assert.Equal(t, []string{"on"}, blackout(t, "DP-1", "on"))
	assert.Equal(t, []string{"xrandr --output DP-1 --brightness 0"}, *ran)
}

func TestParseBlackout(t *testing.T) {
	for _, tc := range []struct {
		arg     string
		current bool
		want    bool
	}{
		{"on", false, true},
		{"on", true, true},
		{"off", true, false},
		{"toggle", false, true},
		{"toggle", true, false},
	} {
		got, err := parseBlackout(tc.arg, tc.current)
		assert.NoError(t, err, tc.arg)
		assert.Equal(t, tc.want, got, "%s from %v", tc.arg, tc.current)
	}
	_, err := parseBlackout("maybe", false)
	assert.Error(t, err)
}
