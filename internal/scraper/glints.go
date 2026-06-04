package scraper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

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

func (g *GlintsScraper) Search(keyword string, page int) (*models.SearchResult, error) {
	vars := map[string]any{
		"CountryCode":         g.cfg.CountryCode,
		"LocationIds":         g.cfg.LocationIDs,
		"pageSize":            30,
		"page":                page,
		"includeExternalJobs": false,
	}

	if keyword != "" {
		vars["keyword"] = keyword
	}

	body, _ := json.Marshal(map[string]any{
		"query":     glintsSearchQuery,
		"variables": vars,
	})

	req, err := http.NewRequest("POST", "https://glints.com/api/v2-alc/graphql?op=searchJobsV3", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/135.0.0.0 Safari/537.36")
	req.Header.Set("x-glints-country-code", g.cfg.CountryCode)

	cookie := g.cfg.SessionCookie
	if g.cfg.DeviceID != "" {
		cookie += "; device_id=" + g.cfg.DeviceID
	}
	if g.cfg.TrackingID != "" {
		cookie += "; glints_tracking_id=" + g.cfg.TrackingID
	}
	req.Header.Set("Cookie", cookie)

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
	City                *string         `json:"city"`
	CitySubDivision     *string         `json:"citySubDivision"`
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
	MustHave bool       `json:"mustHave"`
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

	if w.City != nil {
		j.City = *w.City
	}
	if w.CitySubDivision != nil {
		if j.City == "" {
			j.City = *w.CitySubDivision
		}
	}

	return j
}
