package main

import (
	"context"
	"errors"
	"os"

	"wingmans/chopstick/internal/operator"
)

type artifactOptions struct {
	CIK          string `help:"Filing CIK"              placeholder:"cik"                 required:""`
	Accession    string `help:"Filing accession number" placeholder:"number"              required:""`
	ArtifactsDir string `default:"${artifacts_dir}"     help:"Disposable artifact root"   placeholder:"path"`
	ParsedDir    string `default:"${parsed_dir}"        help:"Parsed filing directory"    placeholder:"path"`
	FilingsDir   string `default:"${filings_dir}"       help:"Raw filing cache directory" placeholder:"path"`
}

type artifactsCLI struct {
	List    artifactListCLI    `cmd:"" help:"List source documents"`
	Extract artifactExtractCLI `cmd:"" help:"Extract source documents"`
	Serve   artifactServeCLI   `cmd:"" help:"Serve extracted documents"`
	Clean   artifactCleanCLI   `cmd:"" help:"Clean extracted documents"`
}

type artifactListCLI struct {
	artifactOptions `embed:""`
}
type artifactCleanCLI struct {
	Noop            bool `short:"n" help:"Check the bundle without removing it"`
	artifactOptions `embed:""`

	Confirm bool `help:"Confirm removal of the extracted document bundle"`
}
type artifactExtractCLI struct {
	Noop            bool `short:"n" help:"Show matched documents without extracting them"`
	artifactOptions `embed:""`

	Types     []string `help:"Extract a document type; repeatable" name:"type"     placeholder:"type"`
	Documents []string `help:"Extract one filename; repeatable"    name:"document" placeholder:"name"`
	All       bool     `help:"Extract every document"`
}
type artifactServeCLI struct {
	artifactOptions `embed:""`

	Address string `default:"127.0.0.1:8091" help:"Viewer listen address; loopback only" placeholder:"host:port"`
}

func artifactConfig(operation string, options artifactOptions) operator.ArtifactsConfig {
	return operator.ArtifactsConfig{
		Operation: operation, CIK: options.CIK,
		Accession: options.Accession, ParsedDir: options.ParsedDir,
		FilingsDir: options.FilingsDir, ArtifactsDir: options.ArtifactsDir,
	}
}

func (c *artifactListCLI) Run(ctx context.Context) error {
	return operator.Artifacts(ctx, os.Stdout,
		artifactConfig("list", c.artifactOptions))
}

func (c *artifactCleanCLI) Run(ctx context.Context) error {
	if !c.Noop && !c.Confirm {
		return errors.New("--confirm is required")
	}

	cfg := artifactConfig("clean", c.artifactOptions)
	cfg.Noop = c.Noop

	return operator.Artifacts(ctx, os.Stdout, cfg)
}

func (c *artifactExtractCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("extract", c.artifactOptions)
	cfg.Noop = c.Noop
	cfg.Types = c.Types
	cfg.Filenames = c.Documents
	cfg.All = c.All

	return operator.Artifacts(ctx, os.Stdout, cfg)
}

func (c *artifactServeCLI) Run(ctx context.Context) error {
	cfg := artifactConfig("serve", c.artifactOptions)
	cfg.Address = c.Address

	return operator.Artifacts(ctx, os.Stdout, cfg)
}
