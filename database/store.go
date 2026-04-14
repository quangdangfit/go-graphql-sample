package database

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/quangdangfit/go-graphql-sample/models"
)

// Store is an in-memory job store. Replace with a real database for production.
type Store struct {
	mu   sync.RWMutex
	jobs map[string]*models.Job
}

func NewStore() *Store {
	return &Store{jobs: make(map[string]*models.Job)}
}

func (s *Store) CreateJob(input models.CreateJobInput) *models.Job {
	s.mu.Lock()
	defer s.mu.Unlock()

	job := &models.Job{
		ID:              uuid.New().String(),
		Title:           input.Title,
		Company:         input.Company,
		Description:     input.Description,
		Location:        input.Location,
		JobType:         input.JobType,
		ExperienceLevel: input.ExperienceLevel,
		Skills:          input.Skills,
		SalaryMin:       input.SalaryMin,
		SalaryMax:       input.SalaryMax,
		PostedAt:        time.Now(),
	}
	s.jobs[job.ID] = job
	return job
}

func (s *Store) GetJob(id string) (*models.Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[id]
	if !ok {
		return nil, fmt.Errorf("job not found: %s", id)
	}
	return job, nil
}

func (s *Store) UpdateJob(id string, input models.UpdateJobInput) (*models.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, ok := s.jobs[id]
	if !ok {
		return nil, fmt.Errorf("job not found: %s", id)
	}

	if input.Title != nil {
		job.Title = *input.Title
	}
	if input.Company != nil {
		job.Company = *input.Company
	}
	if input.Description != nil {
		job.Description = *input.Description
	}
	if input.Location != nil {
		job.Location = *input.Location
	}
	if input.JobType != nil {
		job.JobType = *input.JobType
	}
	if input.ExperienceLevel != nil {
		job.ExperienceLevel = *input.ExperienceLevel
	}
	if input.Skills != nil {
		job.Skills = input.Skills
	}
	if input.SalaryMin != nil {
		job.SalaryMin = input.SalaryMin
	}
	if input.SalaryMax != nil {
		job.SalaryMax = input.SalaryMax
	}

	return job, nil
}

func (s *Store) DeleteJob(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.jobs[id]; !ok {
		return fmt.Errorf("job not found: %s", id)
	}
	delete(s.jobs, id)
	return nil
}

func (s *Store) SearchJobs(filter models.JobFilter) []*models.Job {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*models.Job
	for _, job := range s.jobs {
		if matchesFilter(job, filter) {
			results = append(results, job)
		}
	}
	return results
}

func matchesFilter(job *models.Job, f models.JobFilter) bool {
	if f.Location != nil && !strings.EqualFold(job.Location, *f.Location) {
		return false
	}
	if f.JobType != nil && job.JobType != *f.JobType {
		return false
	}
	if f.ExperienceLevel != nil && job.ExperienceLevel != *f.ExperienceLevel {
		return false
	}
	if f.PostedAfter != nil && job.PostedAt.Before(*f.PostedAfter) {
		return false
	}
	if len(f.Skills) > 0 && !hasAnySkill(job.Skills, f.Skills) {
		return false
	}
	if f.Keyword != nil {
		kw := strings.ToLower(*f.Keyword)
		if !strings.Contains(strings.ToLower(job.Title), kw) &&
			!strings.Contains(strings.ToLower(job.Description), kw) &&
			!strings.Contains(strings.ToLower(job.Company), kw) {
			return false
		}
	}
	return true
}

func hasAnySkill(jobSkills, filterSkills []string) bool {
	set := make(map[string]struct{}, len(jobSkills))
	for _, s := range jobSkills {
		set[strings.ToLower(s)] = struct{}{}
	}
	for _, s := range filterSkills {
		if _, ok := set[strings.ToLower(s)]; ok {
			return true
		}
	}
	return false
}

// Seed populates the store with sample data for demo purposes.
func (s *Store) Seed() {
	salary := func(min, max float64) (*float64, *float64) { return &min, &max }

	samples := []models.CreateJobInput{
		{
			Title:           "Senior Backend Engineer",
			Company:         "TechCorp",
			Description:     "Build scalable microservices in Go. Work on distributed systems and high-throughput APIs.",
			Location:        "San Francisco",
			JobType:         models.JobTypeFullTime,
			ExperienceLevel: models.ExperienceLevelSenior,
			Skills:          []string{"Go", "Kubernetes", "PostgreSQL", "gRPC"},
		},
		{
			Title:           "Frontend Developer",
			Company:         "WebStudio",
			Description:     "Create beautiful, responsive web applications using React and TypeScript.",
			Location:        "New York",
			JobType:         models.JobTypeHybrid,
			ExperienceLevel: models.ExperienceLevelMid,
			Skills:          []string{"React", "TypeScript", "CSS", "GraphQL"},
		},
		{
			Title:           "DevOps Engineer",
			Company:         "CloudNine",
			Description:     "Manage CI/CD pipelines, infrastructure as code, and cloud deployments on AWS.",
			Location:        "Remote",
			JobType:         models.JobTypeRemote,
			ExperienceLevel: models.ExperienceLevelSenior,
			Skills:          []string{"AWS", "Terraform", "Docker", "Kubernetes", "Linux"},
		},
		{
			Title:           "Junior Data Analyst",
			Company:         "DataDriven",
			Description:     "Analyze business data, build dashboards, and provide actionable insights.",
			Location:        "Chicago",
			JobType:         models.JobTypeFullTime,
			ExperienceLevel: models.ExperienceLevelJunior,
			Skills:          []string{"SQL", "Python", "Tableau"},
		},
		{
			Title:           "Mobile Developer (Contract)",
			Company:         "AppWorks",
			Description:     "Develop cross-platform mobile apps using Flutter for a 6-month engagement.",
			Location:        "Austin",
			JobType:         models.JobTypeContractor,
			ExperienceLevel: models.ExperienceLevelMid,
			Skills:          []string{"Flutter", "Dart", "Firebase", "REST APIs"},
		},
		{
			Title:           "Part-Time QA Tester",
			Company:         "QualitySoft",
			Description:     "Write and execute test plans, report bugs, and ensure product quality.",
			Location:        "London",
			JobType:         models.JobTypePartTime,
			ExperienceLevel: models.ExperienceLevelJunior,
			Skills:          []string{"Selenium", "JIRA", "Manual Testing"},
		},
		{
			Title:           "Engineering Manager",
			Company:         "ScaleUp Inc",
			Description:     "Lead a team of 8 engineers building the core payments platform.",
			Location:        "San Francisco",
			JobType:         models.JobTypeFullTime,
			ExperienceLevel: models.ExperienceLevelManager,
			Skills:          []string{"Go", "Java", "Leadership", "System Design"},
		},
		{
			Title:           "ML Engineer Intern",
			Company:         "AI Labs",
			Description:     "Work on NLP models and experiment with large language models under mentorship.",
			Location:        "Remote",
			JobType:         models.JobTypeRemote,
			ExperienceLevel: models.ExperienceLevelIntern,
			Skills:          []string{"Python", "PyTorch", "NLP"},
		},
	}

	for i := range samples {
		min, max := salary(float64(80000+i*20000), float64(120000+i*25000))
		samples[i].SalaryMin = min
		samples[i].SalaryMax = max
		s.CreateJob(samples[i])
	}
}
