package models

type CreateJobInput struct {
	Title           string          `json:"title"`
	Company         string          `json:"company"`
	Description     string          `json:"description"`
	Location        string          `json:"location"`
	JobType         JobType         `json:"jobType"`
	ExperienceLevel ExperienceLevel `json:"experienceLevel"`
	Skills          []string        `json:"skills"`
	SalaryMin       *float64        `json:"salaryMin,omitempty"`
	SalaryMax       *float64        `json:"salaryMax,omitempty"`
}

type UpdateJobInput struct {
	Title           *string          `json:"title,omitempty"`
	Company         *string          `json:"company,omitempty"`
	Description     *string          `json:"description,omitempty"`
	Location        *string          `json:"location,omitempty"`
	JobType         *JobType         `json:"jobType,omitempty"`
	ExperienceLevel *ExperienceLevel `json:"experienceLevel,omitempty"`
	Skills          []string         `json:"skills,omitempty"`
	SalaryMin       *float64         `json:"salaryMin,omitempty"`
	SalaryMax       *float64         `json:"salaryMax,omitempty"`
}
