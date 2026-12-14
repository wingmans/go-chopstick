package calendar

import (
	"regexp"
	"slices"
	"strings"
	"wingmans/chopstick/internal/edgar/parser"
)

type milestoneRule struct {
	name  string
	label *regexp.Regexp
}

type eventRule struct {
	kind, forms string
	cue         *regexp.Regexp
	milestones  []milestoneRule
}

func pattern(text string) *regexp.Regexp { return regexp.MustCompile("(?i)" + text) }

func milestone(name, cue string) milestoneRule {
	return milestoneRule{name: name, label: pattern(cue)}
}

const (
	currentReports = "8-K|6-K"
	companyReports = currentReports + "|10-K|10-Q|20-F|40-F"
	releaseLabel   = `\b(?:release (?:of (?:its |the )?)?(?:\w+ ){0,4}(?:earnings|results)|(?:reports?|reported|announc\w+|` +
		`releas\w+|publish\w+)\s+(?:\w+\s+){0,5}(?:financial |quarterly |annual )?results|(?:earnings|results) (?:release|announcement|` +
		`publication)(?: date)?)\b`
	callLabel = `\b(?:earnings call|conference call|results call|live webcast|earnings webcast|` +
		`discussion of (?:\w+\s+){0,6}earnings with (?:security |financial )?analysts)\b`
	meetingLabel = `\b(?:(?:annual|special|general|shareholders?[’']?|stockholders?[’']?)\s+meeting` +
		`(?: of (?:the )?(?:shareholders|stockholders|shareowners))?|meeting (?:of (?:the )?)?(?:shareholders|stockholders|shareowners)|` +
		`meeting date)\b`
	releaseContext = `\b(?:earnings release|financial results|results of operations|operating results|` +
		`(?:quarter|quarterly|annual|full[- ]year|fiscal)\s+(?:\d{4}\s+)?results|` +
		`results (?:for|of) (?:\w+[ -]){0,5}(?:quarter|year))\b`
)

var (
	earningsPeriod = regexp.MustCompile(`(?i)(?:fiscal year|quarter|months?|year)\s+ended\s+(` + dateText + `)`)
	dividendAmount = regexp.MustCompile(`(?i)(?:(US\$|C\$|\$|€|£|USD|CAD|EUR|GBP)\s*)(\d+(?:\.\d+)?)\s*(?:per|a|` +
		`for each)\s+(?:common |ordinary )?share`)
	ratio = regexp.MustCompile(`(?i)\b(\d+|one|two|three|four|five|six|seven|eight|nine|ten)\s*[- ](?:for|` +
		`new shares? for(?: every)?)\s*[- ]?(\d+|one|two|three|four|five|six|seven|eight|nine|ten)\b`)
	distributionRatio = regexp.MustCompile(`(?i)\b(\d+|one|two|three|four|five|six|seven|eight|nine|` +
		`ten)\s+(?:\w+\s+){0,5}shares?\s+(?:will be distributed\s+)?for every\s+(\d+|one|two|three|four|five|six|seven|eight|nine|ten)\b`)
	cancelled = regexp.MustCompile(`(?i)\b(?:cancel(?:led|ed|lation)|terminated|called off)\b`)
	revised   = regexp.MustCompile(`(?i)\b(?:reschedul\w*|postpon\w*|revised|previously scheduled|updated timetable)\b`)
	forward   = regexp.MustCompile(`(?i)\b(?:will|expects?|expected|anticipated|scheduled|proposed|indicative|intends?|would)\b`)
	completed = regexp.MustCompile(`(?i)\b(?:completed|occurred|was held|were held|became effective|commenced|began|` +
		`were admitted|reported|released|declared|approved|announced|signed|paid|distributed)\b`)
	resale          = regexp.MustCompile(`(?i)\b(?:resale by|for resale|selling securityholders?|selling shareholders?)\b`)
	separation      = regexp.MustCompile(`(?i)\b(?:spin[- ]?off|demerger|in[- ]specie dividend)\b`)
	dateline        = regexp.MustCompile(`(?i)(?:^|^.{0,75},\s*|[—–-]\s+)(` + dateText + `)\s+[—–-]{1,2}`)
	today           = regexp.MustCompile(`(?i)\btoday\b`)
	announcedChange = regexp.MustCompile(`(?i)\b(?:has been|have been|had been|was|were|is|are)\s+(?:hereby\s+)?` +
		`(cancelled|canceled|called off|postponed|rescheduled|moved)\b`)
	changedDate       = regexp.MustCompile(`(?i)^.{0,75}\b(?:to|until|for)\s+(` + dateText + `)\b`)
	meetingOccurrence = regexp.MustCompile(`(?i)\b(?:was held|were held|held (?:its|the)|took place)\b`)
	meetingDate       = regexp.MustCompile(`(?i)` + meetingLabel + `.{0,170}?\b(?:will be held|to be held|is to be held|is scheduled|was held|` +
		`held|takes? place|took place)\b[^;]{0,165}?\b(?:on|for)\s+(?:\w+day,?\s+)?(` + dateText + `)\b|` +
		`\bon\s+(` + dateText + `)\b.{0,120}?(?:` + meetingLabel + `\s+(?:was held|took place)|held its\s+` + meetingLabel + `)\b|` +
		`\bheld (?:its|the)\s+` + meetingLabel + `\s+on\s+(?:\w+day,?\s+)?(` + dateText + `)\b|` +
		meetingLabel + `\s*(?:[,:—–-]\s*|(?:time and date|date|will be|is)\s+)(?:\w+day,?\s+)?(` + dateText + `)\b`)
	annualMeeting    = regexp.MustCompile(`(?i)\bannual (?:general )?meeting\b`)
	releaseBanner    = regexp.MustCompile(`(?i)^for release (?:at|on)\b`)
	earningsHeadline = regexp.MustCompile(`(?i)` + releaseContext)
	releaseDateLine  = regexp.MustCompile(`(?i)^` + dateText + `$`)
	upcomingRelease  = regexp.MustCompile(`(?i)\b(?:will|expects? to|plans? to|intends? to|is scheduled to)\s+(?:announce|publish|release|report)\b`)
	clockAfterDate   = regexp.MustCompile(`(?i)^[ ,]*(?:(?:at|as of)\s+)?\d{1,2}(?::\d{2})?\s*[ap]\.?m\b`)
	clockToDate      = regexp.MustCompile(`(?i)^[., ]*(?:on|as of)\s+(?:\w+day,?\s+)?$`)
	paidOn           = regexp.MustCompile(`(?i)^(?:was paid|paid on)\b`)
	futurePayment    = regexp.MustCompile(`(?i)\b(?:will be|to be|is to be|scheduled to be|expected to be)\s*(?:paid\b)?\s*$`)
)

func newRules() []eventRule {
	return []eventRule{
		{EarningsRelease, currentReports, earningsHeadline, []milestoneRule{
			milestone("release", releaseLabel),
		}},
		{EarningsCall, currentReports, pattern(callLabel), []milestoneRule{
			milestone("call", callLabel),
		}},
		{ShareholderMeeting, currentReports + "|DEF 14A", pattern(meetingLabel), []milestoneRule{
			milestone("meeting", meetingLabel),
			milestone("record", `\b(?:voting record date|record date (?:for|of) (?:the )?meeting|record date)\b`),
		}},
		{CashDividend, companyReports, pattern(`\b(?:cash dividend|dividend of \$|dividend of [\d.]+ (?:cents|pence))\b`), []milestoneRule{
			milestone("declaration", `\b(?:declared|declaration date|date of declaration)\b`),
			milestone("ex_dividend", `\bex[- ]dividend(?: date)?\b`),
			milestone("record", `\b(?:record date|(?:shareholders|stockholders|holders) of record)\b`),
			milestone("payment", `\b(?:payment date|payable|will be paid|was paid|paid on)\b`),
		}},
		{IPO, currentReports + "|S-1|F-1|424B4", pattern(`\binitial public offering\b`), []milestoneRule{
			milestone("announcement", `\b(?:announc\w+.{0,75}initial public offering|initial public offering announcement)\b`),
			milestone("pricing", `\b(?:pricing date|pricing (?:of|for) (?:its|the) initial public offering|priced on)\b`),
			milestone("first_trading", `\b(?:begin trading|commence trading|started trading|first day of trading|first trading date)\b`),
		}},
		{Spinoff, companyReports + "|10-12B|20FR12B", pattern(`\b(?:spin[- ]?off|demerger|in[- ]specie dividend|` +
			`initial admission to the official list)\b`), []milestoneRule{
			milestone("announcement", `\b(?:announc\w+.{0,60}(?:spin[- ]?off|demerger)|(?:spin[- ]?off|demerger) announcement)\b`),
			milestone("record", `\b(?:(?:demerger |distribution )?record (?:time|date)|holders of record)\b`),
			milestone("distribution", `\b(?:distribution date|shares (?:were|will be) distributed|distributed to .{0,65}shareholders)\b`),
			milestone("effective", `\b(?:demerger effective (?:time|date)|(?:spin[- ]?off|demerger) (?:was |will )?(?:completed?|effective|`+
				`took effect)|(?:completed|completion of) (?:the )?(?:spin[- ]?off|demerger))\b`),
			milestone("first_trading", `\b(?:(?:admission|admitted) to (?:listing and )?trading|commenc(?:e|ed|ement of) (?:dealings|`+
				`trading)|begin trading)\b`),
		}},
		{StockSplit, companyReports, pattern(`\b(?:stock split|share consolidation|split[- ]adjusted basis|reverse split)\b`), []milestoneRule{
			milestone("record", `\b(?:(?:stock split |share consolidation )?record (?:time|date)|(?:shareholders|stockholders) of record)\b`),
			milestone("effective", `\b(?:(?:stock split|share consolidation|reverse split) (?:becomes|became|will be|is|was) effective|`+
				`effective (?:date|time)|effective (?:on|as of|at))\b`),
			milestone("first_trading", `\b(?:begin trading|commence trading|trading commenced|split[- ]adjusted (?:basis|trading)|`+
				`(?:new .{1,30} shares) commence trading)\b`),
		}},
		{Merger, companyReports + "|S-4|F-4|DEFM14A", pattern(`\b(?:agreement and plan of merger|merger agreement|proposed merger|` +
			`completed the merger|business combination agreement)\b`), []milestoneRule{
			milestone("signing", `\b(?:entered into|signed|announced|agreement (?:dated|as of))\b`),
			milestone("approval", `\b(?:shareholders?|stockholders?) (?:approved|will vote)|\b(?:shareholder|stockholder) approval\b`),
			milestone("closing", `\b(?:closing date|closed the merger|merger closed|completion date|completed (?:the )?(?:merger|`+
				`acquisition)|consummat\w+ (?:the )?(?:merger|business combination))\b`),
			milestone("effective", `\b(?:effective (?:date|time)|merger (?:became|will become) effective)\b`),
		}},
	}
}

func eligible(rule eventRule, form string, text string) bool {
	if !slices.Contains(strings.Split(rule.forms, "|"), form) || !rule.cue.MatchString(text) {
		return false
	}

	if rule.kind == IPO && resale.MatchString(firstText(text, 3200)) {
		return false
	}

	return true
}

func (e Extractor) extractDocument(form string, doc parser.SubmissionDocument, blocks []string, filer Company, companies []Company) []Observation {
	text := strings.Join(blocks, " ")

	var result []Observation

	for _, rule := range e.rules {
		if !eligible(rule, form, text) {
			continue
		}

		subject, participants := eventParticipants(rule.kind, form, text, filer, companies)

		observations := datedObservations(rule, blocks, text, doc, subject, participants)
		if len(observations) == 0 && reviewable(form, rule.kind) {
			evidence := firstMatchingBlock(blocks, rule.cue)
			if evidence != "" {
				observations = append(observations, Observation{
					Kind: rule.kind, Milestone: "disclosure", Status: "review",
					DocumentSequence: doc.Sequence, Document: doc.Filename, Evidence: evidence,
					Subject: subject, Participants: participants, Terms: extractTerms(rule.kind, text),
				})
			}
		}

		needsSeparation := rule.kind == Spinoff && !separation.MatchString(text)

		anchor := eventAnchor(rule.kind, form, text, observations, subject, participants)
		if needsSeparation {
			anchor = "separation"
		}

		for i := range observations {
			observations[i].Anchor = anchor
			observations[i].RequiresContext = needsSeparation
		}

		result = append(result, observations...)
	}

	return result
}

func reviewable(form, kind string) bool {
	switch form {
	case "S-1", "F-1", "424B4":
		return kind == IPO
	case "10-12B", "20FR12B":
		return kind == Spinoff
	case "S-4", "F-4", "DEFM14A":
		return kind == Merger
	case "DEF 14A":
		return kind == ShareholderMeeting
	default:
		return strings.Contains(currentReports, form)
	}
}

func datedObservations(rule eventRule, blocks []string, text string, doc parser.SubmissionDocument,
	subject Company, participants []Participant,
) []Observation {
	terms := extractTerms(rule.kind, text)
	publication := documentDateline(blocks)

	var result []Observation

	for i, block := range blocks {
		if otherAction(rule.kind, block) || !inEventContext(rule, blocks, i) {
			continue
		}

		dates := datePattern.FindAllStringIndex(block, -1)
		for _, stage := range rule.milestones {
			if rule.kind == StockSplit && stage.name == "first_trading" && !rule.cue.MatchString(block) &&
				!strings.HasPrefix(strings.ToLower(block), "new "+companyStem(subject.Name)) {
				continue
			}

			pos := stage.label.FindStringIndex(block)
			if pos == nil {
				continue
			}

			date, evidence := milestoneDate(rule, stage, pos, dates, block, blocks, i)
			status, revision := observationStatus(evidence), revised.MatchString(evidence) || cancelled.MatchString(evidence)

			switch {
			case stage.name == "meeting" || stage.name == "call":
				date, status, revision = scheduledMilestone(stage.name, date, block)
			case rule.kind == CashDividend && stage.name == "payment":
				status, revision = dividendPaymentStatus(block, pos), false
			case rule.kind == CashDividend && stage.name == "record":
				status, revision = "scheduled", false
			case rule.kind == EarningsRelease:
				date, evidence, status = earningsReleaseDate(date, evidence, status, blocks, i)
			}

			if date == "" && publication != "" && !revision &&
				(rule.kind == EarningsCall || rule.kind == EarningsRelease && earningsHeadline.MatchString(block)) &&
				today.MatchString(block[max(0, pos[0]-20):min(len(block), pos[1]+115)]) {
				date, evidence = parseDate(publication), block+" · Dateline: "+publication
			}

			if date == "" && status != "cancelled" && status != "postponed" {
				continue
			}

			at, zone := callTime(evidence)
			if rule.kind == ShareholderMeeting || rule.kind == CashDividend {
				at, zone = timeForDate(date, evidence)
			}

			obs := Observation{
				Kind: rule.kind, Milestone: stage.name, Status: status,
				Date: date, Time: at, Zone: zone, Exchange: tradingExchange(stage.name, evidence),
				DocumentSequence: doc.Sequence, Document: doc.Filename, Evidence: firstText(evidence, 600),
				Terms: terms, Subject: subject, Participants: participants,
				Revision: revision,
			}
			result = append(result, obs)
		}
	}

	return result
}

func scheduledMilestone(stage, date, block string) (string, string, bool) {
	if change := announcedChange.FindStringSubmatchIndex(block); change != nil {
		switch strings.ToLower(block[change[2]:change[3]]) {
		case "cancelled", "canceled", "called off":
			return "", "cancelled", true
		default:
			if replacement := changedDate.FindStringSubmatch(block[change[1]:]); replacement != nil {
				return parseDate(replacement[1]), "scheduled", true
			}

			return "", "postponed", true
		}
	}

	if stage == "call" {
		if observationStatus(block) == "occurred" && !forward.MatchString(block) {
			return date, "occurred", false
		}

		return date, "scheduled", false
	}

	if match := meetingDate.FindStringSubmatch(block); match != nil {
		date = parseDate(strings.Join(match[1:], ""))
		if meetingOccurrence.MatchString(match[0]) {
			return date, "occurred", false
		}

		return date, "scheduled", false
	}

	return "", "scheduled", false
}

func earningsReleaseDate(date, evidence, status string, blocks []string, i int) (string, string, string) {
	block := blocks[i]
	if !earningsHeadline.MatchString(block) {
		return "", block, status
	}

	if upcomingRelease.MatchString(block) {
		if match := dateline.FindStringSubmatch(block); match != nil && date == parseDate(match[1]) {
			date = ""
		}

		return date, evidence, "scheduled"
	}

	if i > 0 && i < 8 {
		start := i - 1
		if start > 0 && releaseDateLine.MatchString(blocks[start]) {
			start--
		}

		if releaseBanner.MatchString(blocks[start]) {
			header := strings.Join(blocks[start:i], " ")
			if published := parseDate(datePattern.FindString(header)); published != "" {
				return published, header + " " + block, "occurred"
			}
		}
	}

	if match := dateline.FindStringSubmatch(block); match != nil {
		return parseDate(match[1]), block, "occurred"
	}

	return date, evidence, status
}

func dividendPaymentStatus(block string, pos []int) string {
	if paidOn.MatchString(block[pos[0]:]) && !futurePayment.MatchString(block[:pos[0]]) {
		return "occurred"
	}

	return "scheduled"
}

func timeForDate(date, evidence string) (string, string) {
	for _, pos := range datePattern.FindAllStringIndex(evidence, -1) {
		if parseDate(evidence[pos[0]:pos[1]]) != date {
			continue
		}

		if clockAfterDate.MatchString(evidence[pos[1]:]) {
			return callTime(evidence[pos[1]:])
		}

		clocks := clock.FindAllStringIndex(evidence[:pos[0]], -1)
		if len(clocks) > 0 {
			last := clocks[len(clocks)-1]
			if clockToDate.MatchString(evidence[last[1]:pos[0]]) {
				return callTime(evidence[last[0]:last[1]])
			}
		}
	}

	return "", ""
}

func documentDateline(blocks []string) string {
	for _, block := range blocks[:min(len(blocks), 12)] {
		if match := dateline.FindStringSubmatch(firstText(block, 180)); match != nil {
			return match[1]
		}
	}

	return ""
}

func otherAction(kind, block string) bool {
	lower := strings.ToLower(block)

	return (kind == Spinoff && strings.HasPrefix(lower, "share consolidation")) ||
		(kind == StockSplit && strings.HasPrefix(lower, "demerger "))
}

func inEventContext(rule eventRule, blocks []string, i int) bool {
	if rule.cue.MatchString(blocks[i]) {
		return true
	}
	// A table or press release can identify the subject in a neighboring row.
	// Restrict the window to avoid interpreting unrelated dates elsewhere.
	return rule.cue.MatchString(strings.Join(blocks[max(0, i-3):min(len(blocks), i+4)], " ")) ||
		(rule.kind == EarningsRelease && i < 5)
}

func milestoneDate(rule eventRule, stage milestoneRule, pos []int, dates [][]int, block string, blocks []string, i int) (string, string) {
	best, distance := "", 96

	for _, date := range dates {
		start, end, gap := pos[1], date[0], date[0]-pos[1]
		if date[1] <= pos[0] {
			start, end, gap = date[1], pos[0], pos[0]-date[1]+12
		}

		if start > end || gap >= distance || otherMilestone(rule, stage, block[start:end]) {
			continue
		}

		if rule.kind == EarningsRelease && earningsPeriod.MatchString(block[max(0, date[0]-32):date[1]]) {
			continue
		}

		best, distance = parseDate(block[date[0]:date[1]]), gap
	}

	if best != "" {
		return best, block
	}

	if len(dates) == 0 && i+1 < len(blocks) && len(block) < 90 {
		next := blocks[i+1]
		if date := datePattern.FindStringIndex(next); date != nil && date[0] < 18 {
			return parseDate(next[date[0]:date[1]]), block + " " + next
		}
	}

	return "", block
}

func otherMilestone(rule eventRule, stage milestoneRule, between string) bool {
	return slices.ContainsFunc(rule.milestones, func(other milestoneRule) bool {
		return other.name != stage.name && other.label.MatchString(between)
	})
}

func observationStatus(evidence string) string {
	switch {
	case cancelled.MatchString(evidence):
		return "cancelled"
	case forward.MatchString(evidence):
		return "scheduled"
	case completed.MatchString(evidence):
		return "occurred"
	default:
		return "scheduled"
	}
}

func tradingExchange(stage, text string) string {
	if stage != "first_trading" {
		return ""
	}

	text = strings.ToLower(text)

	var markets []string
	for _, market := range []struct{ cue, name string }{
		{"euronext amsterdam", "Euronext Amsterdam"},
		{"london stock exchange", "London Stock Exchange"},
		{"new york stock exchange", "NYSE"},
		{"nyse", "NYSE"},
		{"nasdaq", "Nasdaq"},
	} {
		if strings.Contains(text, market.cue) && !slices.Contains(markets, market.name) {
			markets = append(markets, market.name)
		}
	}

	if len(markets) == 1 {
		return markets[0]
	}

	return ""
}

func eventParticipants(kind, form, text string, filer Company, companies []Company) (Company, []Participant) {
	participants := []Participant{{Company: filer, Role: "issuer"}}

	subject := filer
	if kind != Spinoff && kind != Merger {
		return subject, participants
	}

	lower := strings.ToLower(text)
	for _, company := range companies {
		if company.CIK == filer.CIK || !mentionsCompany(lower, company.Name) {
			continue
		}

		role := "party"
		if kind == Spinoff {
			role = "related_issuer"
			if form != "10-12B" && form != "20FR12B" && isDemergerParent(lower, filer.Name) {
				subject, role = company, "distributed_issuer"
				participants[0].Role = "parent"
			}
		}

		participants = append(participants, Participant{Company: company, Role: role})
	}

	return subject, participants
}

var companySuffix = regexp.MustCompile(`(?i)(?:,?\s+(?:inc\.?|corp\.?|corporation|company|co\.?|plc|ltd\.?|n\.v\.|n\.v|limited))+$`)

func companyStem(name string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(companySuffix.ReplaceAllString(name, ""))), "the ")
}

func mentionsCompany(text, name string) bool {
	stem := companyStem(name)
	if len(stem) < 4 {
		return false
	}

	return strings.Contains(text, stem)
}

func isDemergerParent(text, name string) bool {
	stem := companyStem(name)

	return stem != "" && (strings.Contains(text, stem+"'s ") ||
		strings.Contains(text, stem+"’s ") || strings.Contains(text, "demerger of "+stem))
}

func eventAnchor(kind, form, text string, observations []Observation, subject Company, participants []Participant) string {
	switch kind {
	case EarningsRelease, EarningsCall:
		if period := earningsPeriod.FindStringSubmatch(text); period != nil {
			return parseDate(period[1])
		}
	case IPO:
		return "initial-public-offering"
	case Spinoff:
		if form == "10-12B" || form == "20FR12B" || len(participants) > 1 {
			return "separation"
		}
	case Merger:
		if len(participants) == 2 {
			keys := []string{subject.CIK, participants[1].CIK}
			slices.Sort(keys)

			return strings.Join(keys, ":")
		}
	}

	for _, name := range []string{
		"declaration", "signing", "record", "effective", "release", "call", "meeting", "distribution", "closing", "payment", "first_trading",
	} {
		for _, obs := range observations {
			if obs.Milestone == name && obs.Date != "" {
				if kind == ShareholderMeeting && annualMeeting.MatchString(text) {
					return "annual:" + obs.Date[:4]
				}

				return obs.Date
			}
		}
	}

	return ""
}

func extractTerms(kind, text string) map[string]string {
	terms := make(map[string]string)

	switch kind {
	case CashDividend:
		if amount := dividendAmount.FindStringSubmatch(text); amount != nil {
			terms["amount_per_share"] = amount[2]
			switch strings.ToUpper(amount[1]) {
			case "US$", "USD":
				terms["currency"] = "USD"
			case "C$", "CAD":
				terms["currency"] = "CAD"
			case "€", "EUR":
				terms["currency"] = "EUR"
			case "£", "GBP":
				terms["currency"] = "GBP"
			default:
				terms["currency_symbol"] = amount[1]
			}
		}
	case Spinoff, StockSplit:
		match := ratio.FindStringSubmatch(text)
		if kind == Spinoff {
			match = distributionRatio.FindStringSubmatch(text)
		}

		if match != nil {
			terms["ratio"] = match[1] + " for " + match[2]
		}
	case EarningsRelease, EarningsCall:
		if period := earningsPeriod.FindStringSubmatch(text); period != nil {
			terms["period_end"] = parseDate(period[1])
		}
	}

	return terms
}

func firstMatchingBlock(blocks []string, cue *regexp.Regexp) string {
	for _, block := range blocks {
		if cue.MatchString(block) {
			return firstText(block, 600)
		}
	}

	return ""
}

func firstText(text string, limit int) string {
	runes := []rune(text)

	return string(runes[:min(len(runes), limit)])
}
