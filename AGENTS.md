# find-j-word: Job Scraper TUI

## Project Goal
Create a fast, keyboard-driven Terminal User Interface (TUI) to aggregate job listings from Glints and Jobstreet using account cookies to bypass anti-bot measures and access personalized results.

## Agent Instructions
- **Update this file:** Every time progress is made or the plan changes, update the relevant sections (Roadmap, Notes, etc.) in this file.
- **Maintain State:** Use this file as the source of truth for current project status and technical decisions.

## Tech Stack
- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Scraping:** [Colly](https://github.com/gocolly/colly) (HTTP) or standard `net/http` for API calls.
- **Database:** SQLite (CGO-free via `modernc.org/sqlite`) for tracking seen/applied jobs.

## Roadmap
1. [x] **Research Phase:**
    - Identify internal JSON/GraphQL endpoints for Glints and Jobstreet.
    - Test cookie injection via `curl` or simple Go script.
2. [ ] **Scraper Engine:**
    - Define `Scraper` interface.
    - Implement `GlintsScraper`.
    - Implement `JobstreetScraper`.
3. [ ] **TUI Implementation:**
    - Basic list view of jobs.
    - Search input model.
    - Job detail view (Markdown rendering).
    - Navigation (Vim-like keys).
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

### Architectural Decisions
- **Scraper Interface**: `Search(keyword string, filters map[string]string) ([]Job, error)`
- **Job Model**: Includes `ID`, `Source`, `Title`, `Company`, `Location`, `Salary`, `URL`, `Description`, `Status` (new/seen/applied/ignored).
- **Storage**: SQLite for persistence. Unique key: `Source + ExternalID/URL`.
- **TUI**: Split view (List on left/top, Details on right/bottom). Vim-like keys (`j/k` nav, `s` search, `o` open, `a` mark applied).

