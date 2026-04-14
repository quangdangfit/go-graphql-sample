package graph

import (
	"github.com/graphql-go/graphql"
	"github.com/quangdangfit/go-graphql-sample/models"
)

// --- Enum types ---

var jobTypeEnum = graphql.NewEnum(graphql.EnumConfig{
	Name:        "JobType",
	Description: "The type of employment",
	Values: graphql.EnumValueConfigMap{
		"FULL_TIME":  &graphql.EnumValueConfig{Value: models.JobTypeFullTime},
		"PART_TIME":  &graphql.EnumValueConfig{Value: models.JobTypePartTime},
		"REMOTE":     &graphql.EnumValueConfig{Value: models.JobTypeRemote},
		"CONTRACTOR": &graphql.EnumValueConfig{Value: models.JobTypeContractor},
		"HYBRID":     &graphql.EnumValueConfig{Value: models.JobTypeHybrid},
	},
})

var experienceLevelEnum = graphql.NewEnum(graphql.EnumConfig{
	Name:        "ExperienceLevel",
	Description: "Required level of experience",
	Values: graphql.EnumValueConfigMap{
		"INTERN":  &graphql.EnumValueConfig{Value: models.ExperienceLevelIntern},
		"JUNIOR":  &graphql.EnumValueConfig{Value: models.ExperienceLevelJunior},
		"MID":     &graphql.EnumValueConfig{Value: models.ExperienceLevelMid},
		"SENIOR":  &graphql.EnumValueConfig{Value: models.ExperienceLevelSenior},
		"LEAD":    &graphql.EnumValueConfig{Value: models.ExperienceLevelLead},
		"MANAGER": &graphql.EnumValueConfig{Value: models.ExperienceLevelManager},
	},
})

// --- Object type ---

var jobType = graphql.NewObject(graphql.ObjectConfig{
	Name:        "Job",
	Description: "A job posting",
	Fields: graphql.Fields{
		"id":              &graphql.Field{Type: graphql.NewNonNull(graphql.ID)},
		"title":           &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"company":         &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"description":     &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"location":        &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
		"jobType":         &graphql.Field{Type: graphql.NewNonNull(jobTypeEnum)},
		"experienceLevel": &graphql.Field{Type: graphql.NewNonNull(experienceLevelEnum)},
		"skills":          &graphql.Field{Type: graphql.NewList(graphql.String)},
		"salaryMin":       &graphql.Field{Type: graphql.Float},
		"salaryMax":       &graphql.Field{Type: graphql.Float},
		"postedAt":        &graphql.Field{Type: graphql.NewNonNull(graphql.DateTime)},
	},
})
