package fn

import "testing"

func TestEnvironment(t *testing.T) {
	// GitHub Actions sets CI=true, so clear it to test the local case.
	t.Setenv("CI", "")
	if got := Environment(); got != "local" {
		t.Errorf("Environment() = %q, want %q", got, "local")
	}
}
