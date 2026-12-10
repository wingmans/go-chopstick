const recentKey = "edgar.recent-filings.v1";
const searchTrailKey = "edgar.search-trail.v1";
const historyLimit = 8;

function searchTrailEntry(query, form, year) {
  query = String(query || "").trim();
  form = String(form || "").trim();
  year = String(year || "").trim();
  const parameters = new URLSearchParams();
  if (query) parameters.set("q", query);
  if (form) parameters.set("form_type", form);
  if (year) parameters.set("year", year);
  const suffix = parameters.toString();
  return {
    key: suffix,
    label: [query.toUpperCase(), form, year].filter(Boolean).join(" / ") ||
      "All filings",
    href: suffix ? "/filings?" + suffix : "/filings",
    query, form, year
  };
}

function read(key) {
  try {
    const entries = JSON.parse(localStorage.getItem(key) || "[]");
    return Array.isArray(entries) ? entries.filter(entry => entry && typeof entry === "object") : [];
  } catch (_) {
    return [];
  }
}

function write(key, entries) {
  try { localStorage.setItem(key, JSON.stringify(entries)); } catch (_) {}
}

function link(href, label) {
  const element = document.createElement("a");
  element.href = href;
  element.textContent = label;
  return element;
}

function searchTrail() {
  return read(searchTrailKey).map(entry => searchTrailEntry(entry.query, entry.form, entry.year));
}

function rememberSearch(query, form, year) {
  const next = searchTrailEntry(query, form, year);
  if (!next.key) return;
  const entries = searchTrail().filter(entry => entry.key !== next.key);
  write(searchTrailKey, [next, ...entries].slice(0, historyLimit));
}

function renderSearchBreadcrumb() {
  const container = document.getElementById("search-breadcrumb-items");
  const navigation = document.getElementById("search-breadcrumb");
  if (!container || !navigation) return;
  const entries = searchTrail();
  container.replaceChildren(...entries.map(entry => link(entry.href, entry.label)));
  navigation.hidden = entries.length === 0;
}

function renderRecent() {
  const container = document.getElementById("recent-links");
  const navigation = document.getElementById("recent-filings");
  if (!container || !navigation) return;
  const entries = read(recentKey).filter(entry => entry && entry.ticker &&
    typeof entry.href === "string" && entry.href.startsWith("/filings/"));
  container.replaceChildren(...entries.map(entry => link(entry.href, entry.ticker)));
  navigation.classList.toggle("visible", entries.length > 0);
}

function rememberFiling(ticker, href) {
  if (!ticker || !href) return;
  const entries = read(recentKey).filter(entry => entry.href !== href);
  entries.unshift({ ticker, href });
  write(recentKey, entries.slice(0, historyLimit));
  renderRecent();
}

if (document.querySelector(".filings-dashboard")) {
  document.addEventListener("submit", event => {
    if (event.target.id !== "search") return;
    const filters = new FormData(event.target);
    rememberSearch(filters.get("q"), filters.get("form_type"), filters.get("year"));
    renderSearchBreadcrumb();
  });
  document.addEventListener("click", event => {
    const link = event.target.closest("a[data-ticker]");
    if (link) rememberFiling(link.dataset.ticker, link.getAttribute("href"));
    if (event.target.id === "clear-search-history") {
      write(searchTrailKey, []);
      renderSearchBreadcrumb();
    }
    if (event.target.id === "clear-recent") {
      write(recentKey, []);
      renderRecent();
    }
  });
  document.addEventListener("htmx:after:swap", () => {
    renderSearchBreadcrumb();
    renderRecent();
  });
  renderSearchBreadcrumb();
  renderRecent();
}
