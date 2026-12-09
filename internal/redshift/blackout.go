package redshift

import (
	"fmt"

	"github.com/markusressel/system-control/internal/daemon"
	"github.com/markusressel/system-control/internal/persistence"
	"github.com/markusressel/system-control/internal/util"
)

// KeyRedshiftBlackout remembers per display whether it is blacked out.
const KeyRedshiftBlackout = "redshift.blackout"

// BlackedOut reports whether the display is blacked out.
func BlackedOut(display util.DisplayInfo) bool {
	value, err := persistence.ReadInt(KeyRedshiftBlackout + "." + display.Name)
	return err == nil && value == 1
}

func saveBlackout(display util.DisplayInfo, on bool) error {
	value := 0
	if on {
		value = 1
	}
	return persistence.SaveInt(KeyRedshiftBlackout+"."+display.Name, value)
}

// SetBlackout turns the display black (gamma 0, which redshift itself can't set) or brings it
// back with its last color temperature, brightness and gamma. These stay stored meanwhile.
func SetBlackout(display util.DisplayInfo, on bool) error {
	if !on {
		if err := saveBlackout(display, false); err != nil {
			return err
		}
		return Apply(display, -1, -1, -1)
	}
	if _, err := util.ExecCommand("xrandr", "--output", display.Name, "--brightness", "0"); err != nil {
		return err
	}
	if err := saveBlackout(display, true); err != nil {
		return err
	}
	daemon.Notify("display.")
	return nil
}

// blackoutText is how a blackout state is printed.
func blackoutText(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// parseBlackout returns the state an argument asks for: on, off, or toggle (the other one).
func parseBlackout(arg string, current bool) (bool, error) {
	switch arg {
	case "on":
		return true, nil
	case "off":
		return false, nil
	case "toggle":
		return !current, nil
	}
	return false, fmt.Errorf("invalid blackout %q: on, off or toggle", arg)
}
