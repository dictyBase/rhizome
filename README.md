# rhizome

rhizome is the shared HTTP API host for dictyBase and DCR projects. The first API is literature ingest for the researchlens frontend. The API accepts a DOI or a PMID. The API returns the title, the PMID, the DOI, and the PDF URL.

## Needs

rhizome needs Go 1.26. It needs network access to NCBI and Europe PMC. It needs an NCBI API key.

Set `NCBI_API_KEY` to the key. If you lack them, skip the tool and the email.

## Build

The Go module path still shows the old name `github.com/dictybase/lenscore`. The command source now lives in `cmd/rhizome`.

Build the binary with this command:

```sh
go build -o rhizome ./cmd/rhizome
```

## Run

The server listens on `0.0.0.0:8080` by default.

Start the server with this command:

```sh
./rhizome serve
```

Flags:

- `--address` (`-a`): listen address. Default is `0.0.0.0`.
- `--port` (`-p`): listen port. Default is `8080`.
- `--ncbi-api-key` (`NCBI_API_KEY`): NCBI API key.
- `--ncbi-tool` (`NCBI_TOOL`): tool name for NCBI.
- `--ncbi-email` (`NCBI_EMAIL`): contact email for NCBI.

## Example

Check health with this command:

```sh
curl http://localhost:8080/healthz
```

Ingest an article with this command:

```sh
curl -X POST http://localhost:8080/api/v1/ingest/identifier \
  -H 'Content-Type: application/json' \
  -d '{"id":"10.1038/nature12345"}'
```

The server tries NCBI first. Europe PMC is the fallback. The response holds `pmid`, `title`, `pdf_url`, and `doi`.

```json
{"pmid": "...", "title": "...", "pdf_url": "...", "doi": "..."}
```

## Layout

- `cmd/rhizome` holds the serve command.
- `internal/server` holds the router and handlers.
- `internal/ingest` holds PMID lookup, DOI lookup, and PDF lookup.

## Contribute

1. Check out the repo and make a branch.
2. Build with `go build ./...`.
3. Run `go test ./...`.
4. Run `golangci-lint run ./...`.
5. Open a pull request with a short summary.
