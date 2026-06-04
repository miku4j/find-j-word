# find-j-word: Job Scraper TUI

## Project Goal
Create a fast, keyboard-driven Terminal User Interface (TUI) to aggregate job listings from Glints and Jobstreet using account cookies to bypass anti-bot measures and access personalized results.

## Agent Instructions
- **Update this file:** Every time progress is made or the plan changes, update the relevant sections (Roadmap, Notes, etc.) in this file.
- **Maintain State:** Use this file as the source of truth for current project status and technical decisions.

## Tech Stack
- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Scraping:** `net/http` for API calls (no HTML parsing).
- **Database:** SQLite (CGO-free via `modernc.org/sqlite`) for tracking seen/applied jobs.

## Roadmap
1. [x] **Research Phase:**
    - Identify internal JSON/GraphQL endpoints for Glints and Jobstreet.
    - Test cookie injection via `curl` or simple Go script.
2. [~] **Scraper Engine:**
    - [x] Define `Scraper` interface.
    - [x] Implement `GlintsScraper` (GraphQL POST to Glints API).
    - [ ] Implement `JobstreetScraper`.
    - [x] CLI `search` command with `-k`, `-p`, `-o`, `-s` flags.
    - [x] Cookie auth via config file.
3. [~] **TUI Implementation:**
    - [x] Basic list view of jobs (split panel).
    - [x] Search input model (overlay).
    - [x] Job detail view (full screen, scrollable).
    - [x] Navigation (Vim-like keys: j/k/n/p/s/o/esc/q).
    - [ ] Help overlay (? key).
    - [ ] Markdown rendering via glamour.
4. [ ] **Persistence:**
    - SQLite schema for jobs.
    - "Mark as read/seen" functionality.
5. [ ] **Polish:**
    - Multi-select for mass-opening links.
    - Configuration file for cookies and filters.

## Notes
- Use cookies to mimic authenticated browser sessions.
- Prioritize API/JSON endpoints over HTML parsing for stability.
- Jobstreet/SEEK uses a robust GraphQL API.
- Glints uses a mix of HTML and `/api/graphql`.
- Go project scaffolded at `github.com/miku4j/find-j-word`.
- Glints scraper uses direct GraphQL POST to `https://glints.com/api/v2-alc/graphql?op=searchJobsV3`.
- GraphQL takes single `data: JobSearchConditionInput!` argument; keyword search via `SearchTerm` field inside input.
- Query uses GraphQL fragments for company, salary, location, city, country fields.
- CLI `search` command supports `-k` (keyword), `-p` (page), `-o` (output: table/json), `-s` (source: glints/all).
- Config loaded from `~/.config/find-j-word/config.json` (session_cookie, device_id, glints_tracking_id, country_code, location_ids).
- Cookie authentication confirmed working (`isAuthenticated: true` in response).
- Job model fields mapped from nested GraphQL response.
- Bubble Tea v2 TUI implemented (no subcommand = TUI mode, `search` subcommand = CLI).
- TUI features: loading spinner, split-pane browse, search overlay, full-screen detail, page navigation, xdg-open integration.
- SQLite not yet added.

### Architectural Decisions
- **Scraper Interface**: `Search(keyword string, page int) ([]Job, error)` — filters (location, country) handled via Config struct.
- **Job Model**: Includes `ID`, `Source`, `Title`, `Company`, `Location`, `Salary`, `URL`, `Description`, `Status` (new/seen/applied/ignored).
- **Storage**: SQLite for persistence. Unique key: `Source + ExternalID/URL`.
- **TUI**: Split view (List on left/top, Details on right/bottom). Vim-like keys (`j/k` nav, `s` search, `o` open, `a` mark applied).

