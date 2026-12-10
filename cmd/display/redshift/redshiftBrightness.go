package redshift

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var brightnessCmd = &cobra.Command{
	Use:   "brightness",
	Short: "Show current display brightness",
	Long: `Show the current display brightness, or set it with --brightness.

A new brightness is set at once and ends a fade that runs for the display.
With --fade and the daemon running, it fades there in the background instead (see
redshift.brightnessFadeDuration in the configuration) and the target is printed.
Without the daemon, --fade sets it at once too.`,
	RunE: commandutil.OpRunE("display.redshift.brightness"),
}

func init() {
	commandutil.AddWatchFlag(brightnessCmd)

	brightnessCmd.Flags().Float64P(
		"brightness", "b",
		-1,
		"Brightness value to set (between 0.1 and 1.0)",
	)

	brightnessCmd.Flags().Bool(
		"fade",
		false,
		"Fade to the brightness in the daemon instead of setting it at once",
	)

	brightnessCmd.Flags().StringP(
		"format", "f",
		"%.2f",
		"Format string for the output value",
	)

	Command.AddCommand(brightnessCmd)
}
