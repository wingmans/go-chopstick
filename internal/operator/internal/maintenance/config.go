package maintenance

import "wingman.com/chopstick/internal/config"

// Config is the full configuration used by operator workflows.
type Config = config.Config

// ConfigFromEnvironment resolves the operator's EDGAR scope.
func ConfigFromEnvironment() (Config, error) {
	return config.ConfigFromEnvironment()
}

// ConfigForSet resolves the operator's EDGAR scope with an override.
func ConfigForSet(override *string) (Config, error) {
	return config.ConfigForSet(override)
}
