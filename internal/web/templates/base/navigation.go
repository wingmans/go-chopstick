// Package base defines the shared page shell and navigation.
package base

const (
	FilingsPath   = "/filings"
	OwnershipPath = "/ownership"
	NewsPath      = "/news"
	StatusPath    = "/status"
	ChartsPath    = "/charts"
	RegisterPath  = "/register"
)

type moduleLink struct {
	path, label, description string
}

func moduleLinks() []moduleLink {
	return []moduleLink{
		{FilingsPath, "Filings", "Companies and filing detail"},
		{OwnershipPath, "Ownership", "Beneficial and insider filings"},
		{NewsPath, "News", "Recently discovered filings"},
		{StatusPath, "Status", "Application availability"},
		{ChartsPath, "Charts", "Stored stock prices and exchange rates"},
		{RegisterPath, "Register", "Securities and issuer identifiers"},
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
