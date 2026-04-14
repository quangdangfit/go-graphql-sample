package graph

import (
	"time"

	"github.com/graphql-go/graphql"
	"github.com/quangdangfit/go-graphql-sample/database"
	"github.com/quangdangfit/go-graphql-sample/models"
)

func NewSchema(store *database.Store) (graphql.Schema, error) {
	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Query",
		Fields: graphql.Fields{
			// Get a single job by ID
			"job": &graphql.Field{
				Type:        jobType,
				Description: "Get a job posting by ID",
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return store.GetJob(p.Args["id"].(string))
				},
			},

			// List all jobs (no filter)
			"jobs": &graphql.Field{
				Type:        graphql.NewList(jobType),
				Description: "List all job postings",
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					return store.SearchJobs(models.JobFilter{}), nil
				},
			},

			// Search jobs with filters
			"searchJobs": &graphql.Field{
				Type:        graphql.NewList(jobType),
				Description: "Search job postings with filters",
				Args: graphql.FieldConfigArgument{
					"keyword":         &graphql.ArgumentConfig{Type: graphql.String, Description: "Search in title, description, and company name"},
					"location":        &graphql.ArgumentConfig{Type: graphql.String},
					"jobType":         &graphql.ArgumentConfig{Type: jobTypeEnum},
					"experienceLevel": &graphql.ArgumentConfig{Type: experienceLevelEnum},
					"skills":          &graphql.ArgumentConfig{Type: graphql.NewList(graphql.String), Description: "Match jobs having any of these skills"},
					"postedAfter":     &graphql.ArgumentConfig{Type: graphql.DateTime, Description: "Only jobs posted after this date"},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					filter := models.JobFilter{}

					if v, ok := p.Args["keyword"].(string); ok {
						filter.Keyword = &v
					}
					if v, ok := p.Args["location"].(string); ok {
						filter.Location = &v
					}
					if v, ok := p.Args["jobType"].(models.JobType); ok {
						filter.JobType = &v
					}
					if v, ok := p.Args["experienceLevel"].(models.ExperienceLevel); ok {
						filter.ExperienceLevel = &v
					}
					if v, ok := p.Args["skills"]; ok && v != nil {
						raw := v.([]interface{})
						skills := make([]string, len(raw))
						for i, s := range raw {
							skills[i] = s.(string)
						}
						filter.Skills = skills
					}
					if v, ok := p.Args["postedAfter"].(time.Time); ok {
						filter.PostedAfter = &v
					}

					return store.SearchJobs(filter), nil
				},
			},
		},
	})

	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Mutation",
		Fields: graphql.Fields{
			// Create a new job
			"createJob": &graphql.Field{
				Type:        jobType,
				Description: "Post a new job listing",
				Args: graphql.FieldConfigArgument{
					"title":           &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"company":         &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"description":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"location":        &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
					"jobType":         &graphql.ArgumentConfig{Type: graphql.NewNonNull(jobTypeEnum)},
					"experienceLevel": &graphql.ArgumentConfig{Type: graphql.NewNonNull(experienceLevelEnum)},
					"skills":          &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(graphql.String)))},
					"salaryMin":       &graphql.ArgumentConfig{Type: graphql.Float},
					"salaryMax":       &graphql.ArgumentConfig{Type: graphql.Float},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					skills := make([]string, 0)
					if raw, ok := p.Args["skills"].([]interface{}); ok {
						for _, s := range raw {
							skills = append(skills, s.(string))
						}
					}

					input := models.CreateJobInput{
						Title:           p.Args["title"].(string),
						Company:         p.Args["company"].(string),
						Description:     p.Args["description"].(string),
						Location:        p.Args["location"].(string),
						JobType:         p.Args["jobType"].(models.JobType),
						ExperienceLevel: p.Args["experienceLevel"].(models.ExperienceLevel),
						Skills:          skills,
					}

					if v, ok := p.Args["salaryMin"].(float64); ok {
						input.SalaryMin = &v
					}
					if v, ok := p.Args["salaryMax"].(float64); ok {
						input.SalaryMax = &v
					}

					return store.CreateJob(input), nil
				},
			},

			// Update an existing job
			"updateJob": &graphql.Field{
				Type:        jobType,
				Description: "Update an existing job listing",
				Args: graphql.FieldConfigArgument{
					"id":              &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
					"title":           &graphql.ArgumentConfig{Type: graphql.String},
					"company":         &graphql.ArgumentConfig{Type: graphql.String},
					"description":     &graphql.ArgumentConfig{Type: graphql.String},
					"location":        &graphql.ArgumentConfig{Type: graphql.String},
					"jobType":         &graphql.ArgumentConfig{Type: jobTypeEnum},
					"experienceLevel": &graphql.ArgumentConfig{Type: experienceLevelEnum},
					"skills":          &graphql.ArgumentConfig{Type: graphql.NewList(graphql.NewNonNull(graphql.String))},
					"salaryMin":       &graphql.ArgumentConfig{Type: graphql.Float},
					"salaryMax":       &graphql.ArgumentConfig{Type: graphql.Float},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					id := p.Args["id"].(string)
					input := models.UpdateJobInput{}

					if v, ok := p.Args["title"].(string); ok {
						input.Title = &v
					}
					if v, ok := p.Args["company"].(string); ok {
						input.Company = &v
					}
					if v, ok := p.Args["description"].(string); ok {
						input.Description = &v
					}
					if v, ok := p.Args["location"].(string); ok {
						input.Location = &v
					}
					if v, ok := p.Args["jobType"].(models.JobType); ok {
						input.JobType = &v
					}
					if v, ok := p.Args["experienceLevel"].(models.ExperienceLevel); ok {
						input.ExperienceLevel = &v
					}
					if raw, ok := p.Args["skills"].([]interface{}); ok {
						skills := make([]string, len(raw))
						for i, s := range raw {
							skills[i] = s.(string)
						}
						input.Skills = skills
					}
					if v, ok := p.Args["salaryMin"].(float64); ok {
						input.SalaryMin = &v
					}
					if v, ok := p.Args["salaryMax"].(float64); ok {
						input.SalaryMax = &v
					}

					return store.UpdateJob(id, input)
				},
			},

			// Delete a job
			"deleteJob": &graphql.Field{
				Type:        graphql.Boolean,
				Description: "Delete a job posting by ID",
				Args: graphql.FieldConfigArgument{
					"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.ID)},
				},
				Resolve: func(p graphql.ResolveParams) (interface{}, error) {
					err := store.DeleteJob(p.Args["id"].(string))
					return err == nil, err
				},
			},
		},
	})

	return graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
}
