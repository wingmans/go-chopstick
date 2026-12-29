# First acquisition checks for Q2 and Q3 2026

1. Record the window and coverage using the [read-only checks][scope].
2. Confirm all eight [acceptance filings][fixtures] have a
   cached submission and a processed outcome. Check the filing links in
   the investor reports. For Q2 and Q3 2026, verify the following under
   `/ownership/investors/{cik}`.
   - Pershing (`2026053`) has 16 September positions. Check the June
     amendment and confirm the notice (`1336528`) leads to the same
     positions. Hertz appears separately as no longer reported.
   - Berkshire (`1067983`) has 30 September positions. Apple appears once
     with 227,917,808 shares and unchanged quantity.
   - Duquesne (`1536411`) has 65 September positions. Both quarters warn
     about value discrepancies. Share changes remain visible, with USD
     values and weights withheld.
3. Check the report periods and any newer amendments before comparing
   results. The pages show the latest quarter. For the fixed reference
   periods, run the offline tests below. Record raw bytes and SQLite size
   after processing settles. Check that another pass over unchanged
   inputs leaves accession counts and reports stable.

```sh
go test -mod=readonly -count=1 ./internal/web/site \
  -run '^Test(Pershing|Berkshire|Duquesne)InvestorReport$'
```

[fixtures]: ownership-plan.md#step-13a--investor-reports-2026-12-27

[scope]: ../../../docs/ownership-scope.md#first-acquisition-checks
