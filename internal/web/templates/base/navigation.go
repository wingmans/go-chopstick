// Package base defines the shared page shell and navigation.
package base

const (
	FilingsPath   = "/filings"
	OwnershipPath = "/ownership"
	NewsPath      = "/news"
	StatusPath    = "/status"
	ChartsPath    = "/charts"
	RegisterPath  = "/register"

	SICOptionsPath = RegisterPath + "/sic-options"
	CalendarPath   = RegisterPath + "/calendar"
	IndexesPath    = RegisterPath + "/indexes"
)

type moduleLink struct {
	path, label, description string
}

func moduleLinks() []moduleLink {
	return []moduleLink{
		{RegisterPath, "Register", "Securities and issuer identifiers"},
		{NewsPath, "News", "Recently discovered filings"},
		{FilingsPath, "Filings", "Companies and filing detail"},
		{OwnershipPath, "Ownership", "13F, beneficial and insider filings"},
		{ChartsPath, "Charts", "Stored stock prices and exchange rates"},
		{StatusPath, "Status", "Application availability"},
	}
}

// ModulePaths returns the public paths shown in the sidebar.
func ModulePaths() []string {
	modules := moduleLinks()

	paths := make([]string, 0, len(modules))
	for _, module := range modules {
		paths = append(paths, module.path)
	}

	return paths
}
