package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/quangdangfit/go-graphql-sample/database"
	"github.com/quangdangfit/go-graphql-sample/graph"
)

func main() {
	store := database.NewStore()
	store.Seed() // load sample jobs

	schema, err := graph.NewSchema(store)
	if err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	http.HandleFunc("/graphql", corsMiddleware(graphqlHandler(schema)))

	fmt.Println("=== Go GraphQL Job Board ===")
	fmt.Println("GraphQL endpoint : http://localhost:8080/graphql")
	fmt.Println("GraphiQL UI      : open the URL above in a browser or use curl")
	fmt.Println()
	fmt.Println("Example queries:")
	fmt.Println(`  curl -s localhost:8080/graphql -H "Content-Type: application/json" -d '{"query":"{ jobs { id title company location jobType experienceLevel skills salaryMin salaryMax } }"}'`)
	fmt.Println(`  curl -s localhost:8080/graphql -H "Content-Type: application/json" -d '{"query":"{ searchJobs(location: \"Remote\", skills: [\"Python\"]) { title company skills } }"}'`)
	fmt.Println()

	log.Fatal(http.ListenAndServe(":8080", nil))
}

type graphqlRequest struct {
	Query         string                 `json:"query"`
	OperationName string                 `json:"operationName"`
	Variables     map[string]interface{} `json:"variables"`
}

func graphqlHandler(schema graphql.Schema) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Serve a minimal GraphiQL HTML page
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(graphiqlHTML))
			return
		}

		var req graphqlRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"errors":[{"message":"invalid JSON body"}]}`, http.StatusBadRequest)
			return
		}

		result := graphql.Do(graphql.Params{
			Schema:         schema,
			RequestString:  req.Query,
			VariableValues: req.Variables,
			OperationName:  req.OperationName,
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

const graphiqlHTML = `<!DOCTYPE html>
<html>
<head>
  <title>Job Board - GraphiQL</title>
  <style>body{height:100vh;margin:0;overflow:hidden}</style>
  <link rel="stylesheet" href="https://unpkg.com/graphiql@3.0.9/graphiql.min.css" />
</head>
<body>
  <div id="graphiql" style="height:100vh"></div>
  <script crossorigin src="https://unpkg.com/react@18/umd/react.production.min.js"></script>
  <script crossorigin src="https://unpkg.com/react-dom@18/umd/react-dom.production.min.js"></script>
  <script crossorigin src="https://unpkg.com/graphiql@3.0.9/graphiql.min.js"></script>
  <script>
    const fetcher = GraphiQL.createFetcher({ url: '/graphql' });
    const defaultQuery = ` + "`" + `# Welcome to the Job Board GraphQL API!
# Try these queries:

# List all jobs
{
  jobs {
    id
    title
    company
    location
    jobType
    experienceLevel
    skills
    salaryMin
    salaryMax
    postedAt
  }
}

# Search for remote jobs requiring Python
# {
#   searchJobs(location: "Remote", skills: ["Python"]) {
#     title
#     company
#     skills
#     salaryMin
#     salaryMax
#   }
# }

# Search senior-level jobs
# {
#   searchJobs(experienceLevel: SENIOR) {
#     title
#     company
#     location
#     jobType
#   }
# }
` + "`" + `;
    ReactDOM.createRoot(document.getElementById('graphiql')).render(
      React.createElement(GraphiQL, { fetcher, defaultQuery })
    );
  </script>
</body>
</html>`
