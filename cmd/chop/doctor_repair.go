package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/operator"
)

func (c *doctorRepairCLI) Run(ctx context.Context, runtime *commandRuntime, doctor *doctorCLI) error {
	config, err := runtime.configForSet(doctor.Set)
	doctor.applyInfrastructure(&config)

	if err == nil {
		err = config.Validate()
	}

	return operator.DoctorRepair(ctx, os.Stdout, config, doctor.Set != nil, c.DryRun, err)
}
