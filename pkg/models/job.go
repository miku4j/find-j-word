package models

import "fmt"

type Job struct {
	ID              string
	Title           string
	CompanyName     string
	CompanyLogo     string
	CompanyVerified bool
	City            string
	LocationName    string
	SalaryMin       float64
	SalaryMax       float64
	SalaryCurrency  string
	SalaryMode      string
	Skills          []string
	Type            string
	WorkArrangement string
	ExperienceMin   int
	ExperienceMax   int
	EducationLevel  string
	CreatedAt       string
	UpdatedAt       string
	IsHot           bool
	IsApplied       bool
	URL                 string
	Source              string
	DescriptionMarkdown string
}

type SearchResult struct {
	HasMore bool
	Jobs    []*Job
}

func (j *Job) SalaryRange() string {
	if j.SalaryMin == 0 && j.SalaryMax == 0 {
		return "-"
	}
	mode := ""
	switch j.SalaryMode {
	case "MONTH":
		mode = "/mo"
	case "YEAR":
		mode = "/yr"
	case "DAY":
		mode = "/day"
	case "HOUR":
		mode = "/hr"
	}
	if j.SalaryMin > 0 && j.SalaryMax > 0 && j.SalaryMin != j.SalaryMax {
		return fmt.Sprintf("%s %.0f - %.0f%s", j.SalaryCurrency, j.SalaryMin, j.SalaryMax, mode)
	}
	if j.SalaryMin > 0 {
		return fmt.Sprintf("%s %.0f%s", j.SalaryCurrency, j.SalaryMin, mode)
	}
	return fmt.Sprintf("%s %.0f%s", j.SalaryCurrency, j.SalaryMax, mode)
}
