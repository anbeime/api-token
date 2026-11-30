// Package freellm holds the curated FreeLLM provider pool for the TOPGO
// Gateway — the enterprise counterpart to OmniRoute's "90+ free / 11
// permanently free" catalog.
//
// This is a SEED CATALOG, not a live client. It is consumed by the
// Orchestrator-side provisioning flow (planned) to insert rows into the
// Gateway's existing `channel` table, tagged as free-tier and health-monitored
// by the existing channel_monitor infrastructure
// (see backend/ent/channelmonitor + backend/internal/service/channel.go).
//
// Auth model: only Pollinations is truly keyless. Every other entry is a
// free TIER (rate-limited but no monthly fee) or signup-credits provider —
// the operator must supply their own credential when enabling the channel.
// This matches the enterprise posture: free sources stretch the budget, they
// do not replace credential governance.
//
// Accuracy note: base URLs and model ids reflect each provider's public
// OpenAI/Anthropic-compatible endpoint at time of writing. Providers change
// these; channel_monitor's request-template probing will detect drift. Treat
// this list as a starting catalog, not a contract.
package freellm

// AuthScheme describes how a channel authenticates upstream.
type AuthScheme string

const (
	AuthNone    AuthScheme = "none"      // no credential required
	AuthBearer  AuthScheme = "bearer"    // Authorization: Bearer <key>
	AuthXAPIKey AuthScheme = "x-api-key" // x-api-key header (Anthropic-style)
)

// Protocol is the wire format the upstream speaks.
type Protocol string

const (
	ProtoOpenAI         Protocol = "openai"          // /v1/chat/completions
	ProtoOpenAIResponses Protocol = "openai-responses" // /v1/responses
	ProtoAnthropic      Protocol = "anthropic"       // /v1/messages
)

// FreeTier classifies the free-ness of a provider.
type FreeTier string

const (
	TierUncapped      FreeTier = "uncapped"       // permanently free, no hard cap (rare)
	TierFree          FreeTier = "free-tier"      // free with rate/usage limits
	TierSignupCredits FreeTier = "signup-credits" // one-time free credit grant
)

// Provider describes one seedable free upstream.
type Provider struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	BaseURL      string     `json:"base_url"`
	AuthScheme   AuthScheme `json:"auth_scheme"`
	Protocol     Protocol   `json:"protocol"`
	FreeTier     FreeTier   `json:"free_tier"`
	Models       []string   `json:"models"`
	RateLimitRPM int        `json:"rate_limit_rpm,omitempty"` // 0 = unknown
	DocsURL      string     `json:"docs_url"`
	Notes        string     `json:"notes,omitempty"`
}

// SeedCatalog returns the curated default free-provider pool.
//
// Selection criteria: a real public OpenAI/Anthropic-compatible endpoint,
// a genuine free tier (not just a trial), and broad model coverage. Ordered
// keyless-first so a fresh install gets *something* working with zero
// credentials before the operator adds keyed channels.
func SeedCatalog() []Provider {
	return []Provider{
		{
			ID:         "pollinations",
			Name:       "Pollinations AI",
			BaseURL:    "https://text.pollinations.ai/openai",
			AuthScheme: AuthNone,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierUncapped,
			Models:     []string{"openai"},
			DocsURL:    "https://pollinations.ai",
			Notes:      "Keyless. Community-hosted; expect variable latency.",
		},
		{
			ID:           "groq",
			Name:         "Groq",
			BaseURL:      "https://api.groq.com/openai/v1",
			AuthScheme:   AuthBearer,
			Protocol:     ProtoOpenAI,
			FreeTier:     TierFree,
			Models:       []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant"},
			RateLimitRPM: 30,
			DocsURL:      "https://console.groq.com/docs",
		},
		{
			ID:         "google-gemini",
			Name:       "Google AI Studio (Gemini)",
			BaseURL:    "https://generativelanguage.googleapis.com/v1beta/openai",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierFree,
			Models:     []string{"gemini-1.5-flash", "gemini-2.0-flash"},
			DocsURL:    "https://ai.google.dev/gemini-api/docs/openai",
			Notes:      "Generous free tier; OpenAI-compatible endpoint.",
		},
		{
			ID:           "cerebras",
			Name:         "Cerebras",
			BaseURL:      "https://api.cerebras.ai/v1",
			AuthScheme:   AuthBearer,
			Protocol:     ProtoOpenAI,
			FreeTier:     TierFree,
			Models:       []string{"llama3.1-8b", "llama-3.3-70b"},
			RateLimitRPM: 30,
			DocsURL:      "https://inference.cerebras.ai",
			Notes:        "Fastest inference latency in the pool.",
		},
		{
			ID:         "sambanova",
			Name:       "SambaNova",
			BaseURL:    "https://api.sambanova.ai/v1",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierFree,
			Models:     []string{"Meta-Llama-3.1-8B-Instruct", "Meta-Llama-3.1-70B-Instruct"},
			DocsURL:    "https://docs.sambanova.ai/cloud/docs/get-started/supported-models",
		},
		{
			ID:         "deepseek",
			Name:       "DeepSeek",
			BaseURL:    "https://api.deepseek.com/v1",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierSignupCredits,
			Models:     []string{"deepseek-chat", "deepseek-reasoner"},
			DocsURL:    "https://api-docs.deepseek.com",
		},
		{
			ID:         "mistral",
			Name:       "Mistral La Plateforme",
			BaseURL:    "https://api.mistral.ai/v1",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierFree,
			Models:     []string{"mistral-small-latest", "open-mistral-nemo"},
			DocsURL:    "https://docs.mistral.ai",
		},
		{
			ID:         "together",
			Name:       "Together AI",
			BaseURL:    "https://api.together.xyz/v1",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierSignupCredits,
			Models:     []string{"meta-llama/Llama-3.3-70B-Instruct-Turbo-Free"},
			DocsURL:    "https://docs.together.ai",
			Notes:      "Free signup credits; several -Free model variants.",
		},
		{
			ID:         "openrouter-free",
			Name:       "OpenRouter (free models)",
			BaseURL:    "https://openrouter.ai/api/v1",
			AuthScheme: AuthBearer,
			Protocol:   ProtoOpenAI,
			FreeTier:   TierFree,
			Models:     []string{"free: meta-llama/llama-3.3-70b-instruct", "free: qwen/qwen-2.5-72b-instruct"},
			DocsURL:    "https://openrouter.ai/docs",
			Notes:      "Aggregate of many providers; :free suffixed models are free.",
		},
		{
			ID:         "kiro",
			Name:       "Kiro",
			BaseURL:    "https://prod.us-east-1.kiro.dev",
			AuthScheme: AuthXAPIKey,
			Protocol:   ProtoAnthropic,
			FreeTier:   TierUncapped,
			Models:     []string{"claude-sonnet-4"},
			DocsURL:    "https://kiro.dev",
			Notes:      "Anthropic-compatible; subject to provider availability.",
		},
	}
}

// Find returns the provider with the given id, or nil.
func Find(id string) *Provider {
	for i := range catalog {
		if catalog[i].ID == id {
			return &catalog[i]
		}
	}
	return nil
}

// catalog is package-level so Find can scan it without re-allocating.
var catalog = SeedCatalog()
