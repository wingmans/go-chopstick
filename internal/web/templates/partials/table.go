package partials

type TableOptions struct {
	Class        string
	Label        string
	BodyID       string
	FixedColumns bool
}

type TableColumn struct {
	Label  string
	Period string
}

func TableColumns(labels ...string) []TableColumn {
	columns := make([]TableColumn, len(labels))
	for i, label := range labels {
		columns[i] = TableColumn{Label: label}
	}

	return columns
}

func PeriodColumns(periods []string, includePeriod bool) []TableColumn {
	columns := make([]TableColumn, 1, len(periods)+1)
	columns[0] = TableColumn{Label: "Line item"}

	for _, period := range periods {
		column := TableColumn{Label: period}
		if includePeriod {
			column.Period = period
		}

		columns = append(columns, column)
	}

	return columns
}
