# find-j-word: Job Scraper TUI

## Project Goal
Create a fast, keyboard-driven Terminal User Interface (TUI) to aggregate job listings from Glints and Jobstreet using account cookies to bypass anti-bot measures and access personalized results.

## Tech Stack
- **Language:** Go
- **TUI Framework:** [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- **Scraping:** [Colly](https://github.com/gocolly/colly) (HTTP) or [Playwright-go](https://github.com/playwright-community/playwright-go) (Browser-based if needed)
- **Database:** SQLite (CGO-free via `modernc.org/sqlite`) for tracking seen/applied jobs.

## Roadmap
1. [ ] **Research Phase:**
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
