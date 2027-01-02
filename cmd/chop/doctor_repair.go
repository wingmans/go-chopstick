package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/operator"
)

func (c *doctorRepairCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config, err := runtime.configForSet(c.Set)
	c.applyInfrastructure(&config)

	if err == nil {
		err = config.Validate()
	}

	return operator.DoctorRepair(ctx, os.Stdout, config, c.Set != nil, c.DryRun, err)
}
