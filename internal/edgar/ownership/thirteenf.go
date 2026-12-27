package ownership

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"wingmans/chopstick/internal/constituents"
	"wingmans/chopstick/internal/edgar/parser"
)

func parse13F(ctx context.Context, path string, documents []parser.SubmissionDocument, filing *Filing) error {
	document, err := primaryDocument(documents, filing.FormType)
	if err != nil {
		return err
	}

	root, err := parseDocument(ctx, path, document)
	if err != nil {
		return err
	}

	if root.name != "edgarSubmission" {
		return fmt.Errorf("unexpected Form 13F root %q", root.name)
	}

	submissionType := NormalizeFormType(firstDescendantText(root,
		"submissionType"))
	if submissionType != filing.FormType {
		return fmt.Errorf("document type %q does not match submission %q",
			submissionType, filing.FormType)
	}

	formData := root.child("formData")
	filing.PreviousAccession = firstDescendantText(root,
		"previousAccessionNumber")

	cover := formData.child("coverPage")
	if cover == nil {
		return errors.New("form 13F has no cover page")
	}

	reportPeriod := normalizeDate(cover.value("reportCalendarOrQuarter"))
	if reportPeriod == "" {
		reportPeriod = normalizeDate(firstDescendantText(root,
			"periodOfReport"))
	}

	if reportPeriod != "" {
		filing.ReportDate = reportPeriod
	}

	managerCIK := ""
	if credentials := root.path("headerData", "filerInfo", "filer",
		"credentials"); credentials != nil {
		managerCIK = credentials.value("cik")
	}

	if managerCIK == "" {
		managerCIK = firstDescendantText(root.child("headerData"), "cik")
	}

	managerName := cover.value("filingManager", "name")
	if managerName == "" {
		return errors.New("form 13F has no filing manager name")
	}

	filing.Parties = append(filing.Parties, Party{
		Key: "manager", CIK: managerCIK, Name: managerName,
		Role: "manager",
	})
	filing.Amendment = filing.Amendment ||
		parseBoolean(cover.value("isAmendment"))
	filing.AmendmentType = normalizeAmendmentType(
		cover.value("amendmentInfo", "amendmentType"))

	filing.AmendmentNumber = cover.value("amendmentNo")

	filing.ReportKind = strings.ToUpper(strings.Join(strings.Fields(
		cover.value("reportType")), " "))
	if filing.Amendment && filing.AmendmentType == "" {
		filing.AmendmentType = "RESTATEMENT"
	}

	row := 0
	for _, manager := range cover.path("otherManagersInfo").childrenNamed(
		"otherManager") {
		row++
		// Keep the referenced manager distinct from the filer. A missing
		// or invalid CIK leaves the reference local to this filing.
		cik, _ := constituents.NormalizeCIK(manager.value("cik"))
		filing.Parties = append(filing.Parties, Party{
			Key: fmt.Sprintf("reporting_manager:%d", row), Role: "reporting_manager",
			CIK: cik, Name: manager.value("name"),
		})
		filing.InstitutionalNotices = append(filing.InstitutionalNotices,
			InstitutionalNotice{
				Row: row, ManagerKey: "manager", ReportPeriod: reportPeriod,
				Kind:                 "reporting",
				ReportingManagerName: manager.value("name"),
				ReportingManagerFile: manager.value("form13FFileNumber"),
			})
	}

	summary := formData.child("summaryPage")
	if summary != nil {
		filing.InstitutionalSummary = &InstitutionalSummary{
			EntryCount:           summary.value("tableEntryTotal"),
			TotalValue:           summary.value("tableValueTotal"),
			IncludedManagerCount: summary.value("otherIncludedManagersCount"),
			ConfidentialOmitted: parseBoolean(
				summary.value("isConfidentialOmitted")),
		}
	}

	for _, wrapper := range summary.path("otherManagers2Info").childrenNamed(
		"otherManager2") {
		manager := wrapper.child("otherManager")
		if manager == nil {
			continue
		}

		row++
		filing.InstitutionalNotices = append(filing.InstitutionalNotices,
			InstitutionalNotice{
				Row: row, ManagerKey: "manager", ReportPeriod: reportPeriod,
				Kind:                 "included",
				ReportingManagerName: manager.value("name"),
				ReportingManagerFile: manager.value("form13FFileNumber"),
			})
	}

	tables := documentsOfType(documents, "INFORMATION TABLE")
	for _, informationDocument := range tables {
		positions, err := parse13FInformationTable(ctx, path,
			informationDocument, len(filing.InstitutionalPositions),
			reportPeriod)
		if err != nil {
			return err
		}

		// A zero-entry filing can contain one blank placeholder, even
		// with a real CUSIP. It cannot establish that the manager exited.
		if len(tables) == 1 && len(positions) == 1 && is13FPlaceholder(filing.InstitutionalSummary, positions[0]) {
			filing.Diagnostic = "incomplete 13F information table: blank issuer placeholder in zero-entry filing"

			continue
		}

		for i := range positions {
			if positions[i].IssuerName == "" || positions[i].CUSIP == "" {
				return fmt.Errorf("decode %s row %d: position is missing issuer name or CUSIP",
					informationDocument.Filename, positions[i].Row)
			}
		}

		filing.InstitutionalPositions = append(
			filing.InstitutionalPositions, positions...)
	}

	for _, position := range filing.InstitutionalPositions {
		key := "cusip:" + position.CUSIP
		found := false

		for _, security := range filing.Securities {
			if security.Key == key {
				found = true

				break
			}
		}

		if !found {
			filing.Securities = append(filing.Securities, Security{
				Key: key, Title: position.IssuerName,
				Class: position.Class, Kind: "reported", CUSIP: position.CUSIP,
			})
		}
	}

	return nil
}

func is13FPlaceholder(summary *InstitutionalSummary, p InstitutionalPosition) bool {
	return summary != nil && summary.EntryCount == "0" && summary.TotalValue == "0" &&
		p.IssuerName == "" && p.CUSIP != "" && p.Amount == "0" && p.Value == "0"
}

func parse13FInformationTable(ctx context.Context, path string,
	document parser.SubmissionDocument, rowOffset int, reportPeriod string,
) ([]InstitutionalPosition, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open submission: %w", err)
	}
	defer func() { _ = file.Close() }()

	decoder := newXMLDecoder(io.NewSectionReader(file, document.ContentOffset,
		document.ContentLength))

	var positions []InstitutionalPosition

	seenRoot := false

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", document.Filename, err)
		}

		switch value := token.(type) {
		case xml.StartElement:
			if !seenRoot {
				if value.Name.Local != "informationTable" {
					return nil, fmt.Errorf("unexpected information table root %q",
						value.Name.Local)
				}

				seenRoot = true

				continue
			}

			if value.Name.Local != "infoTable" {
				continue
			}

			element, err := readXMLElement(ctx, decoder, value, 1)
			if err != nil {
				return nil, fmt.Errorf("decode %s row: %w",
					document.Filename, err)
			}

			position := read13FPosition(element,
				rowOffset+len(positions)+1, reportPeriod)
			positions = append(positions, position)
		case xml.Directive:
			return nil, errors.New("XML directives are not supported")
		}
	}

	if !seenRoot {
		return nil, errors.New("information table has no XML root")
	}

	return positions, nil
}

func read13FPosition(element *xmlElement, row int, reportPeriod string) InstitutionalPosition {
	return InstitutionalPosition{
		Row: row, ManagerKey: "manager", ReportPeriod: reportPeriod,
		IssuerName:           element.value("nameOfIssuer"),
		Class:                element.value("titleOfClass"),
		CUSIP:                strings.ToUpper(element.value("cusip")),
		FIGI:                 strings.ToUpper(element.value("figi")),
		Value:                element.value("value"),
		Amount:               element.value("shrsOrPrnAmt", "sshPrnamt"),
		AmountType:           element.value("shrsOrPrnAmt", "sshPrnamtType"),
		PutCall:              element.value("putCall"),
		InvestmentDiscretion: element.value("investmentDiscretion"),
		OtherManagers:        element.value("otherManager"),
		VotingSole:           element.value("votingAuthority", "Sole"),
		VotingShared:         element.value("votingAuthority", "Shared"),
		VotingNone:           element.value("votingAuthority", "None"),
	}
}

func firstDescendantText(root *xmlElement, name string) string {
	values := root.descendants(name)
	if len(values) == 0 {
		return ""
	}

	return values[0].text()
}

func normalizeAmendmentType(value string) string {
	value = strings.ToUpper(strings.Join(strings.Fields(value), " "))
	switch value {
	case "NEW HOLDINGS", "NEW HOLDING", "ADD NEW HOLDINGS":
		return "NEW HOLDINGS"
	case "RESTATEMENT", "RESTATED":
		return "RESTATEMENT"
	default:
		return value
	}
}
