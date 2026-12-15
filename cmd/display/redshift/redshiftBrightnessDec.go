package redshift

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var redshiftBrightnessDecCmd = &cobra.Command{
	Use:   "dec",
	Short: "Decrease the currently applied redshift brightness.",
	Long: `Decrease the currently applied redshift brightness, at once. With --fade and the daemon running, it
fades there instead (see redshift.brightnessFadeDuration in the configuration).`,
	RunE: commandutil.OpRunE("display.redshift.brightness.dec"),
}

func init() {
	redshiftBrightnessDecCmd.PersistentFlags().Float64P(
		"step", "s",
		0.1,
		"Step size to decrease the brightness by (between 0.1 and 1.0)",
	)

	redshiftBrightnessDecCmd.Flags().Bool(
		"fade",
		false,
		"Fade to the new brightness in the daemon instead of setting it at once",
	)

	brightnessCmd.AddCommand(redshiftBrightnessDecCmd)
}
