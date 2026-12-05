package ownership

import (
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
	"wingman.com/chopstick/internal/web/ui"
)

type DirectoryView struct {
	Page      ui.Page
	SetName   string
	SetAsOf   string
	Query     string
	Members   []Member
	Available bool
}

type Member struct {
	CIK    string
	Ticker string
	Name   string
}

type CompanyView struct {
	Page      ui.Page
	Member    Member
	Data      ownershipstore.CompanyOwnership
	Coverage  []ownershipstore.Coverage
	Available bool
}
