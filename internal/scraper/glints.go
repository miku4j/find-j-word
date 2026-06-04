package scraper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/PuerkitoBio/goquery"
	"github.com/miku4j/find-j-word/config"
	"github.com/miku4j/find-j-word/pkg/models"
)

type GlintsScraper struct {
	client *http.Client
	cfg    *config.Config
}

func NewGlints(cfg *config.Config) *GlintsScraper {
	return &GlintsScraper{
		client: &http.Client{},
		cfg:    cfg,
	}
}

func (g *GlintsScraper) Name() string { return "glints" }

func (g *GlintsScraper) newRequest(method, url string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/149.0.0.0 Safari/537.36")
	req.Header.Set("x-glints-country-code", g.cfg.CountryCode)
	req.Header.Set("Accept-Language", "id")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	cookie := "session=" + g.cfg.SessionCookie
	if g.cfg.DeviceID != "" {
		cookie += "; device_id=" + g.cfg.DeviceID
	}
	if g.cfg.TrackingID != "" {
		cookie += "; glints_tracking_id=" + g.cfg.TrackingID
	}
	req.Header.Set("Cookie", cookie)
	return req, nil
}

func (g *GlintsScraper) Search(keyword string, page int) (*models.SearchResult, error) {
	type input struct {
		SearchTerm          string   `json:"SearchTerm,omitempty"`
		SortBy              string   `json:"sortBy,omitempty"`
		CountryCode         string   `json:"CountryCode"`
		LocationIds         []string `json:"LocationIds"`
		PageSize            int      `json:"pageSize"`
		Page                int      `json:"page"`
		IncludeExternalJobs bool     `json:"includeExternalJobs"`
	}

	payload := map[string]any{
		"operationName": "searchJobsV3",
		"variables": map[string]any{
			"data": input{
				SearchTerm:          keyword,
				SortBy:              "LATEST",
				CountryCode:         g.cfg.CountryCode,
				LocationIds:         g.cfg.LocationIDs,
				PageSize:            30,
				Page:                page,
				IncludeExternalJobs: true,
			},
		},
		"query": glintsSearchQuery,
	}

	body, _ := json.Marshal(payload)

	req, err := g.newRequest("POST", "https://glints.com/api/v2-alc/graphql?op=searchJobsV3", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Origin", "https://glints.com")
	ref := "https://glints.com/id/opportunities/jobs/explore?country=ID&locationId=dadb256b-8716-4fae-b7bf-f85d922d0df3&locationName=DI+Yogyakarta&lowestLocationLevel=2&sortBy=LATEST"
	if keyword != "" {
		ref += "&keyword=" + keyword
	}
	req.Header.Set("Referer", ref)
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(raw))
	}

	var gqlResp struct {
		Data struct {
			SearchJobsV3 struct {
				HasMore  bool            `json:"hasMore"`
				JobsIn   []gqlJobWrapper `json:"jobsInPage"`
			} `json:"searchJobsV3"`
		} `json:"data"`
	}

	if err := json.Unmarshal(raw, &gqlResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	result := &models.SearchResult{
		HasMore: gqlResp.Data.SearchJobsV3.HasMore,
	}

	for _, jw := range gqlResp.Data.SearchJobsV3.JobsIn {
		result.Jobs = append(result.Jobs, jw.toModel())
	}

	return result, nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	var out strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func (g *GlintsScraper) FetchJobDetail(job *models.Job) error {
	slug := slugify(job.Title)
	pageURL := fmt.Sprintf("https://glints.com/id/opportunities/jobs/%s/%s", url.PathEscape(slug), job.ID)

	req, err := g.newRequest("GET", pageURL, nil)
	if err != nil {
		return fmt.Errorf("create detail request: %w", err)
	}
	req.Header.Set("Referer", "https://glints.com/id/opportunities/explore")

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch detail page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("detail page returned %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return fmt.Errorf("parse detail HTML: %w", err)
	}

	descSel := doc.Find(`div[aria-label="Job Description"]`)
	if descSel.Length() == 0 {
		return fmt.Errorf("job description element not found")
	}

	descHTML, err := descSel.Html()
	if err != nil {
		return fmt.Errorf("get description HTML: %w", err)
	}

	markdown, err := htmltomarkdown.ConvertString(descHTML)
	if err != nil {
		return fmt.Errorf("convert HTML to markdown: %w", err)
	}

	job.DescriptionMarkdown = strings.TrimSpace(markdown)
	return nil
}

type gqlJobWrapper struct {
	ID                  string          `json:"id"`
	Title               string          `json:"title"`
	Company             gqlCompany      `json:"company"`
	Location            gqlLocation     `json:"location"`
	Salaries            []gqlSalary     `json:"salaries"`
	Skills              []gqlSkill      `json:"skills"`
	Type                string          `json:"type"`
	WorkArrangement     string          `json:"workArrangementOption"`
	MinYearsExperience  int             `json:"minYearsOfExperience"`
	MaxYearsExperience  int             `json:"maxYearsOfExperience"`
	EducationLevel      string          `json:"educationLevel"`
	CreatedAt           string          `json:"createdAt"`
	UpdatedAt           string          `json:"updatedAt"`
	Status              string          `json:"status"`
	IsApplied           bool            `json:"isApplied"`
	IsHot               bool            `json:"isHot"`
	ShouldShowSalary    bool            `json:"shouldShowSalary"`
	JobSource           string          `json:"jobSource"`
	Source              string          `json:"source"`
	City                *gqlCity        `json:"city"`
	CitySubDivision     *gqlCitySub     `json:"citySubDivision"`
}

type gqlCity struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type gqlCitySub struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type gqlCompany struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Logo             string              `json:"logo"`
	Status           string              `json:"status"`
	IsVIP            bool                `json:"isVIP"`
	VerificationTier *gqlVerificationTier `json:"verificationTier"`
}

type gqlVerificationTier struct {
	Type string `json:"type"`
}

type gqlLocation struct {
	FormattedName string      `json:"formattedName"`
	Name          string      `json:"name"`
	Parents       []gqlParent `json:"parents"`
}

type gqlParent struct {
	Level int    `json:"level"`
	Name  string `json:"name"`
}

type gqlSalary struct {
	CurrencyCode string  `json:"CurrencyCode"`
	MinAmount    float64 `json:"minAmount"`
	MaxAmount    float64 `json:"maxAmount"`
	SalaryMode   string  `json:"salaryMode"`
}

type gqlSkill struct {
	MustHave bool           `json:"mustHave"`
	Skill    gqlSkillDetail `json:"skill"`
}

type gqlSkillDetail struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (w *gqlJobWrapper) toModel() *models.Job {
	j := &models.Job{
		ID:              w.ID,
		Title:           w.Title,
		CompanyName:     w.Company.Name,
		CompanyLogo:     w.Company.Logo,
		CompanyVerified: w.Company.Status == "VERIFIED",
		Type:            w.Type,
		WorkArrangement: w.WorkArrangement,
		ExperienceMin:   w.MinYearsExperience,
		ExperienceMax:   w.MaxYearsExperience,
		EducationLevel:  w.EducationLevel,
		CreatedAt:       w.CreatedAt,
		UpdatedAt:       w.UpdatedAt,
		IsHot:           w.IsHot,
		IsApplied:       w.IsApplied,
		Source:          "glints",
		URL:             fmt.Sprintf("https://glints.com/id/opportunities/jobs/details/%s", w.ID),
	}

	if len(w.Salaries) > 0 {
		j.SalaryMin = w.Salaries[0].MinAmount
		j.SalaryMax = w.Salaries[0].MaxAmount
		j.SalaryCurrency = w.Salaries[0].CurrencyCode
		j.SalaryMode = w.Salaries[0].SalaryMode
	}

	for _, s := range w.Skills {
		j.Skills = append(j.Skills, s.Skill.Name)
	}

	j.LocationName = w.Location.FormattedName
	for _, p := range w.Location.Parents {
		if p.Level == 2 {
			j.City = p.Name
		}
	}

	if w.City != nil && w.City.Name != "" {
		j.City = w.City.Name
	}
	if w.CitySubDivision != nil && w.CitySubDivision.Name != "" && j.City == "" {
		j.City = w.CitySubDivision.Name
	}

	return j
}
