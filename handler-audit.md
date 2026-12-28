# HTTP handler audit

**Status:** Awaiting approval. After approval, run a read-only review and write the findings to `handler-audit-results.md` in the repository root. Leave implementation for a separate decision.

**Objective:** Find decisions in HTTP handlers that alter calculation inputs, mutate persisted state, gate workflows/permissions, or suppress/rewrite errors differently than if the same request came through another interface (CLI, batch/processing jobs, or store). Use ownership review item 5 as the starting example, and track known items 4 and 5 separately from new findings.

## Review steps

| Step | Action | Evidence to record |
| :--- | :--- | :--- |
| **0** | Build a baseline inventory of every registered route/method, middleware chain, and handler entrypoint (including any CLI, worker, or batch equivalents). | Complete route-to-handler map from the actual router so `Unreviewed / deferred paths` is a verified diff, not an estimate. |
| **1** | Trace each route from site registration to handlers and their helpers, including handlers outside the usual directories. | Routes, middleware, and files reviewed per feature. |
| **2** | Check `charts`, `filings`, `news`, `ownership`, `register`, and `status`. | Exact lines where code selects/normalizes data, calculates values, resolves conflicts, mutates state, gates actions, or alters errors. |
| **3** | Compare each flagged decision against existing report, processing, store, and CLI code. | The rule, its user-facing effect, the exact parity status (`identical`, `divergent`, `missing-in-other-interface`, or `http-only`), any duplicate implementation, and the package/function that should own it. |
| **4** | Check existing tests, rank findings, and define the minimal fix boundary. | Smallest corrective action (no opportunistic refactors) and a concrete regression test seam (`pure function` or `httptest` case) that demonstrates the intended behavior. |

## Decision rule

**Keep in handlers:**
* Request parsing and HTTP-layer input validation
* Read-only lookups and delegation to domain/store/report packages
* Response formatting, HTTP status mapping, and warning display
* Benign HTTP convenience work (pagination caps, default sort/view parameters)

**Flag for review:**
* Rules that alter calculation inputs or conflict resolution
* Direct or partial mutations to persisted state
* Workflow, action-gating, or authorization decisions
* Error suppression or rewriting that hides failures compared to CLI, batch, or store paths

*Example:* Displaying a split warning belongs in the web layer. Deciding whether a split blocks a comparison belongs with the report rules.

**Scope boundaries:**
* Follow the existing architecture. Prefer an existing function or package; propose a new abstraction only if the evidence warrants it.
* Do not propose opportunistic refactors (e.g., rewriting SQL queries, changing wire schemas, or creating a shared `domain` package just to host one rule).
* Exclude generated code and unrelated presentation changes.

## Results format (`handler-audit-results.md`)

Start the file with a short metadata block: commit SHA, date, router/entrypoint source, exclusions (generated files, templates), and confirmation that no source files were modified.

### Findings table
List one action per distinct rule, highest priority first. Link to the exact file and function. Mark known ownership items 4 and 5 separately from new findings.

| Priority | Type | Route and function | Blast radius / parity | Decision and impact | Target owner & seam | Verification |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Medium** | `Inferred risk` · Known item 5 | Ownership · `addEvent` | Shared rule · `divergent` / `http-only` | Split matching in handler affects comparison results. | Move event interpretation into an existing report function; leave a thin adapter in the handler. | Unit test: apply a matched split once and withhold changes for conflicting ratios. |
| **TBD** | Known item 4 | *(Populate during audit)* | *(Populate during audit)* | Track separately from new findings. | *(Populate during audit)* | *(Populate during audit)* |

* **Type tags:** `Observed defect` vs. `Inferred risk`, plus `Known item 4`, `Known item 5`, or `Stop / Escalate` (use for authz gaps, missing tenant/org scoping, idempotency issues, or silent partial writes on error paths).
* **Priority definitions:**
  * **High:** Wrong outputs, corrupted/partial state, or broken auth/safety invariants.
  * **Medium:** Divergent/duplicated rules or latent cross-interface drift.
  * **Low:** Dead code, naming, or isolated local cleanup.

### Coverage table
Include all features, even those with no findings:

| Feature | Routes traced | Handler files | Findings count | Unreviewed / deferred paths |
| :--- | :--- | :--- | :--- | :--- |
| `charts` | | | | |
| `filings` | | | | |
| `news` | | | | |
| `ownership` | | | | |
| `register` | | | | |
| `status` | | | | |

### Open questions & assumptions
Document anything that could not be proven statically (e.g., middleware ordering, runtime config flags, external feed quirks).