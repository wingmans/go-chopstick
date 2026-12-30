package operator

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/operator/maintenance"

	appconfig "wingmans/chopstick/internal/config"
)

// DoctorRepair previews or creates missing infrastructure after reporting the
// resolved settings.
func DoctorRepair(ctx context.Context, out io.Writer, config appconfig.Config, setOverride, dryRun bool, settingsErr error) error {
	output := bufio.NewWriter(out)
	plan := maintenance.PlanInfrastructureRepair(ctx, config)

	fmt.Fprintln(output, "Infrastructure")

	action := "Create"
	if dryRun || len(plan.Manual) > 0 || settingsErr != nil {
		action = "Would create"
	}

	for _, resource := range plan.Create {
		fmt.Fprintf(output, "  %s %s\n", action, resource)
	}

	for _, issue := range plan.Manual {
		fmt.Fprintf(output, "  Manual action required: %s\n", issue)
	}

	if len(plan.Create) == 0 && len(plan.Manual) == 0 {
		fmt.Fprintln(output, "  No repairs needed.")
	}

	writeRepairSettings(output, config, setOverride, settingsErr)

	if dryRun {
		fmt.Fprintln(output, "\nDry run. No repairs applied.")
	}

	if dryRun || len(plan.Manual) > 0 || settingsErr != nil || len(plan.Create) == 0 {
		fmt.Fprintf(output, "Planned repairs: %d resources, %d manual actions\n", len(plan.Create), len(plan.Manual))
	}

	if err := output.Flush(); err != nil {
		return err
	}

	applied, err := plan.Apply(ctx, config, dryRun, settingsErr)
	if err != nil || !applied {
		return err
	}

	_, err = fmt.Fprintf(out, "\nInfrastructure repair complete. %d resources repaired.\n", len(plan.Create))

	return err
}

func writeRepairSettings(output io.Writer, config appconfig.Config, setOverride bool, settingsErr error) {
	fmt.Fprintln(output, "\nSettings")

	source := "default"

	switch {
	case setOverride:
		source = "--set"
	case config.SetName != "":
		source = "CHOP_EDGAR_SET"
	}

	setName := config.SetName
	if setName == "" {
		setName = "not configured"
	}

	fmt.Fprintf(output, "  Constituent set: %s (from %s)\n", setName, source)

	if config.SetName != "" && filepath.Base(config.SetName) == config.SetName && filepath.Ext(config.SetName) == "" {
		fmt.Fprintf(output, "  Manifest: %s\n", config.DataDir.Path("sets", config.SetName+".json"))
	}

	fmt.Fprintf(output, "  From year: %d\n", config.FromYear)
	fmt.Fprintf(output, "  Form types: %s\n", strings.Join(config.FormTypes, ", "))

	if settingsErr != nil {
		for problem := range strings.SplitSeq(settingsErr.Error(), "\n") {
			fmt.Fprintf(output, "  Invalid: %s\n", problem)
		}
	} else {
		fmt.Fprintln(output, "  Status: valid")
	}
}
