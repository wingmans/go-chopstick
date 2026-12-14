
this is what I intended: I would build a deterministic extraction engine with an LLM as a reasoning and exception-handling layer, rather than an LLM-powered scraper.


I am writing GO, I do not want to use python for scraping, there are sufficient alternatives. 


are you aware of any websites/github repos that scrape this corporate data? to get inspiration?

Yes. There are several open-source projects worth studying. However, I would distinguish between repositories that already extract corporate financial events and repositories that provide architectural inspiration for your deterministic extraction engine.

Since you are working in Go, I would concentrate on four areas:

Corporate calendars and earnings announcement scrapers.

EDGAR filing parsers and event extraction.

Declarative, configuration-driven web scraping.

LLM tool calling and browser inspection in Go.

The objective would be to borrow extraction strategies, source mappings, schemas and parsing rules rather than adopt another project's entire technology stack.

1. Corporate data extraction repositories
These are the most relevant financial-domain projects I found.

Repository

Language

What to study

EdgarTools

Python

SEC document parsing, typed filings, exhibits

Earnings Calendar

JavaScript

Multiple earnings data sources, estimated vs. confirmed dates

OhEarningsCal

Calendar application

Calendar generation, deduplication, index-based coverage

EdgarTools — particularly relevant for Phase 1
github.com/dgunning/edgartools

Even though it is written in Python, it is worth studying as a reference implementation rather than a dependency.

It handles structured 8-K items, earnings press releases, exhibits, filing sections, full-text search and typed financial data objects. It also provides an MCP server. 

clean API, well-typed, MIT-licensed. · GitHub
+1

I would specifically examine its approach to:

Identifying relevant exhibits.

Separating document sections.

Mapping SEC form types to typed objects.

Normalizing inconsistent filing structures.

Exposing deterministic financial tools to LLMs.

Earnings Calendar
github.com/alexpkatz/earnings-calendar

This project aggregates earnings dates from Nasdaq and Zacks, with Yahoo Finance as a fallback. It distinguishes confirmed and estimated dates and projects future reporting periods. 

GitHub

Useful as inspiration for source reconciliation, although it is not a primary-source IR crawler.

OhEarningsCal
github.com/jason5ng32/OhEarningsCal

An open-source earnings calendar that generates subscribable .ics files for US stocks, including S&P 500 and Nasdaq-100 constituents. 

GitHub

Useful for the downstream distribution layer of your corporate calendar.

2. Ferret — potentially the closest match to your architecture
MontFerret/ferret · Go · Apache 2.0

Official documentation

This is probably the most interesting repository for your architectural approach.

Ferret implements a declarative data extraction language (FQL) with an embeddable Go runtime. It supports structured queries, browser automation, reusable compiled execution plans and host-defined functions. 

GitHub
+1

Instead of asking an LLM to write Go scrapers, you could ask it to generate FQL queries, validate them, and store them for subsequent deterministic execution.

LLM

Inspects unfamiliar IR website
FQL extraction query

Generated once · Version controlled · Tested
Ferret Go runtime

Repeated deterministic execution
Structured corporate events

There is also Ferret Server, which explores script persistence, execution scheduling, webhooks and scraped-data persistence.

One caveat: Ferret v2 is currently described as alpha, and Ferret Server is described as work in progress. I would evaluate the stable v1 implementation before adopting either in production.

Even if you decide not to use Ferret, its design is worth studying before implementing your own extraction DSL.

3. Go scraping infrastructure
You probably know some of these already, but together they provide almost everything required for the deterministic execution layer.

Repository

Responsibility

gocolly/colly

Crawling, concurrency, rate limiting

PuerkitoBio/goquery

CSS selectors and HTML extraction

chromedp/chromedp

Browser automation and network inspection

go-rod/rod

Alternative browser automation

tidwall/gjson

Declarative JSON extraction

antchfx/htmlquery

XPath extraction

araddon/dateparse

Date parsing

google/cel-go

Embedded expression and validation language

expr-lang/expr

Compilable business rules

modelcontextprotocol/go-sdk

Exposing your tools to LLMs through MCP

I would particularly investigate CEL or Expr for configurable validation rules, rather than implementing a complete expression language yourself.

4. Websites already doing what you intend
EarningsTracker — very close to your business logic
earningstracker.com

Their crawler documentation is particularly interesting.

They explicitly describe an architecture combining:

SEC EDGAR, LSE RNS and ASX regulatory filings.

Corporate investor relations websites.

Targeted extraction of earnings dates, call times and dividends.

Per-host rate limiting.

Narrow crawling of event pages and press releases.

They also explain that they monitor IR websites because earnings dates are often announced there before appearing in regulatory filings. 

Crawler Information

This is essentially the ingestion strategy we have been discussing. I did not find a public repository for their crawler.

Q4 — directly access the IR infrastructure
This may be the most useful discovery for Phase 2.

Q4 publishes documentation for its investor relations data infrastructure.

Q4 API documentation

It documents several structured endpoints:

Endpoint

Purpose

GetEventList

Retrieve corporate events

GetEventItem

Retrieve individual event details

GetEventYearList

Discover available historical years

GetEventListCount

Count available events

GetEventListLatest

Retrieve latest events

The documented event service follows this pattern:

https://{company-ir-domain}/Feed/Event.svc
The API supports date filters, pagination, event types and related press releases, presentations and financial reports. 

API Documentation Help Center
+1

GetEventList documentation and response schema

The documented API requires an authorized application key. Nevertheless, its documentation is extremely valuable for understanding the platform's data model and designing an adapter for authorized endpoints or publicly accessible website feeds.

RSSHub — inspiration for maintaining thousands of adapters
github.com/DIYgod/RSSHub

RSSHub maintains a large collection of website-specific extraction routes that transform heterogeneous websites into standardized RSS feeds.

It is written in TypeScript, but its architecture is worth examining for adapter registration, reusable extraction functions, caching and source-specific configurations.

Conceptually, you could build a financial equivalent:

RSSHub: Website → Standardized RSS
Your system: IR website → Standardized corporate events
Other financial calendar sources
These are useful as external benchmarks for measuring your extraction coverage.

Website

Data

Nasdaq Earnings Calendar

Earnings dates

Earnings Whispers

Earnings announcements

Stock Analysis

Earnings calendar

Quartr

Investor events, calls and presentations

Business Wire

Corporate press releases

GlobeNewswire

Corporate announcements

PR Newswire

Corporate press releases

5. How I would structure your Go repository
Taking inspiration from these projects, I would organize the implementation approximately as follows:

corporate-intelligence/
├── cmd/
│   ├── crawler/
│   ├── extractor/
│   ├── agent/
│   └── api/
├── internal/
│   ├── edgar/
│   ├── discovery/
│   ├── crawler/
│   ├── fingerprint/
│   ├── adapters/
│   │   ├── q4/
│   │   ├── notified/
│   │   ├── generic/
│   │   └── rss/
│   ├── extraction/
│   ├── rules/
│   ├── validation/
│   ├── reconciliation/
│   ├── llm/
│   ├── mcp/
│   └── storage/
├── configs/
│   ├── platforms/
│   ├── companies/
│   └── event_types/
├── testdata/
│   ├── edgar/
│   ├── html/
│   ├── json/
│   └── expected/
└── migrations/
The fundamental interface could be relatively simple:

type Adapter interface {
    Name() string

    Detect(
        ctx context.Context,
        doc Document,
    ) (Match, error)

    Discover(
        ctx context.Context,
        source Source,
    ) ([]Endpoint, error)

    Extract(
        ctx context.Context,
        doc Document,
    ) ([]EventCandidate, error)
}

The LLM would operate outside this interface, proposing configurations or diagnosing failures rather than participating in routine execution.

6. Another approach: build a financial website fingerprint database
Take inspiration from Wappalyzer, a technology detection project.

Instead of identifying WordPress, Shopify or React, your fingerprint engine would identify financial disclosure infrastructure.

For example, a proposed configuration might look like:

platform: q4

fingerprints:
  - type: script_url
    contains: q4cdn.com

  - type: html
    contains: q4inc

  - type: endpoint
    path: /Feed/Event.svc

capabilities:
  - events
  - press_releases
  - presentations
  - financial_reports

adapter: q4

These fingerprints are illustrative candidates and would need testing against actual websites.

The result would be a registry of reusable platform knowledge.

Company

IR platform

Adapter

Extraction method

Company A

Q4

q4

JSON

Company B

Q4

q4

JSON

Company C

Notified

notified

HTML

Company D

Custom

generic

CSS

Company E

Unknown

Pending

LLM discovery

When onboarding a new company, your system first identifies the platform. Only if no known platform matches does it invoke the LLM.

This could substantially reduce the cost of onboarding new companies.

7. Expose your Go tools through MCP
This is how I would integrate ChatGPT, Claude or another LLM with your infrastructure.

Your Go MCP server could expose tools such as:

Tool

Access

inspect_website

Read-only

discover_ir_pages

Read-only

inspect_dom

Read-only

inspect_network

Read-only

identify_platform

Read-only

list_extraction_rules

Read-only

test_extraction_rule

Sandbox

compare_extraction_results

Read-only

propose_extraction_rule

Staging

promote_extraction_rule

Approval required

The LLM becomes interchangeable. Your Go application owns the state, execution, validation and persistence.

You could use an interactive LLM session for developing new adapters and a programmatic LLM API for handling production exceptions.

8. My prioritized reading list
01
Declarative extraction runtime in Go
02
Actual corporate event infrastructure
03
Financial document parsing and MCP
04
Domain-specific crawling strategy
05
Large-scale adapter architecture
06
Deterministic business rules
07
LLM and internal tool integration
I have not found a mature open-source, end-to-end investor relations crawler in Go that covers the entire US equity universe. Nor have I executed or benchmarked these repositories.

However, Ferret + platform-specific adapters + CEL + Go MCP is a particularly interesting combination for your intended architecture.

Before building your own extraction language, I would spend some time investigating Ferret. Before building thousands of company-specific scrapers, I would investigate Q4 and other shared investor relations platforms. Those two decisions could eliminate a substantial amount of development work.

is this info: "It is a reusable financial document intelligence engine. The same infrastructure could subsequently extract management guidance, debt maturities, capital expenditure commitments, share repurchase authorizations, executive compensation and other corporate disclosures."


not part of edgar filings?

Yes. Almost all of this information is already available in EDGAR filings. The challenge is not acquiring the information but converting it into standardized, queryable data.

Investor relations website extraction is primarily valuable for timeliness, upcoming events and supplementary materials.

1. Financial information already available in EDGAR
Information

Primary filing

Data structure

Revenue, earnings, cash flow

10-K, 10-Q

XBRL

Debt outstanding

10-K, 10-Q

XBRL

Debt maturity schedules

10-K, 10-Q

XBRL / footnote tables

Interest rates and debt covenants

10-K, 10-Q, 8-K

Tables / text

Management guidance

8-K, Exhibit 99.1

Text / tables

Capital expenditure commitments

10-K, 10-Q

XBRL / text

Share repurchase authorizations

8-K, 10-K, 10-Q

Text

Actual share repurchases

10-K, 10-Q

XBRL / tables

Executive compensation

DEF 14A

Tables / text

Executive employment agreements

8-K, Exhibit 10

Text

Insider transactions

Forms 3, 4, 5

Structured XML

Institutional holdings

13F

Structured XML

Beneficial ownership

13D, 13G

Structured data / text

Dividend declarations

8-K, 10-K, 10-Q

Text / XBRL

Material contracts

8-K, Exhibit 10

Text

Acquisitions and divestitures

8-K, 10-K, 10-Q

Text / XBRL

Litigation and contingencies

10-K, 10-Q

Text / XBRL

Segment performance

10-K, 10-Q

XBRL

Restructuring programs

8-K, 10-K, 10-Q

Text / XBRL

Risk factors

10-K, 10-Q

Text

Auditor changes

8-K, Item 4.01

Text

Management changes

8-K, Item 5.02

Text

Shareholder voting results

8-K, Item 5.07

Tables

Not every company discloses every category, and management guidance in particular is generally voluntary.

2. Three layers of EDGAR data
I would distinguish between three levels of extraction complexity.

Layer 1 — Structured data

Predominantly deterministic extraction
XBRL financial statements, insider transactions, institutional holdings, filing metadata.

Layer 2 — Semi-structured data

Deterministic rules with exception handling
Debt maturity tables, executive compensation, segment disclosures, shareholder meetings, voting results.

Layer 3 — Unstructured intelligence

LLM interpretation with deterministic validation
Management guidance, contractual commitments, capital allocation policies, litigation, strategic changes and risk factors.

Layer 3 is where your proposed hybrid Go/LLM architecture becomes particularly valuable.

3. Example: management guidance
A company might disclose the following in an earnings release attached to an 8-K:

For fiscal 2027, the company expects revenue between $12.5 billion and $13 billion, adjusted EPS of $4.20 to $4.40, and capital expenditures of approximately $800 million.

Your extraction engine could transform this into:

{
  "fiscal_year": 2027,
  "guidance": [
    {
      "metric": "revenue",
      "low": 12500000000,
      "high": 13000000000,
      "currency": "USD"
    },
    {
      "metric": "adjusted_eps",
      "low": 4.20,
      "high": 4.40,
      "currency": "USD"
    },
    {
      "metric": "capital_expenditure",
      "estimate": 800000000,
      "currency": "USD"
    }
  ]
}

This is illustrative data, but the extraction pattern would allow you to build a historical management guidance database.

You could subsequently calculate guidance revisions, management forecasting accuracy, actual results versus guidance, and changes in expected capital expenditure.

4. Potential proprietary datasets from EDGAR alone
Dataset

Extraction complexity

Analytical value

Corporate events calendar

Medium

High

Historical management guidance

High

Very high

Debt maturity calendar

Medium

High

Share repurchase authorizations

Medium

High

Capital expenditure commitments

High

High

Executive compensation history

Medium

High

Executive appointment history

Low–medium

High

Debt covenant database

High

High

Material contract database

High

High

Risk factor change history

High

High

Accounting policy changes

High

High

Dividend history

Low–medium

High

Shareholder voting history

Low–medium

Medium

Acquisition history

Medium–high

High

Management outlook revisions

High

Very high

These complexity and value assessments are qualitative, not benchmarked.

5. Revised development roadmap
Given that you already have EDGAR data, I would prioritize extracting more value from that existing data before investing heavily in IR website crawling.

Phase

Development

1

Corporate events calendar

2

Management guidance and guidance revisions

3

Capital allocation and share repurchase authorizations

4

Debt maturities, interest rates and covenants

5

Executive compensation and governance

6

Material contracts and corporate commitments

7

Risk factor and disclosure change detection

8

IR website extraction to supplement EDGAR

All eight phases could share the same Go infrastructure: document parsing, extraction rule registry, LLM exception handling, evidence validation, entity resolution, versioning and point-in-time storage.

I would view EDGAR as your primary financial intelligence data lake, not simply a source of financial statements. There is considerable scope to build specialized financial datasets from the filings you already possess, without introducing the operational complexity of maintaining thousands of external website scrapers.
