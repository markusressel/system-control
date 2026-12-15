package redshift

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var redshiftBrightnessIncCmd = &cobra.Command{
	Use:   "inc",
	Short: "Increase the currently applied redshift brightness.",
	Long: `Increase the currently applied redshift brightness, at once. With --fade and the daemon running, it
fades there instead (see redshift.brightnessFadeDuration in the configuration).`,
	RunE: commandutil.OpRunE("display.redshift.brightness.inc"),
}

func init() {
	redshiftBrightnessIncCmd.PersistentFlags().Float64P(
		"step", "s",
		0.1,
		"Step size to increase the brightness by (between 0.1 and 1.0)",
	)

	redshiftBrightnessIncCmd.Flags().Bool(
		"fade",
		false,
		"Fade to the new brightness in the daemon instead of setting it at once",
	)

	brightnessCmd.AddCommand(redshiftBrightnessIncCmd)
}
