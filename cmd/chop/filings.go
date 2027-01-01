package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"wingmans/chopstick/internal/edgar/ownership"
	"wingmans/chopstick/internal/edgar/sec"
	"wingmans/chopstick/internal/platform/appdata"

	"wingmans/chopstick/internal/operator"
)

type selectionCLI struct {
	CIK       string   `help:"Select filings for this CIK"       placeholder:"cik"  short:"c"`
	Set       string   `help:"Select a constituent set"          placeholder:"name"`
	FormTypes []string `help:"Select this form type; repeatable" name:"form-type"   placeholder:"type" short:"f"`
	Year      string   `help:"Select filings filed in this year" placeholder:"year" short:"y"`
	FromYear  int      `help:"First filing year to include"      placeholder:"year"`
	ToYear    int      `help:"Last filing year to include"       placeholder:"year"`
}

type filingsCLI struct {
	selectionCLI `embed:""`

	AccessionsFile *string `help:"Read SEC accession numbers, one per line"              placeholder:"path"`
	AnalysisDB     string  `default:"${analysis_db}"                                     help:"SQLite analysis database" placeholder:"path"`
	Reprocess      bool    `help:"Rebuild parsed results without forcing a new download" short:"r"`
	Noop           bool    `help:"Show planned work without changing files"              short:"n"`
}

type parseCLI struct {
	selectionCLI `embed:""`

	AnalysisDB string   `default:"${analysis_db}"                                help:"SQLite analysis database" placeholder:"path"`
	Files      []string `help:"Process this local submission; repeatable"        name:"file"                     placeholder:"path"`
	Reprocess  bool     `help:"Reparse explicit files or scan cached financial filings without the master index" short:"r"`
	Noop       bool     `help:"Show processing decisions without changing files" short:"n"`
}

type coverageCLI struct {
	Noop       bool     `short:"n" help:"Count coverage without writing the report"`
	Set        string   `help:"Select a constituent set"          placeholder:"name"                        short:"s"`
	CIK        string   `help:"Select filings for this CIK"       placeholder:"cik"                         short:"c"`
	FormTypes  []string `help:"Select this form type; repeatable" name:"form-type"                          placeholder:"type" short:"f"`
	FromYear   int      `help:"First filing year to include"      placeholder:"year"`
	ToYear     int      `help:"Last filing year to include"       placeholder:"year"`
	Master     string   `default:"${master}"                      help:"Master TSV path"                    placeholder:"path" short:"m"`
	IndexesDir string   `default:"${indexes_dir}"                 help:"Quarterly indexes directory"        placeholder:"path"`
	FilingsDir string   `default:"${filings_dir}"                 help:"Downloaded filings directory"       placeholder:"path"`
	ParsedDir  string   `default:"${parsed_dir}"                  help:"Optional parser artifact directory" placeholder:"path" short:"d"`
	AnalysisDB string   `default:"${analysis_db}"                 help:"Analysis database path"             placeholder:"path"`
	Output     string   `default:"${coverage_output}"             help:"JSON report path"                   name:"out"         short:"o"`
}

func (s selectionCLI) filter(dir appdata.Dir) (sec.IndexFilter, error) {
	return operator.BuildFilter(dir, s.CIK, s.Set, s.FormTypes, s.Year,
		s.FromYear, s.ToYear)
}

func (c *filingsCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter, err := c.filter(runtime.DataDir)
	if err != nil {
		return err
	}

	if c.AccessionsFile != nil {
		filter.Accessions, err = readAccessions(*c.AccessionsFile)
		if err != nil {
			return err
		}
	}

	userAgent := runtime.UserAgent
	if strings.TrimSpace(userAgent) == "" {
		return errors.New("CHOP_SEC_USER_AGENT cannot be empty")
	}

	var client *http.Client
	if !c.Noop {
		client, err = runtime.secClient()
		if err != nil {
			return err
		}
		defer client.CloseIdleConnections()
	}

	return operator.DownloadFilings(ctx, client, os.Stdout, runtime.Logger,
		operator.DownloadFilingsConfig{
			DataDir:    runtime.DataDir,
			MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
			AnalysisDB: c.AnalysisDB,
			Download: sec.FilingDownloadConfig{
				Directory: runtime.DataDir.Path("cache", "filings"),
				UserAgent: userAgent,
				BaseURL:   runtime.BaseURL,
				Noop:      c.Noop,
			},
			Filter: filter, SetName: c.Set, Reprocess: c.Reprocess,
		})
}

func readAccessions(path string) (map[string]struct{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read --accessions-file: %w", err)
	}

	accessions := make(map[string]struct{})

	for i, line := range strings.Split(string(data), "\n") {
		number := strings.TrimSpace(line)
		if number == "" {
			continue
		}

		if accession, err := ownership.AccessionFromPath(number); err != nil || accession != number {
			return nil, fmt.Errorf("%s:%d: invalid SEC accession %q", path, i+1, number)
		}

		accessions[number] = struct{}{}
	}

	if len(accessions) == 0 {
		return nil, errors.New("--accessions-file contains no accession numbers")
	}

	return accessions, nil
}

func (c *parseCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	if len(c.Files) > 0 && c.hasSelection() {
		return errors.New("--file cannot be combined with filing filters")
	}

	for _, path := range c.Files {
		if filepath.Ext(path) != ".txt" {
			return errors.New("--file must name a .txt submission")
		}
	}

	filter, err := c.filter(runtime.DataDir)
	if err != nil {
		return err
	}

	return operator.ProcessSubmissions(ctx, os.Stdout, runtime.Logger, operator.ParseConfig{
		DataDir:    runtime.DataDir,
		Files:      c.Files,
		MasterPath: runtime.DataDir.Path("cache", "indexes", "master.tsv"),
		AnalysisDB: c.AnalysisDB, Filter: filter,
		Noop: c.Noop, Reprocess: c.Reprocess,
	})
}

func (c *parseCLI) hasSelection() bool {
	return c.CIK != "" || c.Set != "" || len(c.FormTypes) > 0 ||
		c.Year != "" || c.FromYear != 0 || c.ToYear != 0
}

func (c *coverageCLI) Run(ctx context.Context, runtime *commandRuntime) error {
	filter, err := operator.BuildFilter(runtime.DataDir, c.CIK, c.Set, c.FormTypes, "",
		c.FromYear, c.ToYear)
	if err != nil {
		return err
	}

	return operator.Coverage(ctx, os.Stdout, runtime.Logger, operator.CoverageConfig{
		Noop:       c.Noop,
		MasterPath: c.Master, IndexesDir: c.IndexesDir,
		FilingsDir: c.FilingsDir, ParsedDir: c.ParsedDir,
		AnalysisDB: c.AnalysisDB, OutputPath: c.Output,
		Filter: filter, SetName: c.Set,
	})
}
