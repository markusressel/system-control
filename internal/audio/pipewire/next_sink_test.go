package pipewire

import "testing"

func describedSink(id int, name string, description string) InterfaceNode {
	node := sinkNode(id, name)
	node.Info.Props["node.description"] = description
	return node
}

func TestNextSink(t *testing.T) {
	voip := describedSink(1, "xtouch_loudness_voip", "VoIP")
	buds := describedSink(2, "bluez_output.AA.1", "soundcore Liberty 4 Pro")
	digital := describedSink(3, "alsa_output.pci.iec958-stereo", "Starship Digital Stereo (IEC958)")
	analog := describedSink(4, "alsa_output.pci.analog-stereo", "Starship Analog Stereo")
	sinks := []InterfaceNode{voip, buds, digital, analog}

	tests := []struct {
		name    string
		active  int
		reverse bool
		skip    []string
		wantId  int
	}{
		{"next without skip", 3, false, nil, 4},
		{"next wraps around", 4, false, nil, 1},
		{"previous wraps around", 1, true, nil, 4},
		{"skips a match of the name", 4, false, []string{"xtouch_loudness_*"}, 2},
		{"skips a match of the description, ignoring case", 4, false, []string{"voip"}, 2},
		{"several patterns", 2, false, []string{"*loudness*", "*iec958*"}, 4},
		{"previous skips too", 2, true, []string{"*loudness*"}, 4},
		{"a skipped active sink counts from its place", 1, false, []string{"*loudness*", "bluez_output.*"}, 3},
		{"an unknown active sink starts at the first", 99, false, []string{"*loudness*"}, 2},
		{"an unknown active sink starts at the last in reverse", 99, true, nil, 4},
		{"only the active sink is left", 3, false, []string{"*loudness*", "bluez_output.*", "*analog*"}, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			next, err := NextSink(sinks, tc.active, tc.reverse, tc.skip)
			if err != nil {
				t.Fatal(err)
			}
			if next.Id != tc.wantId {
				t.Errorf("got sink %d, want %d", next.Id, tc.wantId)
			}
		})
	}
}

func TestNextSink_Fails(t *testing.T) {
	sinks := []InterfaceNode{describedSink(1, "a", "A"), describedSink(2, "b", "B")}
	if _, err := NextSink(sinks, 1, false, []string{"*"}); err == nil {
		t.Error("expected an error when every sink is skipped")
	}
	if _, err := NextSink(nil, 1, false, nil); err == nil {
		t.Error("expected an error without sinks")
	}
	if _, err := NextSink(sinks, 1, false, []string{"["}); err == nil {
		t.Error("expected an error for an invalid pattern")
	}
}
