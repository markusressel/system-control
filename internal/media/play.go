package media

import (
	"strings"

	"github.com/markusressel/system-control/internal/util"
)

// Statuses returns the status of every player, by player instance.
func Statuses() (map[string]string, error) {
	output, err := util.ExecCommand("playerctl", "--all-players", "--format", followFormat, "status")
	if err != nil {
		return nil, err
	}
	statuses := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		if player, status, ok := parseFollowLine(line); ok {
			statuses[player] = status
		}
	}
	return statuses, nil
}

// Play starts the players matching the pattern. Without a pattern it resumes a single player,
// the paused one that was playing last (see LastPlayed), not every paused one: an old paused
// voice message must not start along with the video. Nothing happens while a player is playing.
// Without a known last player (no daemon, or no player played since it started), the only
// paused player is resumed, or, with several, playerctl picks one.
func Play(playerPattern string) error {
	if playerPattern != "" {
		_, err := RunPlayerCtl("play", playerPattern, false)
		return err
	}
	statuses, err := Statuses()
	if err != nil {
		return err
	}
	if anyPlaying(statuses) {
		return nil
	}
	return playLastPlayed(statuses)
}

// TogglePlayPause toggles the players matching the pattern. Without a pattern it pauses every
// playing player, or, if none plays, resumes a single one like Play.
func TogglePlayPause(playerPattern string) error {
	if playerPattern != "" {
		_, err := RunPlayerCtl("play-pause", playerPattern, false)
		return err
	}
	statuses, err := Statuses()
	if err != nil {
		return err
	}
	if anyPlaying(statuses) {
		_, err := util.ExecCommand("playerctl", "--all-players", "pause")
		return err
	}
	return playLastPlayed(statuses)
}

func anyPlaying(statuses map[string]string) bool {
	for _, status := range statuses {
		if status == "Playing" {
			return true
		}
	}
	return false
}

// playLastPlayed resumes the paused player that was playing last. Stopped players are no
// candidates: a closed browser tab can stay around as a stopped player, and playing it does
// nothing, even when it was the one that played last.
func playLastPlayed(statuses map[string]string) error {
	var paused []string
	for player, status := range statuses {
		if status == "Paused" {
			paused = append(paused, player)
		}
	}
	player := LastPlayed(paused)
	if player == "" && len(paused) == 1 {
		player = paused[0]
	}
	if player != "" {
		_, err := util.ExecCommand("playerctl", "--player", player, "play")
		return err
	}
	_, err := util.ExecCommand("playerctl", "play")
	return err
}
