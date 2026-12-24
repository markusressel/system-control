package fan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFanPolicyFallsBackToFanBoostMode(t *testing.T) {
	dir := t.TempDir()
	// writing to a directory fails, like the EIO of firmware that rejects the mode
	policy := filepath.Join(dir, "throttle_thermal_policy")
	if err := os.Mkdir(policy, 0o755); err != nil {
		t.Fatal(err)
	}
	boost := filepath.Join(dir, fanBoostModeFileName)
	if err := os.WriteFile(boost, []byte("0"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := writeFanPolicy(policy, "2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, _ := os.ReadFile(boost); string(got) != "2" {
		t.Errorf("fan_boost_mode = %q, want 2", got)
	}
}

func TestWriteFanPolicyReportsOriginalErrorWithoutFallback(t *testing.T) {
	dir := t.TempDir()
	policy := filepath.Join(dir, "throttle_thermal_policy")
	if err := os.Mkdir(policy, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeFanPolicy(policy, "2"); err == nil {
		t.Fatal("expected error")
	}
}
