package pipewire

import (
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/markusressel/system-control/internal/util"
)

// RotateActiveSinkPipewire switches the default sink and moves all existing sink inputs to the next available sink in
// the list. Sinks whose name or description matches one of the skip patterns (globs, case-insensitive) are left out.
func RotateActiveSinkPipewire(reverse bool, skip []string) error {
	state := PwDump()
	activeNode, err := state.GetDefaultSinkNode()
	if err != nil {
		return err
	}
	nextSink, err := NextSink(state.GetSinkNodes(), activeNode.Id, reverse, skip)
	if err != nil {
		return err
	}
	return state.SwitchSinkTo(nextSink)
}

// NextSink returns the sink after the active one (before it, with reverse), wrapping around and leaving out sinks
// that match a skip pattern. A skipped or unknown active sink counts from its place in the list of all sinks.
func NextSink(sinks []InterfaceNode, activeId int, reverse bool, skip []string) (InterfaceNode, error) {
	for _, pattern := range skip {
		if _, err := path.Match(pattern, ""); err != nil {
			return InterfaceNode{}, fmt.Errorf("invalid skip pattern %q: %w", pattern, err)
		}
	}
	count := len(sinks)
	step := 1
	if reverse {
		step = -1
	}
	position := -1
	for idx, sink := range sinks {
		if sink.Id == activeId {
			position = idx
			break
		}
	}
	if position < 0 && reverse {
		position = count // the first step goes to the last sink
	}
	for i := 1; i <= count; i++ {
		sink := sinks[((position+step*i)%count+count)%count]
		if !matchesSkip(sink, skip) {
			return sink, nil
		}
	}
	return InterfaceNode{}, errors.New("no sink left to switch to")
}

// matchesSkip tells whether the name or description of the node matches one of the patterns, ignoring case.
func matchesSkip(node InterfaceNode, patterns []string) bool {
	name, _ := node.GetName()
	description, _ := node.GetDescription()
	for _, pattern := range patterns {
		pattern = strings.ToLower(pattern)
		for _, value := range []string{name, description} {
			if matched, _ := path.Match(pattern, strings.ToLower(value)); matched && value != "" {
				return true
			}
		}
	}
	return false
}

// unpinStream removes the target a stream was moved to (by an earlier switch, or pavucontrol), so it
// follows the default device: WirePlumber moves it when the default changes, also when a device
// that went away (e.g. Bluetooth headphones) comes back. A pinned stream would stay where it is.
func unpinStream(streamId int) error {
	for _, key := range []string{"target.node", "target.object"} {
		if _, err := util.ExecCommand("pw-metadata", "-d", strconv.Itoa(streamId), key); err != nil {
			return err
		}
	}
	return nil
}

// Switches the default sink to the target sink
// You need to get a sink name with "pw-cli ls Node"
// and look for the "node.name" property for a valid value.
func setDefaultSink(sinkName string) (err error) {
	return setDefaultNode("sink", sinkName)
}

// setDefaultNode makes the node with the given "node.name" the configured default "audio.<kind>" ("sink" or
// "source").
func setDefaultNode(kind string, nodeName string) error {
	_, err := util.ExecCommand("pw-metadata", "0", "default.configured.audio."+kind, `{ "name": "`+nodeName+`" }`)
	return err
}

func WpCtlSetVolume(id int, volume float64) error {
	formattedVolume := fmt.Sprintf("%.3f", volume)
	return runWpCtl("set-volume", strconv.Itoa(id), formattedVolume)
}

func WpCtlSetMute(id int, mute bool) error {
	muteParam := "0"
	if mute {
		muteParam = "1"
	}
	return runWpCtl("set-mute", strconv.Itoa(id), muteParam)
}

func WpCtlToggleMute(id int) error {
	return runWpCtl("set-mute", strconv.Itoa(id), "toggle")
}

func runWpCtl(args ...string) error {
	_, err := util.ExecCommand(
		"wpctl", args...,
	)
	return err
}
