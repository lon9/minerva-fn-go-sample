package fn

import "testing"

func TestEnvironment(t *testing.T) {
	if got := Environment(); got != "local" {
		t.Errorf("Environment() = %q, want %q", got, "local")
	}
}
