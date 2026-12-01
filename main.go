package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/abcubed3/okf/pkg/parser"
	relate "github.com/relatedb/relate/clients/go"
)

func testGraphCreation() {
	// 1. Define the file path for the persistent store
	storePath := "./graph/my_graph.rl"

	if err := os.MkdirAll(filepath.Dir(storePath), 0o755); err != nil {
		log.Fatalf("Error creating store directory: %v", err)
	}

	// 2. Open the store, pointing to the file path.
	// If the file doesn't exist, relate.Open() will create it.
	db, err := relate.Open(storePath)
	if err != nil {
		log.Fatalf("Error opening store at %s: %v", storePath, err)
	}
	// 3. Defer closing the store to ensure data is flushed and the file is closed.
	defer db.Close()

	// 4. Connect to the store
	conn, err := db.Connect()
	if err != nil {
		log.Fatalf("Error connecting to store: %v", err)
	}
	defer conn.Close()

	// 5. Run Cypher statements to create the graph
	// Create or reuse two nodes and their relationship.
	createQuery := `
	MERGE (p:Person {name: 'Alice'})
	SET p.age = 30
	MERGE (j:Project {name: 'Quantum Leap'})
	MERGE (p)-[:WORKS_ON]->(j)
	RETURN p, j
	`

	fmt.Println("Executing Cypher query to create graph...")
	result, err := conn.Query(createQuery)
	if err != nil {
		log.Fatalf("Error executing query: %v", err)
	}

	// Check the result to confirm creation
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
			// Assuming the first row is p.name and the second is j.name
			fmt.Printf("  Row %d: Person=%s, Project=%s\n", i+1, row[0], row[1])
		}
	} else {
		fmt.Println("Verification failed. No data found.")
	}

	// When db.Close() is called via defer, the changes are written to graph/my_graph.rl.
	fmt.Printf("\nGraph successfully saved to %s. The file is now durable.\n", storePath)
}

func main() {
	ctx := context.Background()
	bundle, err := parser.ParseBundle(ctx, "testdata/bundles/v0_3-example")
	if err != nil {
		log.Fatalf("Error parsing bundle: %v", err)
	}
	fmt.Println("Number of concepts", len(bundle.Concepts))
}
