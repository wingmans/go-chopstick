package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"

	appconfig "wingmans/chopstick/internal/config"

	"github.com/nats-io/nats.go"
)

// InfrastructureRepair describes safe creations and issues requiring manual
// action. It does not include changes to user settings.
type InfrastructureRepair struct {
	Create []string
	Manual []string
}

// PlanInfrastructureRepair inspects the resources setup would provision.
func PlanInfrastructureRepair(ctx context.Context, config appconfig.Config) InfrastructureRepair {
	var plan InfrastructureRepair

	for _, database := range databases(config) {
		err := openAndClose(ctx, database.path, database.read)
		switch {
		case sqlite.NeedsSetup(err):
			plan.Manual = append(plan.Manual, database.setupCommand())
		case err != nil:
			plan.Manual = append(plan.Manual, fmt.Sprintf("inspect %s: %v", database.path, err))
		}
	}

	for _, directory := range []string{config.FilingsDirectory, config.ParsedDirectory} {
		info, err := os.Stat(directory)
		switch {
		case errors.Is(err, os.ErrNotExist):
			plan.Create = append(plan.Create, "directory "+directory)
		case err != nil:
			plan.Manual = append(plan.Manual, fmt.Sprintf("inspect %s: %v", directory, err))
		case !info.IsDir():
			plan.Manual = append(plan.Manual, directory+" is not a directory")
		}
	}

	plan.inspectJetStream(ctx, config)

	return plan
}

// Apply creates only missing resources when the plan and settings permit it.
func (plan *InfrastructureRepair) Apply(ctx context.Context, config appconfig.Config, dryRun bool, settingsErr error) (bool, error) {
	if ctx.Err() != nil {
		return false, ctx.Err()
	}

	if len(plan.Manual) > 0 || settingsErr != nil {
		return false, &xerr.PreflightError{
			Title: "Doctor repair is blocked",
			Hints: []string{
				"Follow the manual actions and correct any invalid settings listed above.",
				"See the dependency report with: ./bin/chop doctor check",
			},
		}
	}

	if dryRun || len(plan.Create) == 0 {
		return false, nil
	}

	err := RepairInfrastructure(ctx, config)

	return err == nil, err
}

// RepairInfrastructure rechecks databases in case the plan is stale.
func RepairInfrastructure(ctx context.Context, config appconfig.Config) error {
	if err := config.Validate(); err != nil {
		return ConfigurationError(err)
	}

	for _, db := range databases(config) {
		if err := openAndClose(ctx, db.path, db.read); err != nil {
			return sqlite.SetupError(err, db.label, db.path, db.setupCommand())
		}
	}

	if err := provisionResources(ctx, config); err != nil {
		return err
	}

	return CheckInfrastructure(ctx, config)
}

func (plan *InfrastructureRepair) inspectJetStream(ctx context.Context, config appconfig.Config) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	bus, err := events.Connect(ctx, config.NATSURL)
	if err != nil {
		plan.Manual = append(plan.Manual, fmt.Sprintf("NATS at %s: %v",
			NATSAddress(config.NATSURL), err))
		if config.NATSURL == events.DefaultURL {
			plan.Manual = append(plan.Manual, "Start local NATS with: make nats-start")
		}

		return
	}
	defer bus.CloseImmediately()

	for _, issue := range bus.ResourceIssues(ctx) {
		switch {
		case errors.Is(issue.Err, nats.ErrStreamNotFound):
			plan.Create = append(plan.Create, "JetStream stream "+events.StreamName+" and its durable consumers")
		case errors.Is(issue.Err, nats.ErrConsumerNotFound):
			plan.Create = append(plan.Create, "JetStream consumer "+issue.Name)
		default:
			plan.Manual = append(plan.Manual, fmt.Sprintf("JetStream at %s: %v",
				NATSAddress(config.NATSURL), issue.Err))
		}
	}
}
