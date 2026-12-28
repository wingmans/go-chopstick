package main

import (
	"context"
	"errors"
	"os"
	"wingmans/chopstick/internal/edgar/ownership/store"
	"wingmans/chopstick/internal/operator"
)

type ownershipQualityCLI struct {
	CIK     string `help:"Limit evidence to one manager CIK"`
	Quarter string `help:"Limit review to one report quarter end (YYYY-MM-DD)"`

	Issue string `default:"all" enum:"all,gap,disclosure,count,value,scale,order,placeholder" help:"Filter by issue (${enum})"`

	CSV      bool   `help:"Write evidence as CSV to stdout"`
	Database string `default:"${ownership_db}"              help:"Ownership SQLite database" placeholder:"path"`
}

func (c *ownershipQualityCLI) Run(ctx context.Context, runtime *commandRuntime) (err error) {
	db, err := store.OpenReadOnly(ctx, c.Database)
	if err != nil {
		return store.SetupError(c.Database, err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	return operator.OwnershipQuality(ctx, db, os.Stdout, operator.QualityOptions{
		CIK: c.CIK, Quarter: c.Quarter, Issue: c.Issue, CSV: c.CSV, Verbose: runtime.Verbose,
	})
}
