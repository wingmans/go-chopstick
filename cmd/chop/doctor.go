package main

import (
	"context"
	"os"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/operator/maintenance"
)

type doctorCLI struct {
	Check  doctorCheckCLI  `cmd:"" default:"1" help:"Check local dependencies"`
	Repair doctorRepairCLI `cmd:"" help:"Create missing directories and JetStream resources"`
}

type doctorOptions struct {
	infrastructureOptions `embed:""`

	Set *string `help:"Override the constituent set for this invocation" placeholder:"name"`
}

type doctorCheckCLI struct {
	doctorOptions `embed:""`

	Master   string   `default:"${master}"                                     help:"Stitched master index" placeholder:"path"`
	Upstream []string `help:"Probe this HTTPS URL via the gateway. Repeatable" name:"upstream"              placeholder:"url"`
}

type doctorRepairCLI struct {
	doctorOptions `embed:""`

	DryRun bool `name:"noop" aliases:"dry-run" short:"n" help:"Show the repair plan without applying it"`
}

func (c *doctorCheckCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	config, err := runtime.configForSet(c.Set)
	if err != nil {
		return maintenance.ConfigurationError(err)
	}

	c.applyInfrastructure(&config)

	config.MasterPath = c.Master
	if err := config.Validate(); err != nil {
		return maintenance.ConfigurationError(err)
	}

	gateway, gatewayErr := runtime.Env.Gateway(config.DataDir)
	report, err := maintenance.Diagnose(ctx, config, gateway, gatewayErr, runtime.Verbose, c.Upstream)

	return operator.Doctor(os.Stdout, config, runtime.LogLevel, runtime.Verbose, report, err)
}
