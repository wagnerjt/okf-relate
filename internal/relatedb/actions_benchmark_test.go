package relatedb

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/abcubed3/okf/pkg/parser"
	relate "github.com/relatedb/relate/clients/go"
)

func BenchmarkCreateBundleGraphSample(b *testing.B) {
	bundle, err := parser.ParseBundle(context.Background(), "../../testdata/bundles/sample")
	if err != nil {
		b.Fatal(err)
	}

	db, err := relate.Open(filepath.Join(b.TempDir(), "benchmark.rl"))
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()

	conn, err := db.Connect()
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()

	b.ReportAllocs()

	for b.Loop() {
		if err := createBundleGraph(conn, bundle, "sample"); err != nil {
			b.Fatal(err)
		}
	}
}
