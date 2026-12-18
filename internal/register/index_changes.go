package register

import "wingmans/chopstick/internal/constituents"

type IndexChanges struct {
	Added, Removed []constituents.Member
	Renamed        []IndexTickerChange
}

type IndexTickerChange struct {
	From, To constituents.Member
}

func compareIndexMembers(previous, current []constituents.Member) IndexChanges {
	var changes IndexChanges

	matchedBefore := make([]bool, len(previous))
	matchedNow := make([]bool, len(current))

	beforeISIN, nowISIN := uniqueISINs(previous), uniqueISINs(current)
	for i, member := range current {
		j, found := beforeISIN[member.ISIN]
		if !found || j < 0 || nowISIN[member.ISIN] < 0 {
			continue
		}

		matchedBefore[j], matchedNow[i] = true, true
		if previous[j].Ticker != member.Ticker {
			changes.Renamed = append(changes.Renamed, IndexTickerChange{From: previous[j], To: member})
		}
	}

	type identity struct{ cik, ticker, name string }

	key := func(member constituents.Member) identity {
		id := identity{cik: member.CIK, ticker: member.Ticker}
		// Unresolved holdings can share a ticker or have only a dash.
		if member.CIK == "" {
			id.name = member.Name
		}

		return id
	}

	remaining := make(map[identity]int)

	for i, member := range previous {
		if !matchedBefore[i] {
			remaining[key(member)] = i
		}
	}

	for i, member := range current {
		if matchedNow[i] {
			continue
		}

		j, found := remaining[key(member)]
		if found && (previous[j].ISIN == "" || member.ISIN == "" || previous[j].ISIN == member.ISIN) {
			matchedBefore[j] = true
		} else {
			changes.Added = append(changes.Added, member)
		}
	}

	for i, member := range previous {
		if !matchedBefore[i] {
			changes.Removed = append(changes.Removed, member)
		}
	}

	return changes
}

func uniqueISINs(members []constituents.Member) map[string]int {
	positions := make(map[string]int)

	for i, member := range members {
		if member.ISIN == "" {
			continue
		}

		if _, found := positions[member.ISIN]; found {
			positions[member.ISIN] = -1
		} else {
			positions[member.ISIN] = i
		}
	}

	return positions
}
