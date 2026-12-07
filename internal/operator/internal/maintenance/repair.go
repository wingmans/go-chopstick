package maintenance

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	appconfig "wingman.com/chopstick/internal/config"
	"wingman.com/chopstick/internal/edgar/events"
	"wingman.com/chopstick/internal/platform/sqlite"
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

	missingNews := false

	for _, database := range databases(config) {
		err := database.inspect(ctx, database.path)
		switch {
		case sqlite.NeedsSetup(err):
			plan.Create = append(plan.Create, fmt.Sprintf("%s SQLite database at %s",
				database.label, database.path))
			missingNews = missingNews || database.label == "news"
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

	plan.inspectJetStream(ctx, config, missingNews)

	return plan
}

func (plan *InfrastructureRepair) inspectJetStream(ctx context.Context, config appconfig.Config, missingNews bool) {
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

	if missingNews {
		info, err := bus.JetStream().ConsumerInfo(events.StreamName, events.NewsDurable, nats.Context(ctx))
		switch {
		case err == nil && info.Delivered.Stream > 0:
			plan.Manual = append(plan.Manual, events.ErrNewsReplayRequired.Error()+
				". With the live services stopped, run "+setupCommand(config))
		case err != nil && !errors.Is(err, nats.ErrStreamNotFound) && !errors.Is(err, nats.ErrConsumerNotFound):
			plan.Manual = append(plan.Manual, fmt.Sprintf("inspect news consumer before creating its database: %v", err))
		}
	}
}
