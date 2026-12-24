package redshift

import (
	"testing"

	"github.com/markusressel/system-control/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLastBrightness_FullWithoutStoredValue(t *testing.T) {
	fakeDisplays(t)
	dp1 := util.DisplayInfo{Name: "DP-1"}
	assert.Equal(t, 1.0, LastBrightness(dp1))
}

func TestApply_ColorTemperatureAloneKeepsFullBrightness(t *testing.T) {
	ran := fakeDisplays(t)
	dp1 := util.DisplayInfo{Name: "DP-1"}

	// like `redshift update` on a display whose brightness was never set
	require.NoError(t, Apply(dp1, 3000, -1, -1))

	assert.Equal(t, []string{"redshift -x -P -o -m randr:crtc=0 -O 3000 -b 1 -g 1"}, *ran)
	assert.Equal(t, 1.0, LastBrightness(dp1))
}
