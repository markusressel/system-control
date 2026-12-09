package redshift

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var blackoutCmd = &cobra.Command{
	Use:   "blackout [on|off|toggle]",
	Short: "Show or change whether a display is blacked out",
	Long: `Turns a display black (gamma 0, below the lowest brightness) and back. Without an argument it
prints "on" while the display is black, else "off".

Color temperature and gamma changes while it is black are remembered and apply when it comes back.
Setting a brightness, "off" and "redshift reset" bring it back.`,
	Args:      cobra.MatchAll(cobra.MaximumNArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{"on", "off", "toggle"},
	RunE:      commandutil.OpRunE("display.redshift.blackout"),
}

func init() {
	commandutil.AddWatchFlag(blackoutCmd)
	Command.AddCommand(blackoutCmd)
}
