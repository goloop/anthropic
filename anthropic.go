package anthropic

import "github.com/goloop/ai"

// Defaults for a new Client.
const (
	// DefaultBaseURL is the Anthropic API base URL.
	DefaultBaseURL = "https://api.anthropic.com"
	// DefaultVersion is the anthropic-version header sent with every request.
	DefaultVersion = "2023-06-01"
	// DefaultMaxTokens is used when a Request leaves MaxTokens unset, which the
	// Messages API requires.
	DefaultMaxTokens = 1024
)

// Convenience model identifiers for the current model generation. Any model
// string is accepted; use Models to discover what the account can call.
const (
	ModelClaudeOpus56   = "claude-opus-5-6"
	ModelClaudeSonnet56 = "claude-sonnet-5-6"
	ModelClaudeHaiku55  = "claude-haiku-5-5"
	ModelClaudeSonnet5  = "claude-sonnet-5"
	ModelClaudeOpus48   = "claude-opus-4-8"
	ModelClaudeHaiku45  = "claude-haiku-4-5-20251001"
)

// Client is an Anthropic API client. It implements [ai.Client] and adds the
// provider's native endpoints (token counting, models, message batches).
type Client struct {
	opts          ai.Options
	version       string
	beta          []string
	maxTokens     int
	webSearchType string
}

var _ ai.Client = (*Client)(nil)

// New returns a Client for the given API key. Shared options (WithBaseURL,
// WithHTTPClient, WithTimeout, WithMaxRetries, WithHeader) and Anthropic
// options (WithVersion, WithBeta, WithMaxTokens, WithWebSearchTool) configure
// it.
func New(apiKey string, opts ...Option) *Client {
	s := settings{
		version:       DefaultVersion,
		maxTokens:     DefaultMaxTokens,
		webSearchType: WebSearchToolType,
	}
	for _, o := range opts {
		o(&s)
	}

	o := ai.NewOptions(apiKey, s.aiOpts...)
	if o.BaseURL == "" {
		o.BaseURL = DefaultBaseURL
	}

	return &Client{
		opts:          o,
		version:       s.version,
		beta:          s.beta,
		maxTokens:     s.maxTokens,
		webSearchType: s.webSearchType,
	}
}
