package register

import (
	"archive/zip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"wingmans/chopstick/internal/register/dbgen"
)

const (
	submissionsSource = "submissions"
	submissionsURL    = "https://www.sec.gov/Archives/edgar/daily-index/bulkdata/submissions.zip"
)

type submissionFiler struct {
	CIK            string `json:"cik"`
	Name           string `json:"name"`
	EntityType     string `json:"entityType"`
	SIC            string `json:"sic"`
	SICDescription string `json:"sicDescription"`
	Phone          string `json:"phone"`
	Website        string `json:"website"`
	IRWebsite      string `json:"investorWebsite"`
	FiscalYearEnd  string // The SEC's fiscalYearEnd key matches this field case-insensitively.
	Addresses      struct {
		Business submissionAddress `json:"business"`
		Mailing  submissionAddress `json:"mailing"`
	} `json:"addresses"`
	FormerNames []struct {
		Name string `json:"name"`
		From string `json:"from"`
		To   string `json:"to"`
	} `json:"formerNames"`
	Tickers   []string `json:"tickers"`
	Exchanges []string `json:"exchanges"`
}

type submissionAddress struct {
	Street1     string `json:"street1"`
	Street2     string `json:"street2"`
	City        string `json:"city"`
	RegionCode  string `json:"stateOrCountry"`
	Region      string `json:"stateOrCountryDescription"`
	PostalCode  string `json:"zipCode"`
	Country     string `json:"country"`
	CountryCode string `json:"countryCode"`
}

func storeSubmissions(ctx context.Context, queries *dbgen.Queries, path, date string) (int, int64, error) {
	return walkSubmissions(ctx, path, func(cik string, filer submissionFiler) error {
		return storeSubmission(ctx, queries, filer, cik, date)
	})
}

func walkSubmissions(ctx context.Context, path string, visit func(string, submissionFiler) error) (int, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return 0, 0, err
	}

	size := info.Size()

	archive, err := zip.NewReader(file, size)
	if err != nil {
		return 0, size, err
	}

	count := 0

	for _, entry := range archive.File {
		name, hasPrefix := strings.CutPrefix(entry.Name, "CIK")

		cik, hasSuffix := strings.CutSuffix(name, ".json")
		if !hasPrefix || !hasSuffix || len(cik) != 10 || strings.Trim(cik, "0123456789") != "" {
			continue
		}

		if err := ctx.Err(); err != nil {
			return 0, size, err
		}

		filer, err := readSubmission(entry, cik)
		if err != nil {
			return 0, size, fmt.Errorf("%s: %w", entry.Name, err)
		}

		if err := visit(cik, filer); err != nil {
			return 0, size, fmt.Errorf("%s: %w", entry.Name, err)
		}

		count++
	}

	if count == 0 {
		return 0, size, errors.New("no filer profiles found in submissions ZIP")
	}

	return count, size, nil
}

func readSubmission(entry *zip.File, cik string) (submissionFiler, error) {
	file, err := entry.Open()
	if err != nil {
		return submissionFiler{}, err
	}
	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	if err != nil {
		return submissionFiler{}, err
	}

	var filer submissionFiler
	if err := json.Unmarshal(data, &filer); err != nil {
		return submissionFiler{}, err
	}

	reportedCIK, err := normalizeCIK(filer.CIK)
	if err != nil {
		return submissionFiler{}, err
	}

	if reportedCIK != cik {
		return submissionFiler{}, fmt.Errorf("reported CIK %q differs from filename CIK %s", filer.CIK, cik)
	}

	return filer, nil
}

func storeSubmission(ctx context.Context, queries *dbgen.Queries, filer submissionFiler, cik, date string) error {
	if err := queries.UpsertFiler(ctx, filer.profile(cik, date)); err != nil {
		return err
	}

	for _, former := range filer.FormerNames {
		name := strings.TrimSpace(former.Name)
		if name == "" {
			continue
		}

		if err := queries.CreateFormerName(ctx, dbgen.CreateFormerNameParams{
			CIK: cik, ObservedOn: date, Name: name, ValidFrom: submissionDate(former.From), ValidTo: submissionDate(former.To),
		}); err != nil {
			return err
		}
	}

	return nil
}

func (f submissionFiler) profile(cik, date string) dbgen.UpsertFilerParams {
	business, mailing := f.Addresses.Business, f.Addresses.Mailing
	name := strings.TrimSpace(f.Name)

	return dbgen.UpsertFilerParams{
		CIK:                cik,
		ObservedOn:         date,
		Name:               name,
		SearchName:         normalizeSearchName(name),
		EntityType:         submissionText(f.EntityType),
		SICCode:            submissionText(normalizeSIC(f.SIC)),
		SICLabel:           submissionText(f.SICDescription),
		Phone:              submissionText(f.Phone),
		Website:            submissionText(f.Website),
		IRWebsite:          submissionText(f.IRWebsite),
		FiscalYearEnd:      submissionText(normalizeFiscalYearEnd(f.FiscalYearEnd)),
		BusinessStreet1:    submissionText(business.Street1),
		BusinessStreet2:    submissionText(business.Street2),
		BusinessCity:       submissionText(business.City),
		BusinessRegionCode: submissionText(business.RegionCode),
		BusinessRegion:     submissionText(business.Region),
		BusinessPostalCode: submissionText(business.PostalCode),
		BusinessCountry:    business.country(),
		MailingStreet1:     submissionText(mailing.Street1),
		MailingStreet2:     submissionText(mailing.Street2),
		MailingCity:        submissionText(mailing.City),
		MailingRegionCode:  submissionText(mailing.RegionCode),
		MailingRegion:      submissionText(mailing.Region),
		MailingPostalCode:  submissionText(mailing.PostalCode),
		MailingCountry:     mailing.country(),
	}
}

func (a submissionAddress) country() sql.NullString {
	if country := submissionText(a.Country); country.Valid {
		return country
	}

	return submissionText(a.CountryCode)
}

func submissionText(value string) sql.NullString {
	value = strings.TrimSpace(value)

	return sql.NullString{String: value, Valid: value != ""}
}

func submissionDate(value string) string {
	date, _, _ := strings.Cut(value, "T")
	if validDate(date) {
		return date
	}

	return ""
}
