package util

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseWindowList(t *testing.T) {
	output := `0x03a00003 -1 host Desktop
0x04200004  0 host Terminal — fish
0x04200010  2 N/A  Untitled Document 1`

	windows := ParseWindowList(output)

	assert.Equal(t, []Window{
		{ID: "0x03a00003", Desktop: "-1", Title: "Desktop"},
		{ID: "0x04200004", Desktop: "0", Title: "Terminal — fish"},
		{ID: "0x04200010", Desktop: "2", Title: "Untitled Document 1"},
	}, windows)
}

func TestParseWindowListIgnoresGarbage(t *testing.T) {
	assert.Empty(t, ParseWindowList("Cannot open display\n"))
}

var errBadWindow = errors.New("exit status 1 X Error of failed request:  BadWindow (invalid Window parameter)")

// fakeWmctrl answers `wmctrl -l` with the given results in order, the last one repeats.
// It returns the ids of the windows that were asked to close and the number of listings.
func fakeWmctrl(t *testing.T, results ...any) (closed *[]string, listings *int) {
	closed, listings = &[]string{}, new(int)
	previousInterval := windowPollInterval
	windowPollInterval = time.Millisecond
	restore := SetRunner(func(_ context.Context, _ string, args ...string) (string, error) {
		if args[0] != "-l" {
			*closed = append(*closed, args[len(args)-1])
			return "", nil
		}
		result := results[min(*listings, len(results)-1)]
		*listings++
		if err, ok := result.(error); ok {
			return "", err
		}
		return result.(string), nil
	})
	t.Cleanup(func() {
		restore()
		windowPollInterval = previousInterval
	})
	return closed, listings
}

func TestCloseAllWindowsSurvivesVanishingWindow(t *testing.T) {
	list := "0x01  0 host Files"
	closed, _ := fakeWmctrl(t, errBadWindow, list, errBadWindow, list, errBadWindow, "")

	remaining, err := CloseAllWindows(5 * time.Second)

	assert.NoError(t, err)
	assert.Empty(t, remaining)
	assert.Equal(t, []string{"0x01"}, *closed)
}

func TestCloseAllWindowsReturnsRemaining(t *testing.T) {
	fakeWmctrl(t, "0x01  0 host Unsaved")

	remaining, err := CloseAllWindows(20 * time.Millisecond)

	assert.NoError(t, err)
	assert.Len(t, remaining, 1)
}

func TestCloseAllWindowsNeverSucceedsWithoutWindowList(t *testing.T) {
	fakeWmctrl(t, errBadWindow)

	_, err := CloseAllWindows(20 * time.Millisecond)

	assert.ErrorIs(t, err, errBadWindow)
}

func TestCloseAllWindowsFailsAtOnceOnOtherErrors(t *testing.T) {
	_, listings := fakeWmctrl(t, errors.New("Cannot open display"))

	_, err := CloseAllWindows(5 * time.Second)

	assert.Error(t, err)
	assert.Equal(t, 1, *listings)
}
