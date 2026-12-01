# Discovery prototype

Run `go test ./...` then `go run ./cmd/openatlas -pages 10 -data data` with GITHUB_TOKEN set locally if available. Never commit tokens. Run only one writer per data directory. Each page is atomically renamed and its final ID is the resume cursor. HTTP errors stop the process; respect Retry-After and rate reset before restarting. No license verification or enrichment yet. JSON pages are a prototype, not the final 400M storage format. Directory fsync and multi-writer coordination remain future work.
