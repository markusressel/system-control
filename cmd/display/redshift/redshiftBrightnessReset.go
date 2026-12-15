package redshift

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var redshiftBrightnessResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset the display brightness to 1.0.",
	Long: `Reset the display brightness to 1.0, at once. With --fade and the daemon running, it fades
there instead (see redshift.brightnessFadeDuration in the configuration).`,
	RunE: commandutil.OpRunE("display.redshift.brightness.reset"),
}

func init() {
	redshiftBrightnessResetCmd.Flags().Bool(
		"fade",
		false,
		"Fade to the new brightness in the daemon instead of setting it at once",
	)

	brightnessCmd.AddCommand(redshiftBrightnessResetCmd)
}
