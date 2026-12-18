# Go PDF Handling and Gemini Interactions API

Research verified on 2026-12-17 against primary sources:

- `google.golang.org/genai` v1.84.0 (`go doc` verified)
- Gemini Interactions API docs (`aistudio.google.com/docs/interactions-api.md`, `structured-output.md`, `document-processing.md`)
- Local repository `../golex` (`google.golang.org/genai` v1.65.0, `fp-go` v2, `fp-go-loom`)
- Local repository `/Users/sba964/Projects/devenv/golang/learn-golang/llm/summarization-gemini`

## Recommendation

1. Use `google.golang.org/genai` v1.84.0 with the **Interactions API** (`client.Interactions.Create`) and **`gemini-4-hydrogen`** (1M context window).
2. Send uploaded PDFs directly to Gemini as native `application/pdf` documents via the **Files API** (`client.Files.Upload`) for large or reused papers, or inline base64 `DocumentContent` for small one-off papers. Do not parse PDF text locally for Gemini curation.
3. Reuse the `fp-go` v2 client and pipeline pattern from `../golex` (`internal/gemini/client.go` and `internal/upload/`), upgraded to `genai` v1.84.0 and `client.Interactions`.
4. Add local text extraction only if the UI or database needs raw plain text outside Gemini. In that case, compare `github.com/go-fast-docs/go-fast-pdf` v0.14.0 (pure Go, MIT) against an Apache Tika sidecar (`github.com/google/go-tika/tika`, as in `summarization-gemini`).

## Gemini Interactions API in Go

The Interactions API is GA on `v1` and is the recommended interface for new Gemini projects. `google.golang.org/genai` v1.84.0 exposes `client.Interactions` with typed models in:

- `google.golang.org/genai/interactions/models/interactions`
- `google.golang.org/genai/interactions/models/operations`

Key capabilities verified in `v1.84.0`:

- **Model:** `interactions.Model("gemini-4-hydrogen")`.
- **Structured JSON output:** Pass `ResponseFormat` with `interactions.TextResponseFormat` (`MimeType: application/json`, `Schema: map[string]any{...}`) and read `resp.Interaction.GetOutputText()`. Validate the decoded JSON locally in Go.
- **Native PDF input:** Pass `interactions.DocumentContent` with either `URI` (from `client.Files.Upload`, stored 48 hours at no cost, polled until `genai.FileStateActive`) or inline `Data` (base64 PDF). Gemini 4 reads up to 1,000 PDF pages, including tables, figures, diagrams, and scans.
- **Execution modes:** Supports synchronous responses, server-sent event streams (`Stream: genai.Ptr(true)`), server-side multi-turn state (`PreviousInteractionID`, retained 55 days on Paid tier or 1 day on Free tier, or `Store: genai.Ptr(false)` for stateless calls), and background jobs (`Background: genai.Ptr(true)`).

### `fp-go` v2 Integration Pattern

Follow `../golex/internal/gemini/client.go` for client setup and wrap `client.Interactions.Create` inside `IOE.TryCatchError` with `IOE.MapLeft`:

```go
func createClient(ctx context.Context, apiKey string) IOE.IOEither[error, *genai.Client] {
	return F.Pipe1(
		IOE.TryCatchError(func() (*genai.Client, error) {
			return genai.NewClient(ctx, &genai.ClientConfig{
				APIKey:  apiKey,
				Backend: genai.BackendGeminiAPI,
			})
		}),
		IOE.MapLeft[*genai.Client](fpgoerrors.OnError("create gemini client")),
	)
}
```

Create any per-call `context.WithTimeout` inside the lazy `IOE.TryCatchError` callback so the timer starts when the pipeline executes.

## Re-evaluation of Local Repositories

### `../golex`

- **Strengths to reuse:** Canonical `fp-go` v2 + `fp-go-loom` structure (`IOE.TryCatchError`, `IOE.MapLeft`, lenses on state structs, `matchopt.First`, `pipelinecheck` and `loomcheck` tests).
- **What differs for Ontology Curator:** `golex` uses `client.FileSearchStores` and `client.Models.GenerateContent` for multi-document RAG search over a persistent corpus. Single-paper ontology curation needs full-document multimodal context and strict JSON schema output, which **Files API + Interactions API** (`client.Files.Upload` + `client.Interactions.Create`) serves directly without RAG chunk loss. Keep File Search Stores as a future option if curators later search across many papers at once.

### `learn-golang/llm/summarization-gemini`

- **What to carry forward:** The dual-mode concept of native PDF upload (`application/pdf`) directly to Gemini without local text extraction, plus optional Apache Tika (`github.com/google/go-tika/tika`) when plain text is needed.
- **What to leave behind:** It uses the legacy Vertex-only SDK (`cloud.google.com/go/vertexai/genai`), legacy Gemini 1.5 pricing constants, GCS upload coupling, and imperative Go handlers. Replace all of those with `google.golang.org/genai` v1.84.0, `gemini-4-hydrogen`, Interactions API, and `fp-go` v2 pipelines.

## PDF Extraction Options (Only If Local Plain Text Is Needed)

Because `gemini-4-hydrogen` reads PDFs natively, local PDF text extraction is **not required** for `POST /api/curate/suggest`. Evaluate these options only if `rhizome` must also return plain text, word counts, or full-text search indexes independently of Gemini:

| Option | Type | License | Trade-offs |
| --- | --- | --- | --- |
| **Gemini Files API + Interactions API** | Native multimodal | Google API | Best primary path for curation. Reads up to 1,000 pages, tables, figures, and scans. No local parser or OCR needed. |
| **GoFast PDF (`go-fast-pdf` v0.14.0)** | Pure Go 1.26+ | MIT | `OpenBytes` avoids copies and reports `part.image_only` and `limit.exceeded` warnings. Pre-v1 API, no OCR, requires explicit memory and worker caps. |
| **Apache Tika (`go-tika`)** | HTTP sidecar | Apache-2.0 | Proven in `summarization-gemini`. Isolates parser crashes and memory out of the Go process, but adds a JVM sidecar container. |
| **Poppler `pdftotext`** | Subprocess CLI | GPL | Mature layout extraction, but requires binary packaging, subprocess limits, and GPL compliance review. |
| **`go-fitz` / `unipdf`** | CGO / Pure Go | AGPL-3.0 / Commercial EULA | Avoid due to license restrictions. |
