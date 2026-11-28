package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"wingman.com/chopstick/internal/constituents"
)

// CompanyOwnership is the ownership information currently known for an
// issuer. The slices are deliberately bounded for the local viewer.
type CompanyOwnership struct {
	Institutional       []InstitutionalCompanyPosition
	Beneficial          []BeneficialCompanyReport
	InsiderHoldings     []CompanyInsiderHolding
	InsiderTransactions []CompanyInsiderTransaction
}

// InstitutionalCompanyPosition is an effective Form 13F position that has an
// explicit security-to-issuer mapping from another ownership filing.
type InstitutionalCompanyPosition struct {
	Accession   string
	FormType    string
	FilingDate  string
	SourceURL   string
	ManagerCIK  string
	ManagerName string
	Period      string
	Security    string
	CUSIP       string
	Value       string
	Amount      string
	AmountType  string
	PutCall     string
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

// LoadCompanyOwnership returns ownership data tied to the supplied issuer CIK.
func (store *Store) LoadCompanyOwnership(ctx context.Context,
	cik string,
) (CompanyOwnership, error) {
	normalized, err := constituents.NormalizeCIK(cik)
	if err != nil {
		return CompanyOwnership{}, fmt.Errorf("normalize issuer CIK: %w", err)
	}

	issuerID := "cik:" + normalized

	var result CompanyOwnership

	if result.Institutional, err = store.companyInstitutional(
		ctx, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if result.Beneficial, err = store.companyBeneficial(
		ctx, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if result.InsiderHoldings, err = store.companyInsiderHoldings(
		ctx, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	if result.InsiderTransactions, err = store.companyInsiderTransactions(
		ctx, issuerID); err != nil {
		return CompanyOwnership{}, err
	}

	return result, nil
}

func (store *Store) companyInstitutional(ctx context.Context, issuerID string) ([]InstitutionalCompanyPosition, error) {
	rows, err := store.queries.CompanyInstitutional(ctx, sql.NullString{String: issuerID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("read company institutional positions: %w", err)
	}

	result := make([]InstitutionalCompanyPosition, len(rows))
	for i, row := range rows {
		result[i] = InstitutionalCompanyPosition{
			Accession:   row.Accession,
			FormType:    row.FormType,
			FilingDate:  row.FilingDate,
			SourceURL:   filingSourceURL(row.SourcePath),
			ManagerCIK:  row.CIK,
			ManagerName: row.Name,
			Period:      row.ReportPeriod,
			Security:    row.Title,
			CUSIP:       row.CUSIP,
			Value:       row.ReportedValue,
			Amount:      row.Amount,
			AmountType:  row.AmountType,
			PutCall:     row.PutCall,
		}
	}

	return result, nil
}

func (store *Store) companyBeneficial(ctx context.Context, issuerID string) ([]BeneficialCompanyReport, error) {
	rows, err := store.queries.CompanyBeneficial(ctx, issuerID)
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

func (store *Store) companyInsiderHoldings(ctx context.Context, issuerID string) ([]CompanyInsiderHolding, error) {
	rows, err := store.queries.CompanyInsiderHoldings(ctx, issuerID)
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

func (store *Store) companyInsiderTransactions(ctx context.Context, issuerID string) ([]CompanyInsiderTransaction, error) {
	rows, err := store.queries.CompanyInsiderTransactions(ctx, issuerID)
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
