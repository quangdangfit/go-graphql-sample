package models

import "time"

type JobType string

const (
	JobTypeFullTime   JobType = "FULL_TIME"
	JobTypePartTime   JobType = "PART_TIME"
	JobTypeRemote     JobType = "REMOTE"
	JobTypeContractor JobType = "CONTRACTOR"
	JobTypeHybrid     JobType = "HYBRID"
)

type ExperienceLevel string

const (
	ExperienceLevelIntern  ExperienceLevel = "INTERN"
	ExperienceLevelJunior  ExperienceLevel = "JUNIOR"
	ExperienceLevelMid     ExperienceLevel = "MID"
	ExperienceLevelSenior  ExperienceLevel = "SENIOR"
	ExperienceLevelLead    ExperienceLevel = "LEAD"
	ExperienceLevelManager ExperienceLevel = "MANAGER"
)

type Job struct {
	ID              string          `json:"id"`
	Title           string          `json:"title"`
	Company         string          `json:"company"`
	Description     string          `json:"description"`
	Location        string          `json:"location"`
	JobType         JobType         `json:"jobType"`
	ExperienceLevel ExperienceLevel `json:"experienceLevel"`
	Skills          []string        `json:"skills"`
	SalaryMin       *float64        `json:"salaryMin,omitempty"`
	SalaryMax       *float64        `json:"salaryMax,omitempty"`
	PostedAt        time.Time       `json:"postedAt"`
}

type JobFilter struct {
	Location        *string
	JobType         *JobType
	ExperienceLevel *ExperienceLevel
	Skills          []string
	Keyword         *string
	PostedAfter     *time.Time
}
