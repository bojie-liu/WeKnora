// Package providers registers Perplexity's embedding API.
//
// Facts (https://docs.perplexity.ai/docs/embeddings/standard-embeddings):
//   - embeddings are served at https://api.perplexity.ai/v1/embeddings and
//     authenticate with `Authorization: Bearer`;
//   - `input_type` is required on every request and accepts only `query`
//     (what a user types into search) and `document` (everything indexed,
//     including titles, summaries and FAQ entries, however short). The same
//     text embedded as the two kinds produces different vectors, so a
//     retrieval pair must mark its two sides;
//   - `encoding_format` has no float form. The answer carries a base64
//     string of signed int8 values, one per dimension; base64_int8 is the
//     default and base64_binary is the other choice. The shared client
//     decodes base64_int8; base64_binary is deliberately not offered here
//     because nothing in this build sends it;
//   - `dimensions` narrows a v1 vector to a multiple of 8 (128..1024 on the
//     0.6B models, up to 2560 on the 4B models) and selects 1024 or 2048 on
//     the 9B v2 model. It is sent only when the row opts in, like every
//     other vendor's width field;
//   - one request takes at most 512 texts, 32768 tokens per text and 120000
//     tokens in total.
//
// The contextualized v1 models (pplx-embed-context-v1-*) live on
// /v1/contextualizedembeddings and answer with a nested per-chunk vector
// list. No protocol in this build speaks that shape, so they are not in the
// catalog.
package providers

import (
	_ "embed"

	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/types"
)

//go:embed assets/perplexity.svg
var perplexityIcon []byte

// PerplexityID is the provider identifier stored on model rows.
const PerplexityID = "perplexity"

// PerplexityBaseURL serves the standard embeddings endpoint.
const PerplexityBaseURL = "https://api.perplexity.ai/v1"

func newPerplexityProvider() *Definition {
	return &Definition{
		ID:           PerplexityID,
		Name:         "Perplexity",
		Names:        map[string]string{"zh-CN": "Perplexity"},
		Description:  "pplx-embed-v2-context-0.6b, pplx-embed-v2-context-9b, pplx-embed-v1-4b, etc.",
		Website:      "https://www.perplexity.ai",
		Icon:         perplexityIcon,
		API:          api.APIOpenAICompletions,
		Order:        57,
		RequiresAuth: true,
		Auth:         AuthBearer,
		URLPatterns:  []string{"api.perplexity.ai"},
		DefaultBaseURLs: map[types.ModelType]string{
			types.ModelTypeEmbedding: PerplexityBaseURL,
		},
		ModelTypes: []types.ModelType{types.ModelTypeEmbedding},
		Compat: VendorCompat{
			Embeddings: api.EmbeddingsCompat{
				// The vendor has no float encoding. Naming the default
				// explicitly keeps the request self-describing and pins the
				// decoder to the one base64 form it implements.
				EncodingFormat: api.Ptr("base64_int8"),
				// Required. `query` is only for what a user types into
				// search; every indexed text is a `document`.
				InputTypeField:  api.Ptr("input_type"),
				InputTypeValues: map[string]string{"document": "document", "query": "query"},
				DimensionsField: api.Ptr("dimensions"),
				MaxBatchSize:    api.Ptr(512),
			},
		},
	}
}
