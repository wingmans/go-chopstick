package main

import (
	"context"
	"errors"
	"os"
	"strings"

	"wingmans/chopstick/internal/operator"
)

type taxonomyOptions struct {
	Noop      bool     `short:"n" help:"Preview the report without writing files"`
	File      string   `help:"Inspect one filing-view.json or filing.json" placeholder:"path"             short:"i"`
	CIK       string   `help:"Select locally parsed filings for this CIK"  placeholder:"cik"              short:"c"`
	Set       string   `help:"Select a constituent set"                    placeholder:"name"             short:"s"`
	FormTypes []string `help:"Select this form type; repeatable"           name:"form-type"               placeholder:"type"   short:"f"`
	Year      string   `help:"Select filings filed in this year"           placeholder:"year"             short:"y"`
	FromYear  int      `help:"First filing year to include"                placeholder:"year"`
	ToYear    int      `help:"Last filing year to include"                 placeholder:"year"`
	ParsedDir string   `default:"${parsed_dir}"                            help:"Parsed filing directory" placeholder:"path"   short:"d"`
	Taxonomy  string   `help:"Use a taxonomy JSON file"                    placeholder:"path"             short:"t"`
	Format    string   `default:"text"                                     enum:"text,json"               help:"Output format"`
	Output    string   `help:"Write output to this file"                   name:"out"                     placeholder:"path"   short:"o"`
}

type taxonomyCLI struct {
	Lint     taxonomyLintCLI     `cmd:"" help:"Lint compact filing views"`
	Coverage taxonomyCoverageCLI `cmd:"" help:"Report taxonomy coverage"`
}
type taxonomyLintCLI struct {
	taxonomyOptions `embed:""`
}
type taxonomyCoverageCLI struct {
	taxonomyOptions `embed:""`
}

func (c taxonomyOptions) run(ctx context.Context, runtime *commandRuntime, operation string,
) error {
	if strings.TrimSpace(c.File) != "" && c.hasSelection() {
		return errors.New("--file cannot be combined with filters")
	}

	if strings.TrimSpace(c.ParsedDir) == "" {
		return errors.New("--parsed-dir cannot be empty")
	}

	filter, err := operator.BuildFilter(runtime.DataDir, c.CIK, c.Set, c.FormTypes,
		c.Year, c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Taxonomy(ctx, os.Stdout, operator.TaxonomyConfig{
		Operation: operation, File: c.File, TaxonomyPath: c.Taxonomy,
		ParsedDir: c.ParsedDir, Filter: filter, SetName: c.Set,
		Format: c.Format, OutputPath: c.Output, Noop: c.Noop,
	})
}

func (c taxonomyOptions) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *taxonomyLintCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.run(ctx, runtime, "lint")
}

func (c *taxonomyCoverageCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	return c.run(ctx, runtime, "coverage")
}
