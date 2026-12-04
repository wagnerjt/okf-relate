# Exported graphs from the bundle

Commands used for each:

## Sample OKF Bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle testdata/bundles/sample/ --bundle-id sample --output graph/sample-bundle.rl
# Loaded 5 concepts from /workspaces/relate/testdata/bundles/sample into /workspaces/relate/graph/sample-bundle.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/sample-bundle.rl! 🎉
```

## OKF-Relate Product Documentation bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle docs/ --bundle-id okf-relate --output graph/okf-relate-docs.rl
# Loaded 24 concepts from /workspaces/relate/docs into /workspaces/relate/graph/okf-relate-docs.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/okf-relate-docs.rl!
```

## RelateDB Software Factory bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle testdata/bundles/relatedb-okf-docs/ --bundle-id relatedb-software --output graph/relatedb-software.rl
# Loaded 868 concepts from /workspaces/relate/testdata/bundles/relatedb-okf-docs into /workspaces/relate/graph/relatedb-software.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/relatedb-software.rl! 
```