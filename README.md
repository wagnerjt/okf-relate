# OKF Relate Go Example

Repository: https://github.com/wagnerjt/okf-relate

This example creates and exports a small graph using the Relate Go SDK.

It creates a `Person` and a `Project` node and links them.

**1. Setup:**
Clone the repository and download the Go dependency:

```bash
git clone https://github.com/wagnerjt/okf-relate.git
cd okf-relate
go mod download
```

The module is declared in [`go.mod`](./go.mod) as:

```go
module github.com/wagnerjt/okf-relate
```

The Relate SDK dependency is separate from this repository's module path:

```go
require github.com/relatedb/relate/clients/go v1.5.0
```

**2. Code (`main.go`):**
Use the following code to create and save the graph:

```go
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	relate "github.com/relatedb/relate/clients/go"
)

func main() {
	// 1. Define the file path for the persistent store
	storePath := "./graph/my_graph.rl"

	// 2. Create the graph directory if needed.
	if err := os.MkdirAll(filepath.Dir(storePath), 0o755); err != nil {
		log.Fatalf("Error creating store directory: %v", err)
	}

	// 3. Open the store, pointing to the file path.
	db, err := relate.Open(storePath)
	if err != nil {
		log.Fatalf("Error opening store at %s: %v", storePath, err)
	}
	defer db.Close()

	// 4. Connect to the store
	conn, err := db.Connect()
	if err != nil {
		log.Fatalf("Error connecting to store: %v", err)
	}
	defer conn.Close()

	// 5. Run Cypher statements to create the graph
	createQuery := `
	CREATE (p:Person {name: 'Alice', age: 30})
	CREATE (j:Project {name: 'Quantum Leap'})
	CREATE (p)-[:WORKS_ON]->(j)
	RETURN p, j
	`

	fmt.Println("Executing Cypher query to create graph...")
	result, err := conn.Query(createQuery)
	if err != nil {
		log.Fatalf("Error executing query: %v", err)
	}

	if len(result.Rows) > 0 {
		fmt.Println("Graph created successfully.")
	} else {
		fmt.Println("Query executed, but no rows returned.")
	}

	// 6. Optional: Run a query to verify the data was saved
	verifyQuery := `
	MATCH (p:Person)-[:WORKS_ON]->(j:Project)
	RETURN p.name, j.name
	`
	fmt.Println("\nVerifying data in the store...")
	verifyResult, err := conn.Query(verifyQuery)
	if err != nil {
		log.Fatalf("Error verifying data: %v", err)
	}

	if len(verifyResult.Rows) > 0 {
		fmt.Println("Verification successful. Data found:")
		for i, row := range verifyResult.Rows {
			fmt.Printf("  Row %d: Person=%s, Project=%s\n", i+1, row[0], row[1])
		}
	} else {
		fmt.Println("Verification failed. No data found.")
	}

	fmt.Printf("\nGraph successfully saved to %s. The file is now durable.\n", storePath)
}
```

**3. Run:**

```bash
go run main.go
```

This will create `graph/my_graph.rl`, a durable, single-file store containing your graph data.

## Development environment

Open this repository folder in VS Code, then choose **Dev Containers: Reopen in
Container**. The repository is bind-mounted into `/workspaces/<folder-name>`, so
edits in VS Code update the local checkout and remain available after the container
is rebuilt. Once attached, open a terminal in VS Code to run Make targets. The
container includes Go 1.27, CGO build tools, Make, Git, and the Relate FFI library.
Using this Linux environment is recommended because the Go SDK uses CGO.

The repository exposes standard Make targets:

```bash
make setup       # download the native Relate FFI library
make deps        # download Go dependencies
make fmt         # format Go source
make fmt-check   # verify Go source formatting
make vet         # run go vet ./...
make test        # run go test -count=1 ./...
make build       # build bin/okf-relate
make run         # run the application
make start       # start alias for make run
make check       # fmt-check, vet, and test
make docker-build
make docker-run
```

Alternatively, start the containerized application with Docker Compose:

```bash
docker compose up --build
```
