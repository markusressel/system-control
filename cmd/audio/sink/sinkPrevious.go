package sink

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var previousCmd = &cobra.Command{
	Use:   "previous",
	Short: "Switch to the previous sink before the currently active one",
	Long: `Switches the default audio sink and moves all existing audio streams to the previous available one.

> system-control audio sink previous

Leave out sinks, f.e. virtual filter sinks or Bluetooth headphones, with globs on their name or description:

> system-control audio sink previous --skip "*loudness*" --skip "bluez_output.*"`,
	Args: cobra.NoArgs,
	RunE: commandutil.OpRunE("audio.sink.previous"),
}

func init() {
	previousCmd.Flags().StringSliceP(
		"skip", "s",
		nil,
		"Leave out sinks whose name or description matches this glob (case-insensitive), f.e. \"*loudness*\"",
	)
	SinkCmd.AddCommand(previousCmd)
}
