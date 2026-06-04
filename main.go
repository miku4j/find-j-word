package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/miku4j/find-j-word/config"
	"github.com/miku4j/find-j-word/internal/scraper"
	"github.com/miku4j/find-j-word/internal/tui"
	"github.com/miku4j/find-j-word/pkg/models"
)

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `find-j-word - job search aggregator

Usage:
  find-j-word search [flags]

Flags:
`)
		flag.PrintDefaults()
	}

	searchCmd := flag.NewFlagSet("search", flag.ExitOnError)
	keyword := searchCmd.String("k", "", "keyword to search")
	page := searchCmd.Int("p", 1, "page number (default 1)")
	output := searchCmd.String("o", "table", "output format: table, json")
	source := searchCmd.String("s", "glints", "scraper source: glints, jobstreet, all")

	searchCmd.Bool("help", false, "show help")

	if len(os.Args) < 2 {
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := tui.Run(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if os.Args[1] == "--help" || os.Args[1] == "-h" {
		flag.Usage()
		return
	}

	switch os.Args[1] {
	case "search":
		searchCmd.Parse(os.Args[2:])
		if searchCmd.Lookup("help").Value.String() == "true" {
			searchCmd.Usage()
			return
		}
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if *keyword == "" {
			fmt.Fprintln(os.Stderr, "error: -k keyword is required")
			searchCmd.Usage()
			os.Exit(1)
		}
		if *output != "table" && *output != "json" {
			fmt.Fprintln(os.Stderr, "error: -o must be 'table' or 'json'")
			os.Exit(1)
		}
		scrapers := selectScrapers(*source, cfg)
		if len(scrapers) == 0 {
			fmt.Fprintf(os.Stderr, "error: unknown source %q\n", *source)
			os.Exit(1)
		}
		var allJobs []*models.Job
		var allHasMore bool
		for _, s := range scrapers {
			res, err := s.Search(*keyword, *page)
			if err != nil {
				fmt.Fprintf(os.Stderr, "%s error: %v\n", s.Name(), err)
				continue
			}
			allJobs = append(allJobs, res.Jobs...)
			if res.HasMore {
				allHasMore = true
			}
		}
		switch *output {
		case "json":
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			enc.Encode(map[string]any{
				"hasMore": allHasMore,
				"jobs":    allJobs,
			})
		default:
			printTable(allJobs)
		}
	default:
		flag.Usage()
		os.Exit(1)
	}
}

func selectScrapers(name string, cfg *config.Config) []scraper.Scraper {
	switch name {
	case "glints":
		return []scraper.Scraper{scraper.NewGlints(cfg)}
	case "all":
		return []scraper.Scraper{
			scraper.NewGlints(cfg),
		}
	default:
		return nil
	}
}

func printTable(jobs []*models.Job) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "#\tTITLE\tCOMPANY\tTYPE\tLOCATION\tSALARY")
	for i, j := range jobs {
		title := j.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}
		company := j.CompanyName
		if len(company) > 30 {
			company = company[:27] + "..."
		}
		location := j.LocationName
		if len(location) > 25 {
			location = location[:22] + "..."
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", i+1, title, company, j.Type, location, j.SalaryRange())
	}
	w.Flush()
}
