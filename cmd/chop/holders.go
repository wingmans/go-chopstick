package main

import (
	"context"
	"errors"
	"os"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/operator"
	"wingmans/chopstick/internal/platform/ctxlog"

	filingstore "wingmans/chopstick/internal/edgar/filing/store"
)

type ownershipHoldersCLI struct {
	CIK      string `help:"Issuer CIK."                                                       required:""`
	Quarter  string `help:"Quarter end (YYYY-MM-DD). Defaults to the last completed quarter."`
	Database string `default:"${ownership_db}"                                                help:"Ownership SQLite database." placeholder:"path"`
}

func (c *ownershipHoldersCLI) Run(ctx context.Context, runtime *commandRuntime) (err error) {
	db, err := store.OpenReadOnly(ctx, c.Database)
	if err != nil {
		return store.SetupError(c.Database, err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	analysis, err := filingstore.OpenReadOnly(ctx, runtime.DataDir.Path("analysis.db"))
	switch {
	case err == nil:
		defer func() { err = errors.Join(err, analysis.Close()) }()
	case ctx.Err() != nil:
		return ctx.Err()
	case !errors.Is(err, os.ErrNotExist):
		ctxlog.FromContext(ctx).WarnContext(ctx, "open holder share counts", "error", err)
	}

	report, err := runtime.localRegister().LoadInstitutionalHolders(ctx, db, analysis,
		runtime.DataDir.Path("parsed"), c.CIK, c.Quarter)
	if err != nil {
		return err
	}

	return operator.PrintHolders(os.Stdout, report, runtime.Verbose)
}
