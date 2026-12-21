package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/ownership/store/dbgen"
)

// CompanyOwnership contains the bounded beneficial and insider ownership
// reports shown for an issuer.
type CompanyOwnership struct {
	Beneficial          []BeneficialCompanyReport
	InsiderHoldings     []CompanyInsiderHolding
	InsiderTransactions []CompanyInsiderTransaction
}

// BeneficialCompanyReport is the latest Schedule 13D/G state for an owner and
// security.
type BeneficialCompanyReport struct {
	Accession  string
	FormType   string
	FilingDate string
	SourceURL  string
	OwnerCIK   string
	OwnerName  string
	EventDate  string
	Security   string
	CUSIP      string
	Shares     string
	Percentage string
}

// CompanyInsiderHolding is the latest reported holding for an insider and
// security.
type CompanyInsiderHolding struct {
	Accession        string
	FormType         string
	FilingDate       string
	SourceURL        string
	OwnerCIK         string
	OwnerName        string
	AsOfDate         string
	Security         string
	Amount           string
	DirectOrIndirect string
	Derivative       bool
}

// CompanyInsiderTransaction is a recent Form 3/4/5 transaction.
type CompanyInsiderTransaction struct {
	Accession        string
	FormType         string
	FilingDate       string
	SourceURL        string
	OwnerCIK         string
	OwnerName        string
	TransactionDate  string
	Security         string
	Code             string
	AcquiredDisposed string
	Amount           string
	Price            string
	SharesAfter      string
}

// LoadCompanyOwnership returns beneficial and insider ownership from one snapshot.
func (store *Store) LoadCompanyOwnership(ctx context.Context,
	cik string,
) (CompanyOwnership, error) {
	normalized, err := constituents.NormalizeCIK(cik)
	if err != nil {
		return CompanyOwnership{}, fmt.Errorf("normalize issuer CIK: %w", err)
	}

	tx, err := store.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return CompanyOwnership{}, fmt.Errorf("begin company ownership read: %w", err)
	}

	defer func() { _ = tx.Rollback() }()

	issuerID := "cik:" + normalized
	queries := store.queries.WithTx(tx)

	var result CompanyOwnership

	if result.Beneficial, err = companyBeneficial(ctx, queries, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if result.InsiderHoldings, err = companyInsiderHoldings(ctx, queries, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if result.InsiderTransactions, err = companyInsiderTransactions(ctx, queries, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if err := tx.Commit(); err != nil {
		return CompanyOwnership{}, fmt.Errorf("finish company ownership read: %w", err)
	}

	return result, nil
}

func companyBeneficial(ctx context.Context, queries *dbgen.Queries, issuerID string) ([]BeneficialCompanyReport, error) {
	rows, err := queries.ListCompanyBeneficialReports(ctx, issuerID)
	if err != nil {
		return nil, fmt.Errorf("read company beneficial ownership: %w", err)
	}

	result := make([]BeneficialCompanyReport, len(rows))
	for i, row := range rows {
		result[i] = BeneficialCompanyReport{
			Accession:  row.Accession,
			FormType:   row.FormType,
			FilingDate: row.FilingDate,
			SourceURL:  filingSourceURL(row.SourcePath),
			OwnerCIK:   row.CIK,
			OwnerName:  row.Name,
			EventDate:  row.EventDate,
			Security:   row.Title,
			CUSIP:      row.CUSIP,
			Shares:     row.Shares,
			Percentage: row.Percentage,
		}
	}

	return result, nil
}

func companyInsiderHoldings(ctx context.Context, queries *dbgen.Queries, issuerID string) ([]CompanyInsiderHolding, error) {
	rows, err := queries.ListCompanyInsiderHoldings(ctx, issuerID)
	if err != nil {
		return nil, fmt.Errorf("read company insider holdings: %w", err)
	}

	result := make([]CompanyInsiderHolding, len(rows))
	for i, row := range rows {
		result[i] = CompanyInsiderHolding{
			Accession:        row.Accession,
			FormType:         row.FormType,
			FilingDate:       row.FilingDate,
			SourceURL:        filingSourceURL(row.SourcePath),
			OwnerCIK:         row.CIK,
			OwnerName:        row.Name,
			AsOfDate:         row.AsOfDate,
			Security:         row.Title,
			Amount:           row.Amount,
			DirectOrIndirect: row.DirectOrIndirect,
			Derivative:       row.IsDerivative != 0,
		}
	}

	return result, nil
}

func companyInsiderTransactions(ctx context.Context, queries *dbgen.Queries, issuerID string) ([]CompanyInsiderTransaction, error) {
	rows, err := queries.ListCompanyInsiderTransactions(ctx, issuerID)
	if err != nil {
		return nil, fmt.Errorf("read company insider transactions: %w", err)
	}

	result := make([]CompanyInsiderTransaction, len(rows))
	for i, row := range rows {
		result[i] = CompanyInsiderTransaction{
			Accession:        row.Accession,
			FormType:         row.FormType,
			FilingDate:       row.FilingDate,
			SourceURL:        filingSourceURL(row.SourcePath),
			OwnerCIK:         row.CIK,
			OwnerName:        row.Name,
			TransactionDate:  row.TransactionDate,
			Security:         row.Title,
			Code:             row.TransactionCode,
			AcquiredDisposed: row.AcquiredDisposed,
			Amount:           row.Amount,
			Price:            row.Price,
			SharesAfter:      row.SharesAfter,
		}
	}

	return result, nil
}

func filingSourceURL(sourcePath string) string {
	const marker = "edgar/data/"

	index := strings.Index(strings.ToLower(sourcePath), marker)
	if index < 0 {
		return ""
	}

	return "https://www.sec.gov/Archives/" + sourcePath[index:]
}

// MappingEvidence pairs a 13F identifier with any disclosed Schedule 13D/G issuer.
type MappingEvidence = dbgen.ListMappingEvidenceRow

func (store *Store) MappingEvidence(ctx context.Context, asOf string) ([]MappingEvidence, error) {
	return store.queries.ListMappingEvidence(ctx, asOf)
}
