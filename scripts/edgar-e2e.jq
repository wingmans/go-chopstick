if (.filings | length) == 0 then error("empty selection")
else
  [.filings[] | select(.status != "parsed") |
    "\(.accession) (\(.status))"] | unique |
  if length > 0 then error("missing selected filing views: " + join(", "))
  else true end
end
