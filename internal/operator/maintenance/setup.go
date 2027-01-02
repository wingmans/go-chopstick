package maintenance

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
	"wingmans/chopstick/internal/edgar/events"
	"wingmans/chopstick/internal/ingest"
	"wingmans/chopstick/internal/platform/sqlite"
	"wingmans/chopstick/internal/platform/xerr"

	"github.com/nats-io/nats.go"

	appconfig "wingmans/chopstick/internal/config"
	filingstore "wingmans/chopstick/internal/edgar/filing/store"
	ownershipstore "wingmans/chopstick/internal/edgar/ownership/store"
	pollingstore "wingmans/chopstick/internal/ingest/edgar/polling/store"
)

// Setup provisions the application databases and JetStream resources.
func Setup(ctx context.Context, config appconfig.Config) error {
	if err := config.Validate(); err != nil {
		return ConfigurationError(err)
	}

	if err := initializeInfrastructure(ctx, config); err != nil {
		if errors.Is(err, events.ErrIncompatibleResources) {
			report := infrastructureError(config, []string{err.Error()}, false, err)
			report.Title = "Chopstick setup failed"

			return report
		}

		report := &xerr.PreflightError{
			Title: "Chopstick setup failed", Problems: []string{err.Error()}, Cause: err,
			Hints: []string{"Inspect the configured dependencies:", "  " + doctorCommand(config)},
		}
		if sqlite.NeedsReset(err) {
			report.Hints = append(report.Hints, "After an authorized reset, run:", "  ./bin/chop setup"+infrastructureFlags(config))
		}

		return report
	}

	return CheckInfrastructure(ctx, config)
}

func initializeInfrastructure(ctx context.Context, config appconfig.Config) error {
	var pending []database

	for _, database := range databases(config) {
		err := openAndClose(ctx, database.path, database.read)
		if err == nil {
			continue
		}

		if !sqlite.NeedsSetup(err) {
			return fmt.Errorf("inspect %s database at %s: %w", database.label, database.path, err)
		}

		pending = append(pending, database)
	}

	if err := provisionResources(ctx, config); err != nil {
		return err
	}

	for _, database := range pending {
		if err := SetupDatabase(ctx, database.label, database.path); err != nil {
			return fmt.Errorf("initialize %s SQLite database at %s: %w",
				database.label, database.path, err)
		}
	}

	return nil
}

// provisionResources creates only JetStream resources and working directories.
func provisionResources(ctx context.Context, config appconfig.Config) error {
	natsCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	if err := events.Provision(natsCtx, config.NATSURL); err != nil {
		return fmt.Errorf("provision JetStream at %s: %w", NATSAddress(config.NATSURL), err)
	}

	for _, directory := range []string{config.FilingsDirectory, config.ParsedDirectory} {
		if err := os.MkdirAll(directory, 0o750); err != nil {
			return fmt.Errorf("create data directory %s: %w", directory, err)
		}
	}

	return nil
}

// CheckInfrastructure verifies the local dependencies required for startup.
func CheckInfrastructure(ctx context.Context, config appconfig.Config) error {
	if err := config.Validate(); err != nil {
		return ConfigurationError(err)
	}

	var (
		problems   []string
		causes     []error
		setupHints []string
	)

	resetRequired := false

	for _, database := range databases(config) {
		if err := openAndClose(ctx, database.path, database.open); err != nil {
			causes = append(causes, err)
			problems = append(problems, fmt.Sprintf("%s SQLite database at %s: %v",
				database.label, database.path, err))

			if sqlite.NeedsSetup(err) {
				setupHints = append(setupHints, database.setupCommand())
			}

			resetRequired = resetRequired || sqlite.NeedsReset(err)
		}
	}

	canRepair := len(problems) == 0
	missingDirectory := false

	for _, directory := range []string{config.FilingsDirectory, config.ParsedDirectory} {
		info, err := os.Stat(directory)
		if err != nil {
			causes = append(causes, err)
			problems = append(problems, fmt.Sprintf("data directory %s: %v", directory, err))
			missingDirectory = missingDirectory || sqlite.NeedsSetup(err)
		} else if !info.IsDir() {
			problems = append(problems, directory+" is not a data directory")
		}
	}

	if len(problems) != 0 {
		report := infrastructureError(config, problems, canRepair && missingDirectory, nil)
		report.Hints = append(setupHints, report.Hints...)

		report.Cause = errors.Join(causes...)
		if resetRequired {
			report.Hints = append(report.Hints,
				"After an authorized reset, provision the databases and JetStream:",
				"  "+setupCommand(config))
		}

		return report
	}

	natsErr := checkNATS(ctx, config.NATSURL)
	if natsErr != nil {
		problems = append(problems, natsErr.Error())
	}

	if len(problems) == 0 {
		return nil
	}

	return infrastructureError(config, problems, false, natsErr)
}

func infrastructureError(config appconfig.Config, problems []string, needsSetup bool,
	natsErr error,
) *xerr.PreflightError {
	report := &xerr.PreflightError{
		Title: "Chopstick infrastructure check failed", Problems: problems, Cause: natsErr,
	}

	localNATS := config.NATSURL == events.DefaultURL
	customFlags := infrastructureFlags(config)
	missingResources := errors.Is(natsErr, nats.ErrStreamNotFound) ||
		errors.Is(natsErr, nats.ErrConsumerNotFound)
	incompatible := errors.Is(natsErr, events.ErrIncompatibleResources)
	natsUnavailable := natsErr != nil && !missingResources && !incompatible
	needsSetup = needsSetup || missingResources

	if incompatible {
		if localNATS && customFlags == "" {
			report.Hints = append(report.Hints,
				"If the retained events are disposable, reset project-local NATS, then run setup:",
				"  make nats-stop && make nats-reset && make setup")
		} else {
			report.Hints = append(report.Hints, "Ask the NATS administrator to correct the stream or consumer settings.")
		}

		needsSetup = false
	}

	switch {
	case localNATS && customFlags == "" && natsUnavailable:
		report.Hints = append(report.Hints,
			"Start local dependencies and provision missing resources:",
			"  make setup")
	default:
		if natsUnavailable {
			if localNATS {
				report.Hints = append(report.Hints, "Check local NATS:", "  make nats-status")
			} else {
				report.Hints = append(report.Hints, "Check the NATS server configured by CHOP_NATS_URL or --nats-url.")
			}
		}

		if needsSetup {
			report.Hints = append(report.Hints,
				"Preview the repairs for the missing resources:",
				"  ./bin/chop doctor repair --dry-run"+customFlags,
				"Apply the repairs:",
				"  ./bin/chop doctor repair"+customFlags,
				"Or provision the configured infrastructure:",
				"  ./bin/chop setup"+customFlags)
		}
	}

	report.Hints = append(report.Hints, "Verify the configured dependencies:", "  "+doctorCommand(config))

	return report
}

func checkNATS(ctx context.Context, address string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	bus, err := events.Connect(ctx, address)
	if err != nil {
		return fmt.Errorf("NATS at %s: %w", NATSAddress(address), err)
	}
	defer bus.CloseImmediately()

	if err := bus.CheckResources(ctx); err != nil {
		return fmt.Errorf("JetStream at %s: %w", NATSAddress(address), err)
	}

	return nil
}

// ConfigurationError formats a configuration blocker for the operator.
func ConfigurationError(err error) error {
	return &xerr.PreflightError{
		Title: "Chopstick configuration is invalid", Problems: []string{err.Error()}, Cause: err,
		Hints: []string{
			"Correct the setting shown above, then verify your configuration:",
			"  ./bin/chop doctor check",
		},
	}
}

type database struct {
	label string
	path  string
	open  func(context.Context, string) (io.Closer, error)
	read  func(context.Context, string) (io.Closer, error)
}

func (db database) setupCommand() string {
	return "./bin/chop setup --" + db.label + " --" + db.label + "-db " + xerr.ShellArg(db.path)
}

// DatabaseNames lists the EDGAR stores provisioned by Setup.
func DatabaseNames(config appconfig.Config) []string {
	var names []string

	for _, db := range databases(config) {
		names = append(names, db.label)
	}

	return names
}

func databases(config appconfig.Config) []database {
	return []database{
		{"polling", config.PollingDB, opener(ingest.OpenFailureStore), opener(pollingstore.OpenReadOnly)},
		{"analysis", config.AnalysisDB, opener(filingstore.OpenExisting), opener(filingstore.OpenReadOnly)},
		{"ownership", config.OwnershipDB, opener(ownershipstore.OpenExisting), opener(ownershipstore.OpenReadOnly)},
	}
}

// SetupDatabase initializes one EDGAR database without provisioning JetStream.
func SetupDatabase(ctx context.Context, name, path string) error {
	switch name {
	case "polling":
		return openAndClose(ctx, path, ingest.InitializePolling)
	case "analysis":
		return openAndClose(ctx, path, opener(filingstore.Initialize))
	case "ownership":
		return openAndClose(ctx, path, opener(ownershipstore.Initialize))
	default:
		return fmt.Errorf("unknown EDGAR database %q", name)
	}
}

func opener[T io.Closer](open func(context.Context, string) (T, error)) func(context.Context, string) (io.Closer, error) {
	return func(ctx context.Context, path string) (io.Closer, error) {
		return open(ctx, path)
	}
}

func openAndClose(ctx context.Context, path string, open func(context.Context, string) (io.Closer, error)) error {
	db, err := open(ctx, path)
	if err != nil {
		return err
	}

	return db.Close()
}

// NATSAddress displays the configured endpoints without credentials.
func NATSAddress(raw string) string {
	addresses := strings.Split(raw, ",")
	for index, address := range addresses {
		parsed, err := url.Parse(strings.TrimSpace(address))
		if err != nil || parsed.Host == "" {
			addresses[index] = "the configured CHOP_NATS_URL"

			continue
		}

		addresses[index] = parsed.Scheme + "://" + parsed.Host
	}

	return strings.Join(addresses, ", ")
}

func infrastructureFlags(config appconfig.Config) string {
	var flags strings.Builder

	if config.NATSURL != events.DefaultURL {
		// Use an environment setting for URLs that can contain credentials.
		if NATSAddress(config.NATSURL) == config.NATSURL {
			flags.WriteString(" --nats-url " + xerr.ShellArg(config.NATSURL))
		}
	}

	for _, setting := range []struct{ name, path, defaultPath string }{
		{"polling-db", config.PollingDB, config.DataDir.Path("polling.db")},
		{"analysis-db", config.AnalysisDB, config.DataDir.Path("analysis.db")},
		{"ownership-db", config.OwnershipDB, config.DataDir.Path("ownership.db")},
		{"filings-dir", config.FilingsDirectory, config.DataDir.Path("cache", "filings")},
		{"parsed-dir", config.ParsedDirectory, config.DataDir.Path("parsed")},
	} {
		if setting.path != setting.defaultPath {
			flags.WriteString(" --" + setting.name + " " + xerr.ShellArg(setting.path))
		}
	}

	return flags.String()
}

func doctorCommand(config appconfig.Config) string {
	return "./bin/chop --verbose doctor check" + infrastructureFlags(config)
}

func setupCommand(config appconfig.Config) string {
	return "./bin/chop setup" + infrastructureFlags(config)
}
