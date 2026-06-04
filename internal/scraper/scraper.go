package scraper

import "github.com/miku4j/find-j-word/pkg/models"

type Scraper interface {
	Name() string
	Search(keyword string, page int) (*models.SearchResult, error)
	FetchJobDetail(job *models.Job) error
}
