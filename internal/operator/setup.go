package operator

import (
	"context"

	"wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/operator/internal/maintenance"
)

// Setup provisions the application databases and JetStream resources.
func Setup(ctx context.Context, cfg config.Config) error {
	return maintenance.Setup(ctx, cfg)
}

// ConfigurationError formats a configuration blocker for the operator.
func ConfigurationError(err error) error {
	return maintenance.ConfigurationError(err)
}
