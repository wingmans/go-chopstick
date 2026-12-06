package partials

func ShortAccession(accession string) string {
	if len(accession) <= 10 {
		return accession
	}

	return accession[len(accession)-10:]
}

func DashIfEmpty(value string) string {
	if value == "" {
		return "-"
	}

	return value
}
