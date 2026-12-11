package sink

import (
	"github.com/markusressel/system-control/internal/commandutil"
	"github.com/spf13/cobra"
)

var nextCmd = &cobra.Command{
	Use:   "next",
	Short: "Switch to the next sink after the currently active one",
	Long: `Switches the default audio sink and moves all existing audio streams to the next available one.

> system-control audio sink next

Leave out sinks, f.e. virtual filter sinks or Bluetooth headphones, with globs on their name or description:

> system-control audio sink next --skip "*loudness*" --skip "bluez_output.*"`,
	Args: cobra.NoArgs,
	RunE: commandutil.OpRunE("audio.sink.next"),
}

func init() {
	nextCmd.Flags().StringSliceP(
		"skip", "s",
		nil,
		"Leave out sinks whose name or description matches this glob (case-insensitive), f.e. \"*loudness*\"",
	)
	SinkCmd.AddCommand(nextCmd)
}
