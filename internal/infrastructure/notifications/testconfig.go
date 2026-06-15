package notifications

import "m-bulk-manager-go/internal/config"

// TestConfig builds notifications config for tests.
func TestConfig(url string) config.Notifications {
	return config.Notifications{URL: url}
}
