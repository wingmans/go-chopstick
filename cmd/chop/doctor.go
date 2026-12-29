package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/operator/maintenance"
)

func (c *doctorCheckCLI) Run(ctx context.Context, runtime *commandRuntime, doctor *doctorCLI) error {
	config, err := runtime.configForSet(doctor.Set)
	if err != nil {
		return maintenance.ConfigurationError(err)
	}

	doctor.applyInfrastructure(&config)

	config.MasterPath = c.Master
	if err := config.Validate(); err != nil {
		return maintenance.ConfigurationError(err)
	}

	gateway, gatewayErr := runtime.Env.Gateway(config.DataDir)
	report, err := maintenance.Diagnose(ctx, config, gateway, gatewayErr, runtime.Verbose, c.Upstream)

	return operator.Doctor(os.Stdout, config, runtime.LogLevel, runtime.Verbose, report, err)
}
