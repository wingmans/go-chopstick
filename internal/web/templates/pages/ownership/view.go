package ownership

import (
	ownershipstore "wingman.com/chopstick/internal/edgar/ownership/store"
)

type DirectoryView struct {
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
	Member    Member
	Data      ownershipstore.CompanyOwnership
	Coverage  []ownershipstore.Coverage
	Available bool
}
