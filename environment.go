package fn

import "os"

// Environment returns the name of the environment the code runs in:
// "ci" when the CI environment variable is "true", otherwise "local".
func Environment() string {
	if os.Getenv("CI") == "true" {
		return "ci"
	}
	return "local"
}
