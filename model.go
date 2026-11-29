package synapse

import "encoding/json"

// ─── Auth ────────────────────────────────────────────────────────────────────

// LoginRequest holds the credentials for the login endpoint.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// RememberMe extends the token expiry to 30 days when true.
	// Omit or set false for the default short-lived session.
	RememberMe bool `json:"remember_me,omitempty"`
}

// LoginResponse is returned on successful login or healthcheck.
type LoginResponse struct {
	Token         string          `json:"token"`
	Expire        string          `json:"expire"`
	SystemTimeUTC string          `json:"system_time_utc"`
	User          UserResponseDto `json:"user"`
}

// OTPRequest requests a one-time password to be sent to the given email.
type OTPRequest struct {
	Email string `json:"email"`
}

// OTPResetPasswordRequest resets a user password using an OTP code.
type OTPResetPasswordRequest struct {
	Email    string `json:"email"`
	OTP      string `json:"otp"`
	Password string `json:"password"`
}

// ApiTokenCreateRequest is the body for creating an API token.
type ApiTokenCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// ExpireAt is optional; if omitted the server sets a default expiry.
	ExpireAt string `json:"expire_at,omitempty"`
}

// ApiTokenCreateResponse describes a created or listed API token.
type ApiTokenCreateResponse struct {
	UUID        string `json:"uuid"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Token       string `json:"token"`
	TenantUUID  string `json:"tenant_uuid"`
	UserUUID    string `json:"user_uuid"`
	ExpireAt    string `json:"expire_at"`
	CreatedAt   string `json:"create_at"`
}

// ListApiTokensResponse is the paginated response for the API token list.
type ListApiTokensResponse struct {
	UserUUID  string                   `json:"user_uuid"`
	Page      int                      `json:"page"`
	Size      int                      `json:"size"`
	APITokens []ApiTokenCreateResponse `json:"api_tokens"`
}

// ─── User ────────────────────────────────────────────────────────────────────

// UserRole represents the access level of a user within the system.
type UserRole string

const (
	UserRoleSystemAdmin UserRole = "SYSTEM_ADMIN"
	UserRoleTenantAdmin UserRole = "TENANT_ADMIN"
	UserRoleTenantUser  UserRole = "TENANT_USER"
)

// UserResponseDto is the user shape returned by the API.
type UserResponseDto struct {
	UUID       string   `json:"uuid"`
	Name       string   `json:"name"`
	Email      string   `json:"email"`
	Role       UserRole `json:"role"`
	TenantUUID string   `json:"tenant_uuid"`
	Live       bool     `json:"live"`
	CreatedAt  string   `json:"create_at"`
	UpdatedAt  string   `json:"update_at"`
}

// CreateUserRequestDto is the body for creating a user.
type CreateUserRequestDto struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Password string   `json:"password"`
	Role     UserRole `json:"role"`
}

// UpdateUserRequestDto is the body for partially updating a user.
type UpdateUserRequestDto struct {
	Name     string   `json:"name,omitempty"`
	Email    string   `json:"email,omitempty"`
	Password string   `json:"password,omitempty"`
	Role     UserRole `json:"role,omitempty"`
}

// ListUsersParams holds query parameters for the user list endpoint.
type ListUsersParams struct {
	Page int
	Size int
	// TenantIdentifier filters by tenant UUID or document (SystemAdmin only).
	TenantIdentifier string
}

// ─── Tenant ──────────────────────────────────────────────────────────────────

// TenantResponseDto is the tenant shape returned by the API.
type TenantResponseDto struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	Document  string `json:"document"`
	Live      bool   `json:"live"`
	CreatedAt string `json:"createAt"`
	UpdatedAt string `json:"updateAt"`
}

// TenantsResponseDto is the paginated response for the tenant list.
type TenantsResponseDto struct {
	Page    int                 `json:"page"`
	Size    int                 `json:"size"`
	Tenants []TenantResponseDto `json:"tenants"`
}

// CreateTenantRequestDto is the body for creating a tenant.
type CreateTenantRequestDto struct {
	ID       string `json:"uuid"`
	Name     string `json:"name"`
	Document string `json:"document"`
}

// UpdateTenantRequestDto is the body for partially updating a tenant.
type UpdateTenantRequestDto struct {
	Name     string `json:"name,omitempty"`
	Document string `json:"document,omitempty"`
	// Live uses a pointer so false can be distinguished from omitted.
	Live *bool `json:"live,omitempty"`
}

// ─── Provider ────────────────────────────────────────────────────────────────

// ProviderResponseDto describes a catalog integration provider (e.g. Google, OpenAI).
type ProviderResponseDto struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	LogoURL   string `json:"logo_url"`
	Website   string `json:"website"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ProvidersResponseDto is the paginated response for the provider list.
type ProvidersResponseDto struct {
	Page      int                   `json:"page"`
	Size      int                   `json:"size"`
	Providers []ProviderResponseDto `json:"providers"`
}

// ─── Service ─────────────────────────────────────────────────────────────────

// ServiceResponseDto describes a catalog integration service.
type ServiceResponseDto struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Slug             string `json:"slug"`
	ProviderID       string `json:"provider_id"`
	BaseURL          string `json:"base_url"`
	AuthType         string `json:"auth_type"`
	DocumentationURL string `json:"documentation_url"`
}

// ServicesResponseDto is the paginated response for the service list.
type ServicesResponseDto struct {
	Page     int                  `json:"page"`
	Size     int                  `json:"size"`
	Services []ServiceResponseDto `json:"services"`
}

// ─── OpenAI ──────────────────────────────────────────────────────────────────

// OpenAIModel is the model identifier accepted by the OpenAI integration.
type OpenAIModel string

const (
	OpenAIModelGPT4oMini  OpenAIModel = "gpt-4o-mini"
	OpenAIModelGPT4o      OpenAIModel = "gpt-4o"
	OpenAIModelGPT4_1     OpenAIModel = "gpt-4.1"
	OpenAIModelGPT4_1Mini OpenAIModel = "gpt-4.1-mini"
	OpenAIModelO4Mini     OpenAIModel = "o4-mini"
)

// OpenAICredentialsDTO holds the API key for the OpenAI integration.
type OpenAICredentialsDTO struct {
	Token string `json:"token"`
}

// OpenAISettingsDTO configures model and sampling behaviour.
type OpenAISettingsDTO struct {
	Model OpenAIModel `json:"model"`
	// Temperature ranges 0–2; omitted when zero.
	Temperature float64 `json:"temperature,omitempty"`
}

// ConfigureOpenAIRequest is the body for creating/updating the OpenAI integration.
type ConfigureOpenAIRequest struct {
	Credentials OpenAICredentialsDTO `json:"credentials"`
	Settings    OpenAISettingsDTO    `json:"settings"`
	IsActive    bool                 `json:"is_active,omitempty"`
}

// ChatCompletionRequest is the body for a chat completion call.
type ChatCompletionRequest struct {
	Prompt string `json:"prompt"`
}

// ChatCompletionResponse is the response from a chat completion call.
type ChatCompletionResponse struct {
	Response string `json:"response"`
}

// AnalyzeImageResponse is returned by both OpenAI and Google Vision image endpoints.
type AnalyzeImageResponse struct {
	Response string `json:"response"`
}

// TranscribeAudioRequest groups all parameters for the audio transcription endpoint.
type TranscribeAudioRequest struct {
	// FileName is used as the multipart filename (e.g. "recording.mp3").
	FileName string
	// Content is the raw audio file bytes.
	Content []byte
	// Model selects the transcription engine: whisper-1 | gpt-4o-transcribe | gpt-4o-mini-transcribe.
	Model string
	// Language hints the spoken language (e.g. "pt", "en", "es").
	Language string
	// Prompt is optional auxiliary text to improve transcription accuracy.
	Prompt string
}

// TranscribeAudioFromURLRequest groups all parameters for the audio transcription
// endpoint when the audio file is fetched from a download URL by the server.
type TranscribeAudioFromURLRequest struct {
	// FileURL is the download link the server uses to fetch the audio file.
	FileURL string `json:"file_url"`
	// Model selects the transcription engine: whisper-1 | gpt-4o-transcribe | gpt-4o-mini-transcribe.
	Model string `json:"model,omitempty"`
	// Language hints the spoken language (e.g. "pt", "en", "es").
	Language string `json:"language,omitempty"`
	// Prompt is optional auxiliary text to improve transcription accuracy.
	Prompt string `json:"prompt,omitempty"`
}

// AnalyzeImageFromURLRequest is the body for analysing an image that the server
// fetches from a download URL (OpenAI image analysis).
type AnalyzeImageFromURLRequest struct {
	FileURL string `json:"file_url"`
	Prompt  string `json:"prompt"`
}

// TranscriptionResponse is the response from the audio transcription endpoint.
type TranscriptionResponse struct {
	Response string `json:"response"`
}

// ─── Google ──────────────────────────────────────────────────────────────────

// VisionAICredentialsDTO holds the API key for the Google Vision integration.
type VisionAICredentialsDTO struct {
	Token string `json:"token"`
}

// ConfigureGoogleRequest is the body for creating/updating the Google Vision integration.
type ConfigureGoogleRequest struct {
	Credentials VisionAICredentialsDTO `json:"credentials"`
	IsActive    bool                   `json:"is_active,omitempty"`
}

// VisionOCRFromURLRequest is the body for the Google Vision OCR endpoint when the
// image is fetched by the server from a download URL.
type VisionOCRFromURLRequest struct {
	FileURL string `json:"file_url"`
}

// ─── Chatvolt ────────────────────────────────────────────────────────────────

// ChatvoltCredentialsDTO holds the API key for the Chatvolt integration.
type ChatvoltCredentialsDTO struct {
	Token string `json:"token"`
}

// ConfigureChatvoltRequest is the body for creating/updating the Chatvolt integration.
type ConfigureChatvoltRequest struct {
	Credentials ChatvoltCredentialsDTO `json:"credentials"`
	IsActive    bool                   `json:"is_active,omitempty"`
}

// ChatvoltContact carries optional contact metadata attached to a Chatvolt query.
type ChatvoltContact struct {
	UserID      string `json:"userId,omitempty"`
	Email       string `json:"email,omitempty"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	PhoneNumber string `json:"phoneNumber,omitempty"`
}

// ChatvoltAgentQueryRequest is the body for querying a Chatvolt agent.
type ChatvoltAgentQueryRequest struct {
	AgentID string `json:"agentId"`
	Query   string `json:"query"`
	// ConversationID keeps context across turns; omit to start a new conversation.
	ConversationID string `json:"conversationId,omitempty"`
	// Streaming should generally be false for synchronous responses.
	Streaming bool             `json:"streaming"`
	Contact   *ChatvoltContact `json:"contact,omitempty"`
}

// ChatvoltAgentVisibility indicates whether a Chatvolt agent is publicly accessible.
type ChatvoltAgentVisibility string

const (
	ChatvoltAgentVisibilityPublic  ChatvoltAgentVisibility = "public"
	ChatvoltAgentVisibilityPrivate ChatvoltAgentVisibility = "private"
)

// ChatvoltAgentItem describes a single Chatvolt agent returned by the catalog.
type ChatvoltAgentItem struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	IconUrl     *string                 `json:"iconUrl,omitempty"`
	Description string                  `json:"description"`
	ModelName   string                  `json:"modelName"`
	Visibility  ChatvoltAgentVisibility `json:"visibility"`
}

// ListChatvoltAgentsResponse is the response for the Chatvolt agents list endpoint.
type ListChatvoltAgentsResponse struct {
	Agents []ChatvoltAgentItem `json:"agents"`
}

// ChatvoltAgentQueryResponse is the response from a Chatvolt agent query.
type ChatvoltAgentQueryResponse struct {
	Answer         string      `json:"answer"`
	ConversationID string      `json:"conversationId"`
	MessageID      string      `json:"messageId"`
	VisitorID      string      `json:"visitorId"`
	Sources        interface{} `json:"sources"`
	Metadata       interface{} `json:"metadata"`
}

// ─── OpenRouter ───────────────────────────────────────────────────────────────

// OpenRouterSyncRequest is the body for syncing a workspace with OpenRouter.
// TenantUUID is optional and only honoured when the caller is a SystemAdmin.
type OpenRouterSyncRequest struct {
	TenantUUID string `json:"tenant_uuid,omitempty"`
}

// OpenRouterSyncResponse is returned after a successful workspace sync.
type OpenRouterSyncResponse struct {
	TenantUUID    string `json:"tenant_uuid"`
	WorkspaceID   string `json:"workspace_id"`
	KeyHash       string `json:"key_hash"`
	Active        bool   `json:"active"`
	AlreadySynced bool   `json:"already_synced"`
	SyncedAt      string `json:"synced_at"`
}

// OpenRouterDesyncResponse is returned after a successful workspace removal.
type OpenRouterDesyncResponse struct {
	TenantUUID string `json:"tenant_uuid"`
	Removed    bool   `json:"removed"`
}

// OpenRouterModelPricing holds per-token/request pricing for an OpenRouter model.
type OpenRouterModelPricing struct {
	Prompt     string `json:"prompt"`
	Completion string `json:"completion"`
	Image      string `json:"image,omitempty"`
	Request    string `json:"request,omitempty"`
}

// OpenRouterModelArchitecture holds the supported modalities for a model.
type OpenRouterModelArchitecture struct {
	InputModalities  []string `json:"input_modalities,omitempty"`
	OutputModalities []string `json:"output_modalities,omitempty"`
	Modality         string   `json:"modality,omitempty"`
}

// OpenRouterTopProvider holds information about the primary provider of a model.
type OpenRouterTopProvider struct {
	MaxCompletionTokens *int `json:"max_completion_tokens,omitempty"`
	IsModerated         bool `json:"is_moderated"`
}

// OpenRouterModelInfo describes a single model available on OpenRouter.
type OpenRouterModelInfo struct {
	ID                  string                      `json:"id"`
	Name                string                      `json:"name"`
	CanonicalSlug       string                      `json:"canonical_slug,omitempty"`
	Description         string                      `json:"description,omitempty"`
	ContextLength       int                         `json:"context_length,omitempty"`
	Created             int64                       `json:"created,omitempty"`
	KnowledgeCutoff     string                      `json:"knowledge_cutoff,omitempty"`
	Pricing             OpenRouterModelPricing      `json:"pricing"`
	Architecture        OpenRouterModelArchitecture `json:"architecture"`
	TopProvider         OpenRouterTopProvider       `json:"top_provider"`
	SupportedParameters []string                    `json:"supported_parameters,omitempty"`
	IsFree              bool                        `json:"is_free"`
}

// OpenRouterListModelsResponse is the paginated list of OpenRouter models.
type OpenRouterListModelsResponse struct {
	Models []OpenRouterModelInfo `json:"models"`
	Total  int                   `json:"total"`
}

type GuardrailModelSpec struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	InputModalities []string `json:"input_modalities"`
}

type GuardrailModelDefaults struct {
	TextModel          string `json:"text_model"`
	TextFallbackModel  string `json:"text_fallback_model"`
	ImageModel         string `json:"image_model"`
	ImageFallbackModel string `json:"image_fallback_model"`
	AudioModel         string `json:"audio_model"`
	AudioFallbackModel string `json:"audio_fallback_model"`
}

type GuardrailModelsResponse struct {
	Models   []GuardrailModelSpec   `json:"models"`
	Defaults GuardrailModelDefaults `json:"defaults"`
}

// OpenRouterEmbeddingModel describes a single embedding model returned live from the OpenRouter API.
type OpenRouterEmbeddingModel struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Provider        string   `json:"provider"`
	VectorSize      int      `json:"vector_size"`
	ContextLength   int      `json:"context_length,omitempty"`
	Description     string   `json:"description"`
	PricePer1M      string   `json:"price_per_token_usd"`
	IsFree          bool     `json:"is_free"`
	InputModalities []string `json:"input_modalities,omitempty"`
}

// OpenRouterListEmbeddingModelsResponse is the paginated list of OpenRouter embedding models.
type OpenRouterListEmbeddingModelsResponse struct {
	Models []OpenRouterEmbeddingModel `json:"models"`
	Total  int                        `json:"total"`
}

// OpenRouterModelTierInfo describes one service tier of a model: raw OpenRouter
// per-token prices (USD, as strings) and the providers serving that tier.
type OpenRouterModelTierInfo struct {
	PromptPrice     string   `json:"prompt_price"`
	CompletionPrice string   `json:"completion_price"`
	Providers       []string `json:"providers"`
}

// OpenRouterModelTiers holds the service tiers available for a model; each
// field is nil when the model does not offer that tier.
type OpenRouterModelTiers struct {
	Priority *OpenRouterModelTierInfo `json:"priority"`
	Flex     *OpenRouterModelTierInfo `json:"flex"`
}

// OpenRouterListModelTiersResponse is returned by ListModelTiers: the model ID
// and its available service tiers.
type OpenRouterListModelTiersResponse struct {
	Model string               `json:"model"`
	Tiers OpenRouterModelTiers `json:"tiers"`
}

// OpenRouterAnalyticsFilter is an additional filter for an analytics query.
// The "workspace" field is rejected by the server — it is applied automatically
// from the authenticated tenant.
type OpenRouterAnalyticsFilter struct {
	Field string `json:"field"`
	// Operator is one of: eq, neq, in, not_in, gt, gte, lt, lte.
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

// OpenRouterAnalyticsTimeRange bounds an analytics query. Start and End are
// RFC3339 timestamps (e.g. "2026-06-01T00:00:00Z").
type OpenRouterAnalyticsTimeRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// OpenRouterAnalyticsQueryRequest is the body for an arbitrary analytics query.
// Metrics/dimensions outside the daily materialized view (only tokens_total,
// total_usage and the model dimension are MV-compatible) are limited to a
// 31-day time range, as are the minute and hour granularities.
type OpenRouterAnalyticsQueryRequest struct {
	Metrics    []string                    `json:"metrics"`
	Dimensions []string                    `json:"dimensions,omitempty"`
	Filters    []OpenRouterAnalyticsFilter `json:"filters,omitempty"`
	// Granularity is one of: minute, hour, day (default), week, month.
	Granularity string `json:"granularity,omitempty"`
	// Limit caps the number of rows (default 1000, max 1000).
	Limit     int                          `json:"limit,omitempty"`
	TimeRange OpenRouterAnalyticsTimeRange `json:"time_range"`
}

// OpenRouterAnalyticsResult is the result of an analytics query. Row keys are
// dynamic and depend on the requested metrics/dimensions/granularity
// (e.g. date__day, created_at__month, model, tokens_total).
type OpenRouterAnalyticsResult struct {
	WorkspaceID string           `json:"workspace_id"`
	Rows        []map[string]any `json:"rows"`
	RowCount    int              `json:"row_count"`
	Truncated   bool             `json:"truncated"`
	QueryTimeMs int              `json:"query_time_ms"`
}

// OpenRouterMonthlyMetricItem is the usage of one model on a single day of the month.
type OpenRouterMonthlyMetricItem struct {
	Date        string  `json:"date"`
	Model       string  `json:"model"`
	TokensTotal int64   `json:"tokens_total"`
	TotalUsage  float64 `json:"total_usage"`
}

// OpenRouterMonthlyAnalyticsResponse is the per-model/day usage of a month.
type OpenRouterMonthlyAnalyticsResponse struct {
	WorkspaceID string                        `json:"workspace_id"`
	Month       string                        `json:"month"`
	Items       []OpenRouterMonthlyMetricItem `json:"items"`
	Total       int                           `json:"total"`
}

// OpenRouterTenantMonthlySpend is one tenant's aggregated OpenRouter spend for a month.
type OpenRouterTenantMonthlySpend struct {
	TenantUUID  string  `json:"tenant_uuid"`
	TenantName  string  `json:"tenant_name"`
	WorkspaceID string  `json:"workspace_id"`
	TotalUsage  float64 `json:"total_usage"`
	TokensTotal int64   `json:"tokens_total"`
	Requests    int64   `json:"requests"`
}

// OpenRouterAllTenantsMonthlyResponse is the monthly OpenRouter spend aggregated
// per tenant (sorted by cost descending) plus the month totals. SYSTEM_ADMIN only.
type OpenRouterAllTenantsMonthlyResponse struct {
	Month       string                         `json:"month"`
	Items       []OpenRouterTenantMonthlySpend `json:"items"`
	TotalUsage  float64                        `json:"total_usage"`
	TokensTotal int64                          `json:"tokens_total"`
	Requests    int64                          `json:"requests"`
	TenantCount int                            `json:"tenant_count"`
}

// OpenRouterAgentMonthlySpend is one tenant's monthly OpenRouter spend for a
// system agent type, measured on the agent's own API key in that tenant.
type OpenRouterAgentMonthlySpend struct {
	TenantUUID  string  `json:"tenant_uuid"`
	TenantName  string  `json:"tenant_name"`
	AgentUUID   string  `json:"agent_uuid"`
	WorkspaceID string  `json:"workspace_id"`
	KeyHash     string  `json:"key_hash"`
	TotalUsage  float64 `json:"total_usage"`
	TokensTotal int64   `json:"tokens_total"`
	Requests    int64   `json:"requests"`
}

// OpenRouterAgentMonthlyResponse is the monthly OpenRouter spend of one system
// agent type aggregated per tenant (sorted by cost descending) plus the month
// totals. Without TenantUUID (SYSTEM_ADMIN), it is the rollup across all tenants
// with an active key for the agent.
type OpenRouterAgentMonthlyResponse struct {
	Month       string                        `json:"month"`
	AgentUUID   string                        `json:"agent_uuid"`
	Items       []OpenRouterAgentMonthlySpend `json:"items"`
	TotalUsage  float64                       `json:"total_usage"`
	TokensTotal int64                         `json:"tokens_total"`
	Requests    int64                         `json:"requests"`
	TenantCount int                           `json:"tenant_count"`
}

// OpenRouterAnalyticsMetricInfo describes a metric available for analytics queries.
type OpenRouterAnalyticsMetricInfo struct {
	Name          string `json:"name"`
	DisplayLabel  string `json:"display_label"`
	IsRate        bool   `json:"is_rate"`
	DisplayFormat string `json:"display_format"`
}

// OpenRouterAnalyticsDimensionInfo describes a dimension available for analytics queries.
type OpenRouterAnalyticsDimensionInfo struct {
	Name         string `json:"name"`
	DisplayLabel string `json:"display_label"`
}

// OpenRouterAnalyticsOperatorInfo describes a filter operator available for analytics queries.
type OpenRouterAnalyticsOperatorInfo struct {
	Name      string `json:"name"`
	ValueType string `json:"value_type"`
}

// OpenRouterAnalyticsGranularityInfo describes a granularity available for analytics queries.
type OpenRouterAnalyticsGranularityInfo struct {
	Name         string `json:"name"`
	DisplayLabel string `json:"display_label"`
}

// OpenRouterAnalyticsMeta aggregates the analytics metadata of the tenant's workspace.
type OpenRouterAnalyticsMeta struct {
	Metrics       []OpenRouterAnalyticsMetricInfo      `json:"metrics"`
	Dimensions    []OpenRouterAnalyticsDimensionInfo   `json:"dimensions"`
	Operators     []OpenRouterAnalyticsOperatorInfo    `json:"operators"`
	Granularities []OpenRouterAnalyticsGranularityInfo `json:"granularities"`
}

// ─── Knowledge – Collection ───────────────────────────────────────────────────

// CreateCollectionRequest is the body for creating a Qdrant vector collection.
type CreateCollectionRequest struct {
	// TenantUUID is required when the caller is SYSTEM_ADMIN; ignored for other roles.
	TenantUUID *string `json:"tenant_uuid,omitempty"`
	Name       string  `json:"name"`
	// VectorSize is the dimension of the embedding vectors (e.g. 1536 for text-embedding-ada-002).
	// When zero the server uses its default (1536).
	VectorSize uint64 `json:"vector_size,omitempty"`
	// Distance is the similarity metric: "Cosine" (default), "Euclid", or "Dot".
	Distance string `json:"distance,omitempty"`
}

// CollectionResponse describes a single Qdrant collection registered for a tenant.
type CollectionResponse struct {
	UUID                 string `json:"uuid"`
	TenantUUID           string `json:"tenant_uuid"`
	Name                 string `json:"name"`
	QdrantCollectionName string `json:"qdrant_collection_name"`
	VectorSize           uint64 `json:"vector_size"`
	Distance             string `json:"distance"`
	EmbedModel           string `json:"embed_model"`
	CreatedAt            string `json:"createAt"`
	UpdatedAt            string `json:"updateAt"`
}

// CollectionsResponse is the paginated list of collections for a tenant.
type CollectionsResponse struct {
	Collections []CollectionResponse `json:"collections"`
	Page        int                  `json:"page"`
	Size        int                  `json:"size"`
	Total       int64                `json:"total"`
}

// ─── Knowledge – Document Estimate ─────────────────────────────────────────────

// EstimateDocumentRequest groups the parameters for cost estimation.
type EstimateDocumentRequest struct {
	EmbedModel string
	ChunkSize  int
	Overlap    int
	FileName   string
	Content    []byte
}

// EstimateDocumentResponse is the cost estimate returned before upload.
type EstimateDocumentResponse struct {
	Pages        int     `json:"pages"`
	TextChars    int     `json:"text_chars"`
	EstTokens    int     `json:"est_tokens"`
	PricePer1M   string  `json:"price_per_1m_usd"`
	EstCostUSD   float64 `json:"est_cost_usd"`
	SupportsImg  bool    `json:"supports_image"`
	ImgEstTokens int     `json:"img_est_tokens,omitempty"`
}

// ─── Knowledge – Document ─────────────────────────────────────────────────────

// UploadDocumentRequest groups all parameters for the document upload endpoint.
type UploadDocumentRequest struct {
	// TenantUUID is required when the caller is SYSTEM_ADMIN; ignored for other roles.
	TenantUUID *string
	// CollectionUUID is the UUID of the target Qdrant collection.
	CollectionUUID string
	// EmbedModel is the OpenRouter embedding model ID (e.g. "openai/text-embedding-ada-002").
	EmbedModel string
	// ChunkSize is the chunk size in characters (default: 1000 when zero).
	ChunkSize int
	// ChunkOverlap is the overlap between chunks in characters (default: 200 when zero).
	ChunkOverlap int
	// FileName is the multipart filename (e.g. "report.pdf").
	FileName string
	// Content is the raw file bytes (PDF, HTML, DOCX, XLSX, CSV).
	Content []byte
}

// ProcessingStep is one step in the document processing pipeline.
type ProcessingStep struct {
	Step   string `json:"step"`
	Detail string `json:"detail"`
	Status string `json:"status"`
	Tokens int    `json:"tokens"`
}

// DocumentResponse describes a document that has been uploaded and vectorized.
type DocumentResponse struct {
	UUID           string           `json:"uuid"`
	TenantUUID     string           `json:"tenant_uuid"`
	CollectionUUID string           `json:"collection_uuid"`
	Filename       string           `json:"filename"`
	FileType       string           `json:"file_type"`
	EmbedModel     string           `json:"embed_model"`
	ChunkCount     int              `json:"chunk_count"`
	VectorSize     int              `json:"vector_size"`
	TokensUsed     int64            `json:"tokens_used"`
	Status         string           `json:"status"`
	ErrorMessage   string           `json:"error_message,omitempty"`
	ProcessingInfo []ProcessingStep `json:"processing_info"`
	CreatedAt      string           `json:"created_at"`
	UpdatedAt      string           `json:"updated_at"`
}

// ListDocumentsResponse is the paginated list of documents in a collection.
type ListDocumentsResponse struct {
	Documents []DocumentResponse `json:"documents"`
	Page      int                `json:"page"`
	Size      int                `json:"size"`
}

// DocumentChunkResponse is a single vectorized text chunk stored in Qdrant.
type DocumentChunkResponse struct {
	ID           string `json:"id"`
	ChunkIndex   int    `json:"chunk_index"`
	Text         string `json:"text"`
	DocumentUUID string `json:"document_uuid"`
	Filename     string `json:"filename"`
	FileType     string `json:"file_type"`
}

// ListChunksResponse is the paginated list of chunks for a document.
type ListChunksResponse struct {
	Chunks     []DocumentChunkResponse `json:"chunks"`
	Total      int                     `json:"total"`
	Page       int                     `json:"page"`
	Size       int                     `json:"size"`
	TotalPages int                     `json:"total_pages"`
}

// ListChunksParams holds query parameters for the chunk list endpoint.
type ListChunksParams struct {
	Page int
	// Size is the number of chunks per page (max 100, default 20).
	Size int
}

// ListDocumentsParams holds query parameters for the document list endpoint.
type ListDocumentsParams struct {
	// CollectionUUID filters documents by collection.
	// Required for TENANT_ADMIN/TENANT_USER; optional for SYSTEM_ADMIN.
	CollectionUUID string
	Page           int
	Size           int
}

// ─── Agent ────────────────────────────────────────────────────────────────────

// CreateAgentRequest is the body for creating an AI agent.
type CreateAgentRequest struct {
	// TenantUUID is required when the caller is SYSTEM_ADMIN; ignored for other roles.
	TenantUUID  *string `json:"tenant_uuid,omitempty"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Model       string  `json:"model"`
	Prompt      string  `json:"prompt"`
	// CollectionUUIDs enables RAG with one or more indexed collections.
	// The embedding model is resolved automatically from the first collection's documents.
	// All collections must use the same embedding model.
	CollectionUUIDs []string `json:"collection_uuids,omitempty"`
	// MaxContext accepted values: 10000, 15000, 20000 (default: 10000).
	MaxContext int `json:"max_context,omitempty"`
	// Temperature controls randomness: 0.0 (deterministic) – 0.7 (max without hallucination).
	Temperature *float64 `json:"temperature,omitempty"`
	McpEnabled  *bool    `json:"mcp_enabled,omitempty"`
	// McpIntegrationUUIDs links the agent to specific MCP server integrations.
	McpIntegrationUUIDs []string `json:"mcp_integration_uuids,omitempty"`
	// McpDisabledTools lists tool names (from the linked integrations) that this agent must not call.
	McpDisabledTools []string `json:"mcp_disabled_tools,omitempty"`
	// ApiToolsEnabled enables external API tools (HTTP) for this agent.
	ApiToolsEnabled *bool `json:"api_tools_enabled,omitempty"`
	// ApiToolUUIDs links the agent to specific external API tools.
	ApiToolUUIDs []string `json:"api_tool_uuids,omitempty"`
	// ThoughtsEnabled enables the agent's working memory ("brain"): the model can store,
	// recall, update and clear thoughts (e.g. an id returned by an API) within a conversation,
	// kept in Redis with a per-conversation TTL.
	ThoughtsEnabled *bool `json:"thoughts_enabled,omitempty"`
	// ApiArtifactsEnabled enables API Artifacts (pipelines of chained external API
	// tools) for this agent. When enabled, each active artifact becomes ONE tool
	// and the APIs that are pipeline nodes stop appearing as individual tools.
	ApiArtifactsEnabled *bool `json:"api_artifacts_enabled,omitempty"`
	// EfficiencyDecisionModel is the DECISION model used only to choose efficiency
	// tags after a transfer or conversation close (OpenRouter Decisions API).
	EfficiencyDecisionModel string `json:"efficiency_decision_model,omitempty"`
	// EfficiencyDecisionFallbackModel is tried when the primary tagging model is unavailable.
	EfficiencyDecisionFallbackModel string `json:"efficiency_decision_fallback_model,omitempty"`
	// GuardrailInputEnabled validates user messages before they reach the main model.
	GuardrailInputEnabled *bool `json:"guardrail_input_enabled,omitempty"`
	// GuardrailOutputEnabled validates replies and their consistency with executed actions.
	GuardrailOutputEnabled *bool `json:"guardrail_output_enabled,omitempty"`
	// Guardrail models and their per-modality fallbacks. Empty uses the server defaults.
	GuardrailTextModel          string `json:"guardrail_text_model,omitempty"`
	GuardrailTextFallbackModel  string `json:"guardrail_text_fallback_model,omitempty"`
	GuardrailImageModel         string `json:"guardrail_image_model,omitempty"`
	GuardrailImageFallbackModel string `json:"guardrail_image_fallback_model,omitempty"`
	GuardrailAudioModel         string `json:"guardrail_audio_model,omitempty"`
	GuardrailAudioFallbackModel string `json:"guardrail_audio_fallback_model,omitempty"`
	// Deprecated: use EfficiencyDecisionModel. Kept for one compatibility release.
	JudgeDecisionModel string `json:"judge_decision_model,omitempty"`
	// Deprecated: use EfficiencyDecisionFallbackModel.
	JudgeDecisionFallbackModel string `json:"judge_decision_fallback_model,omitempty"`
	AcceptFiles                *bool  `json:"accept_files,omitempty"`
	FileModel                  string `json:"file_model,omitempty"`
	// Per-content-type model overrides. Empty = fall back to Model (the main,
	// textual model). When an image/audio attachment arrives, the turn is routed
	// to the matching model; text-only turns use TextModel when set.
	TextModel  string `json:"text_model,omitempty"`
	ImageModel string `json:"image_model,omitempty"`
	AudioModel string `json:"audio_model,omitempty"`
	// Per-content-type fallback models. Empty = no fallback. Used when the
	// turn's model call fails or when the sanitizer blocks the response even
	// after the retry.
	TextFallbackModel  string `json:"text_fallback_model,omitempty"`
	ImageFallbackModel string `json:"image_fallback_model,omitempty"`
	AudioFallbackModel string `json:"audio_fallback_model,omitempty"`
	// QueueEnabled enables the message queue (debounce) on /dispatch: messages and
	// attachments arriving within the time window are buffered and sent to the AI
	// as ONE concatenated message (each message is still stored individually in the
	// conversation history). The window renews on each new message, capped by a
	// max total wait and a max message count so it never queues forever.
	QueueEnabled *bool `json:"queue_enabled,omitempty"`
	// QueueWindowSeconds is the queue debounce window in seconds. nil/<=0 = default 5s.
	QueueWindowSeconds *int `json:"queue_window_seconds,omitempty"`
	// TransferAgentUUIDs lists the agents this agent may transfer the conversation to.
	TransferAgentUUIDs []string `json:"transfer_agent_uuids,omitempty"`
	// StreamMode is the response delivery mode: "final" (default — one final
	// message; internal streaming generation) or "natural" (intermediate
	// messages committed at turn boundaries + final). The legacy "off" is no
	// longer usable: the API normalizes "off"/"" to "final" on write.
	StreamMode string `json:"stream_mode,omitempty"`
	// RuntimeVersion selects the runtime for new conversations. Defaults to v1.
	RuntimeVersion *string `json:"runtime_version,omitempty"`
	// FactualProtectionMode selects off (default), shadow or enforce for V2.
	FactualProtectionMode *string `json:"factual_protection_mode,omitempty"`
}

// UpdateAgentRequest is used for both full (PUT) and partial (PATCH) agent updates.
// For PATCH, set exactly one field; for PUT you may set multiple.
// CollectionUUIDs: nil = no change, []string{} = remove all, ["uuid1","uuid2"] = replace all.
type UpdateAgentRequest struct {
	Name            *string   `json:"name,omitempty"`
	Description     *string   `json:"description,omitempty"`
	Model           *string   `json:"model,omitempty"`
	Prompt          *string   `json:"prompt,omitempty"`
	CollectionUUIDs *[]string `json:"collection_uuids,omitempty"`
	MaxContext      *int      `json:"max_context,omitempty"`
	Temperature     *float64  `json:"temperature,omitempty"`
	Active          *bool     `json:"active,omitempty"`
	McpEnabled      *bool     `json:"mcp_enabled,omitempty"`
	// McpIntegrationUUIDs: nil = no change, []string{} = remove all, ["uuid1"] = replace all.
	McpIntegrationUUIDs *[]string `json:"mcp_integration_uuids,omitempty"`
	// McpDisabledTools: nil = no change, []string{} = re-enable all tools, ["tool1"] = replace all.
	McpDisabledTools *[]string `json:"mcp_disabled_tools,omitempty"`
	ApiToolsEnabled  *bool     `json:"api_tools_enabled,omitempty"`
	// ApiToolUUIDs: nil = no change, []string{} = remove all, ["uuid1"] = replace all.
	ApiToolUUIDs *[]string `json:"api_tool_uuids,omitempty"`
	// ThoughtsEnabled toggles the agent's working memory ("brain") backed by Redis.
	ThoughtsEnabled *bool `json:"thoughts_enabled,omitempty"`
	// ApiArtifactsEnabled toggles API Artifacts (pipelines of chained external API tools).
	ApiArtifactsEnabled *bool `json:"api_artifacts_enabled,omitempty"`
	// EfficiencyDecisionModel: nil = no change; "" = use the server default for tagging.
	EfficiencyDecisionModel *string `json:"efficiency_decision_model,omitempty"`
	// EfficiencyDecisionFallbackModel: nil = no change; "" = remove the tagging fallback.
	EfficiencyDecisionFallbackModel *string `json:"efficiency_decision_fallback_model,omitempty"`
	// Guardrail flags: nil = no change.
	GuardrailInputEnabled  *bool `json:"guardrail_input_enabled,omitempty"`
	GuardrailOutputEnabled *bool `json:"guardrail_output_enabled,omitempty"`
	// Guardrail models: nil = no change; "" = revert to the server default for that role.
	GuardrailTextModel          *string `json:"guardrail_text_model,omitempty"`
	GuardrailTextFallbackModel  *string `json:"guardrail_text_fallback_model,omitempty"`
	GuardrailImageModel         *string `json:"guardrail_image_model,omitempty"`
	GuardrailImageFallbackModel *string `json:"guardrail_image_fallback_model,omitempty"`
	GuardrailAudioModel         *string `json:"guardrail_audio_model,omitempty"`
	GuardrailAudioFallbackModel *string `json:"guardrail_audio_fallback_model,omitempty"`
	// Deprecated: use EfficiencyDecisionModel.
	JudgeDecisionModel *string `json:"judge_decision_model,omitempty"`
	// Deprecated: use EfficiencyDecisionFallbackModel.
	JudgeDecisionFallbackModel *string `json:"judge_decision_fallback_model,omitempty"`
	AcceptFiles                *bool   `json:"accept_files,omitempty"`
	FileModel                  *string `json:"file_model,omitempty"`
	// Per-content-type model overrides. nil = no change; "" = revert to Model.
	TextModel  *string `json:"text_model,omitempty"`
	ImageModel *string `json:"image_model,omitempty"`
	AudioModel *string `json:"audio_model,omitempty"`
	// Per-content-type fallback models. nil = no change; "" = remove fallback.
	TextFallbackModel  *string `json:"text_fallback_model,omitempty"`
	ImageFallbackModel *string `json:"image_fallback_model,omitempty"`
	AudioFallbackModel *string `json:"audio_fallback_model,omitempty"`
	// QueueEnabled toggles the message queue (debounce) on /dispatch. nil = no change.
	QueueEnabled *bool `json:"queue_enabled,omitempty"`
	// QueueWindowSeconds: nil = no change; <=0 = revert to the 5s default.
	QueueWindowSeconds *int `json:"queue_window_seconds,omitempty"`
	// TransferAgentUUIDs: nil = no change, []string{} = remove all, ["uuid1"] = replace all.
	TransferAgentUUIDs *[]string `json:"transfer_agent_uuids,omitempty"`
	// StreamMode: nil = no change; ""/"off" = normalized to "final" (the legacy
	// "off" is no longer usable). Values: "final" | "natural".
	StreamMode *string `json:"stream_mode,omitempty"`
	// RuntimeVersion selects the runtime for new conversations. Nil preserves the current setting.
	RuntimeVersion *string `json:"runtime_version,omitempty"`
	// FactualProtectionMode applies to V2 conversations. Nil preserves the current mode.
	FactualProtectionMode *string `json:"factual_protection_mode,omitempty"`
}

// DuplicateAgentRequest is the payload for AgentCase.Duplicate — only the name
// of the copy; everything else is inherited from the source agent.
type DuplicateAgentRequest struct {
	Name string `json:"name"`
}

// AgentResponse describes an AI agent.
type AgentResponse struct {
	UUID            string   `json:"uuid"`
	TenantUUID      string   `json:"tenant_uuid"`
	IsSystem        bool     `json:"is_system"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	Model           string   `json:"model"`
	Prompt          string   `json:"prompt"`
	CollectionUUIDs []string `json:"collection_uuids"`
	QueryEmbedModel string   `json:"query_embed_model,omitempty"`
	MaxContext      int      `json:"max_context"`
	Temperature     float64  `json:"temperature"`
	// TemperatureEnabled is read-only and computed server-side from the OpenRouter
	// catalog: false when the configured model does not accept temperature (the
	// configured value is then not sent in model calls). Ignored on create/update.
	TemperatureEnabled  bool     `json:"temperature_enabled"`
	Active              bool     `json:"active"`
	McpEnabled          bool     `json:"mcp_enabled"`
	McpIntegrationUUIDs []string `json:"mcp_integration_uuids"`
	McpDisabledTools    []string `json:"mcp_disabled_tools"`
	ApiToolsEnabled     bool     `json:"api_tools_enabled"`
	ApiToolUUIDs        []string `json:"api_tool_uuids"`
	ThoughtsEnabled     bool     `json:"thoughts_enabled"`
	ApiArtifactsEnabled bool     `json:"api_artifacts_enabled"`
	// Decision models are used only for efficiency tagging, never for guardrails or judges.
	EfficiencyDecisionModel         string   `json:"efficiency_decision_model"`
	EfficiencyDecisionFallbackModel string   `json:"efficiency_decision_fallback_model"`
	GuardrailInputEnabled           bool     `json:"guardrail_input_enabled"`
	GuardrailOutputEnabled          bool     `json:"guardrail_output_enabled"`
	GuardrailTextModel              string   `json:"guardrail_text_model,omitempty"`
	GuardrailTextFallbackModel      string   `json:"guardrail_text_fallback_model,omitempty"`
	GuardrailImageModel             string   `json:"guardrail_image_model,omitempty"`
	GuardrailImageFallbackModel     string   `json:"guardrail_image_fallback_model,omitempty"`
	GuardrailAudioModel             string   `json:"guardrail_audio_model,omitempty"`
	GuardrailAudioFallbackModel     string   `json:"guardrail_audio_fallback_model,omitempty"`
	ActivePromptUUID                string   `json:"active_prompt_uuid,omitempty"`
	AcceptFiles                     bool     `json:"accept_files"`
	FileModel                       string   `json:"file_model,omitempty"`
	TextModel                       string   `json:"text_model,omitempty"`
	ImageModel                      string   `json:"image_model,omitempty"`
	AudioModel                      string   `json:"audio_model,omitempty"`
	TextFallbackModel               string   `json:"text_fallback_model,omitempty"`
	ImageFallbackModel              string   `json:"image_fallback_model,omitempty"`
	AudioFallbackModel              string   `json:"audio_fallback_model,omitempty"`
	QueueEnabled                    bool     `json:"queue_enabled"`
	QueueWindowSeconds              int      `json:"queue_window_seconds"`
	TransferAgentUUIDs              []string `json:"transfer_agent_uuids"`
	// StreamMode: "off" | "final" | "natural" (see CreateAgentRequest).
	StreamMode            string `json:"stream_mode"`
	RuntimeVersion        string `json:"runtime_version"`
	FactualProtectionMode string `json:"factual_protection_mode,omitempty"`
	CreatedAt             string `json:"created_at"`
	UpdatedAt             string `json:"updated_at"`
}

// ListAgentsResponse is the paginated list of agents for a tenant.
type ListAgentsResponse struct {
	Agents []AgentResponse `json:"agents"`
	Page   int             `json:"page"`
	Size   int             `json:"size"`
}

// ─── API Artifact ─────────────────────────────────────────────────────────────

// ApiArtifactResponse describes an API Artifact: a per-agent pipeline of chained
// external API tools. The tenant draws a graph (nodes = the agent's API tools,
// connections = dependencies) with an executor prompt and a per-node prompt; in
// chat, each active artifact becomes ONE tool (artefato_<name>) run by an
// internal executor agent that caches every step's return in Redis per
// conversation. Requires the agent flag api_artifacts_enabled.
type ApiArtifactResponse struct {
	UUID        string `json:"uuid"`
	TenantUUID  string `json:"tenant_uuid"`
	AgentUUID   string `json:"agent_uuid"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Prompt instructs the internal executor agent on how to follow the flow.
	Prompt string `json:"prompt"`
	// FlowData is the graph JSON: {"nodes":[{id, api_tool_uuid, position: {x, y},
	// data:{label, prompt, when, mappings:[{param, from:{node_id, path}}]}}],
	// "connections":[{source, target}]}. "position" is builder-only (ignored by
	// execution); "when" is an optional plain-text execution condition — the
	// executor's planner only selects the step when it holds for the conversation.
	FlowData  json.RawMessage `json:"flow_data"`
	IsActive  bool            `json:"is_active"`
	NodeCount int             `json:"node_count"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// ApiArtifactListResponse lists the artifacts of an agent.
type ApiArtifactListResponse struct {
	Artifacts []ApiArtifactResponse `json:"artifacts"`
	Total     int                   `json:"total"`
}

// CreateApiArtifactRequest is the body for creating an API Artifact.
// Name must match ^[a-zA-Z0-9_-]{1,64}$ (it becomes the tool artefato_<name>).
// Every node's api_tool_uuid must reference an API tool linked to the agent and
// active; the graph must be acyclic and mappings may only read from ancestors.
type CreateApiArtifactRequest struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Prompt      string          `json:"prompt,omitempty"`
	FlowData    json.RawMessage `json:"flow_data"`
	// IsActive defaults to false — nothing activates on its own.
	IsActive *bool `json:"is_active,omitempty"`
}

// UpdateApiArtifactRequest patches an API Artifact; nil fields are unchanged.
type UpdateApiArtifactRequest struct {
	Name        *string          `json:"name,omitempty"`
	Description *string          `json:"description,omitempty"`
	Prompt      *string          `json:"prompt,omitempty"`
	FlowData    *json.RawMessage `json:"flow_data,omitempty"`
	IsActive    *bool            `json:"is_active,omitempty"`
}

// ArtifactCacheEntry is one cached step result of an artifact in a conversation
// (the executor's memory, kept in Redis with a 24h TTL renewed on access).
type ArtifactCacheEntry struct {
	ArtifactUUID string         `json:"artifact_uuid"`
	NodeID       string         `json:"node_id"`
	Label        string         `json:"label"`
	ToolName     string         `json:"tool_name"`
	Params       map[string]any `json:"params"`
	Response     string         `json:"response"`
	StatusCode   int            `json:"status_code"`
	CacheHits    int            `json:"cache_hits"`
	ExecutedAt   string         `json:"executed_at"`
}

// ArtifactRunEntry is one execution of an artifact in a conversation — the run
// journal the executor reads back as [PREVIOUS RUNS] to continue where it left
// off (last 8 runs per artifact, same Redis hash/TTL as the cache).
type ArtifactRunEntry struct {
	ArtifactUUID string `json:"artifact_uuid"`
	At           string `json:"at"`
	Objective    string `json:"objective,omitempty"`
	// Passos holds one "<label>=<status>" per step (executado|cache|pulado|erro).
	Passos []string `json:"passos"`
	// Error is the instructive error that stopped the pipeline (empty on success).
	Error string `json:"error,omitempty"`
}

// ArtifactCacheResponse lists the cached artifact steps of a conversation and
// the run journal (Runs, oldest first) of its artifacts.
type ArtifactCacheResponse struct {
	Entries []ArtifactCacheEntry `json:"entries"`
	Runs    []ArtifactRunEntry   `json:"runs"`
	Total   int                  `json:"total"`
}

// ChatAttachment carries a file/media to be analysed by an agent that accepts attachments.
type ChatAttachment struct {
	URL      string `json:"url"`
	Type     string `json:"type"` // "image", "audio", "document"
	MimeType string `json:"mime_type,omitempty"`
	FileName string `json:"file_name,omitempty"`
}

// ChatRequest is the body for sending a message to an AI agent.
type ChatRequest struct {
	AgentUUID string `json:"agent_uuid"`
	// Message is the user's text. It is OPTIONAL when Attachment is set: an image
	// or audio may arrive with no caption — in that case leave Message empty and
	// the agent processes the media alone. When the media HAS a caption, put the
	// real caption here (it is sent alongside the media). The backend requires
	// either a non-empty Message or an attachment the agent can process.
	Message string `json:"message"`
	// ConversationUUID continues an existing conversation; omit to start a new one.
	// It accepts two formats:
	//   - a conversation UUID returned by a previous Chat call: continues that conversation;
	//   - any client-defined identifier (e.g. "2024123ABCabc"): the backend generates a UUID
	//     on the first call and links that identifier to it (scoped by tenant + agent).
	//     Subsequent calls with the same identifier reuse the same conversation, and the
	//     same identifier from a different tenant resolves to a different conversation.
	ConversationUUID *string `json:"conversation_uuid,omitempty"`
	// Context carries free-text metadata from the calling system (e.g. PABX). Format is
	// implementation-defined — e.g. "tenant_uuid:x,protocol_uuid:y". When present, the agent
	// runtime injects this into MCP tool parameters.
	Context *string `json:"context,omitempty"`
	// Attachment carries a file or media URL for agents that accept attachments.
	// The Synapse downloads the file from this URL and processes it according to the type.
	Attachment *ChatAttachment `json:"attachment,omitempty"`
	// PermissionMode controls how the SYSTEM AGENT pipeline gates plan application
	// in this conversation: PermissionModeAlwaysAsk (default — every plan apply
	// requires explicit user authorization), PermissionModeAskWhenNeeded
	// (create-only plans apply automatically) or PermissionModeNeverAsk (every
	// finalized plan applies without asking). Sent on each message and persisted
	// per conversation by the backend. Ignored by regular (non-system) agents.
	PermissionMode string `json:"permission_mode,omitempty"`
	// SwarmMode tells the SYSTEM AGENT pipeline that the user enabled the swarm
	// mode for this conversation (SwarmModeOn; SwarmModeOff/empty is the default):
	// the agent is instructed to decompose the task and open a swarm via the
	// sistema_iniciar_swarm tool. Sent on each message and persisted per
	// conversation by the backend. Ignored by regular (non-system) agents.
	SwarmMode string `json:"swarm_mode,omitempty"`
}

// CancelChatRequest is the body for cancelling a queued or running chat job.
type CancelChatRequest struct {
	// JobID is the UUID of the chat job to cancel.
	JobID string `json:"job_id"`
}

// DispatchRequest is the body for the asynchronous, durable processing endpoint.
// It embeds ChatRequest (same fields) and adds the delivery data used when the
// final output is sent back through the PABX central MCP tool. The call returns
// immediately (202) with a job id; processing runs in a dedicated worker and
// survives restarts.
type DispatchRequest struct {
	ChatRequest
	// WebhookID is the CSA webhook used to deliver the final message on the PABX side.
	WebhookID string `json:"webhook_id,omitempty"`
	// Destino is the destination number (the PABX also resolves it from the protocol).
	Destino string `json:"destino,omitempty"`
	// TriggerFileID sends a PABX trigger file (gatilho) as part of the answer.
	TriggerFileID string `json:"trigger_file_id,omitempty"`
	// ExternalID is a client-defined correlation id.
	ExternalID string `json:"external_id,omitempty"`
}

// Dispatch status values returned in DispatchResponse.Status.
const (
	// DispatchStatusQueued: job aceito e enfileirado para processamento.
	DispatchStatusQueued = "queued"
	// DispatchStatusThrottled: descartado pelo anti-loop por conversa (rate/cooldown).
	// Não há JobID; nenhum processamento/LLM ocorreu.
	DispatchStatusThrottled = "throttled"
)

// DispatchResponse confirms the job was queued (HTTP 202). Status é "queued" no caso
// normal ou "throttled" quando o anti-loop por conversa descarta o dispatch (sem JobID).
type DispatchResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"` // "queued" ou "throttled"
}

// ChatReference is a document chunk retrieved from Qdrant and used in the RAG context.
type ChatReference struct {
	Filename   string  `json:"filename"`
	ChunkIndex int     `json:"chunk_index"`
	Score      float32 `json:"score"`
	ScorePct   float32 `json:"score_pct"`
	Text       string  `json:"text"`
}

// ChatRagInfo reports what happened during the semantic search step.
type ChatRagInfo struct {
	Enabled     bool   `json:"enabled"`
	ChunksFound int    `json:"chunks_found"`
	Error       string `json:"error,omitempty"`
}

// AgentTransferInfo describes an agent-to-agent transfer that happened during the
// chat turn: the conversation was handed over to another AI agent.
type AgentTransferInfo struct {
	// TargetAgentUUID is the UUID of the agent the conversation was transferred to.
	TargetAgentUUID string `json:"target_agent_uuid"`
	// TargetAgentName is the name of the agent the conversation was transferred to.
	TargetAgentName string `json:"target_agent_name"`
	// Summary is the handoff summary passed to the target agent.
	Summary string `json:"summary"`
}

// ChatResponse is the reply from the AI agent.
type ChatResponse struct {
	ConversationUUID string          `json:"conversation_uuid"`
	Message          string          `json:"message"`
	AgentName        string          `json:"agent_name,omitempty"` // nome vivo do agente que processou
	References       []ChatReference `json:"references"`
	Rag              ChatRagInfo     `json:"rag"`
	// Closed indica que o turno encerrou a conversa (ferramenta terminal: encerramento/
	// transferência). O worker de dispatch usa para aplicar cooldown anti-loop.
	Closed bool `json:"closed,omitempty"`
	// Transfer is set when the turn transferred the conversation to another AI agent.
	Transfer *AgentTransferInfo `json:"transfer,omitempty"`
	// Title is the AI-generated conversation title, present on the reply of the
	// turn in which it was generated. Today only system/builder agents (e.g. the
	// Builder Agent) produce it.
	Title string `json:"title,omitempty"`
	// Suggestions holds AI-generated suggestions for the user's next message,
	// present on the reply of the turn in which they were generated. Today only
	// system/builder agents (e.g. the Builder Agent) produce them.
	Suggestions []string `json:"suggestions,omitempty"`
}

// ConversationFocus describes what a system/builder agent is currently doing
// in the conversation. Today only system/builder agents (e.g. the Builder
// Agent) produce this field — regular agents leave it nil.
type ConversationFocus struct {
	// Action is the ongoing activity: "analisando" | "criando" | "modificando".
	Action string `json:"action"`
	// AgentName is the name of the agent currently working on the conversation.
	AgentName string `json:"agent_name"`
	// TargetAgentUUID is the UUID of the agent being created/modified, when
	// applicable.
	TargetAgentUUID string `json:"target_agent_uuid,omitempty"`
	// UpdatedAt is when the focus was last updated.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// ConversationResponse is a summary of a stored conversation (without full message content).
type ConversationResponse struct {
	UUID       string `json:"uuid"`
	TenantUUID string `json:"tenant_uuid"`
	AgentUUID  string `json:"agent_uuid"`
	// ExternalID is the client-defined identifier linked to this conversation, when the
	// conversation was started by passing an arbitrary identifier in ConversationUUID
	// instead of a UUID. Nil for conversations created/continued by UUID.
	ExternalID *string `json:"external_id,omitempty"`
	// Title is the AI-generated title of the conversation. Today only
	// system/builder agents (e.g. the Builder Agent) produce it; empty for
	// regular agents.
	Title string `json:"title,omitempty"`
	// Focus describes what a system/builder agent is currently doing in the
	// conversation. Nil unless a system/builder agent is at work.
	Focus *ConversationFocus `json:"focus,omitempty"`
	// MessageCount is the total number of messages (user + assistant turns).
	MessageCount int    `json:"message_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// ListConversationsResponse is the paginated list of conversation summaries.
type ListConversationsResponse struct {
	Conversations []ConversationResponse `json:"conversations"`
	Page          int                    `json:"page"`
	Size          int                    `json:"size"`
	Total         int64                  `json:"total"`
}

// ConversationDetail is a full conversation, including its messages — used to
// read or resume an existing conversation (e.g. the Builder Agent chat).
type ConversationDetail struct {
	UUID       string                `json:"uuid"`
	TenantUUID string                `json:"tenant_uuid"`
	AgentUUID  string                `json:"agent_uuid"`
	ExternalID *string               `json:"external_id,omitempty"`
	Messages   []ConversationMessage `json:"messages"`
	CreatedAt  string                `json:"created_at"`
	UpdatedAt  string                `json:"updated_at"`
}

// ConversationMessage is a single user/assistant turn of a conversation.
type ConversationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	// Kind is an optional classification metadata set by the server (e.g.
	// "swarm_consolidation" for the swarm's synthetic consolidation turn). It
	// never changes the message semantics for the model — display-only.
	Kind string `json:"kind,omitempty"`
}

// ListConversationsParams holds query parameters for the conversation list endpoint.
type ListConversationsParams struct {
	// AgentUUID filters conversations by a specific agent (optional).
	AgentUUID string
	// ExternalID filters by the client-provided external identifier (e.g. protocol number).
	ExternalID string
	Page       int
	Size       int
}

// ─── Agent Prompt ─────────────────────────────────────────────────────────────

// CreateAgentPromptRequest is the body for saving a new versioned prompt for an agent.
type CreateAgentPromptRequest struct {
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
}

// UpdateAgentPromptRequest is the body for updating name and/or content of a saved prompt.
type UpdateAgentPromptRequest struct {
	Name   *string `json:"name,omitempty"`
	Prompt *string `json:"prompt,omitempty"`
}

// AgentPromptResponse describes a versioned prompt saved for an agent.
type AgentPromptResponse struct {
	UUID       string `json:"uuid"`
	AgentUUID  string `json:"agent_uuid"`
	TenantUUID string `json:"tenant_uuid"`
	Name       string `json:"name"`
	Prompt     string `json:"prompt"`
	// IsActive reports whether this prompt is currently set as the agent's active prompt.
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListAgentPromptsResponse is the paginated list of saved prompts for an agent.
type ListAgentPromptsResponse struct {
	Prompts []AgentPromptResponse `json:"prompts"`
	Page    int                   `json:"page"`
	Size    int                   `json:"size"`
}

// AgentLogItem represents a single agent execution log entry.
type AgentLogItem struct {
	UUID                   string  `json:"uuid"`
	TenantUUID             string  `json:"tenant_uuid"`
	AgentUUID              string  `json:"agent_uuid"`
	AgentName              string  `json:"agent_name"`
	ConversationUUID       *string `json:"conversation_uuid,omitempty"`
	ConversationExternalID *string `json:"conversation_external_id,omitempty"`
	Level                  string  `json:"level"`
	Category               string  `json:"category"`
	Summary                string  `json:"summary"`
	Detail                 any     `json:"detail,omitempty"`
	// Reasoning is the model's extended-thinking text for a "chat" log entry,
	// when the model exposes it. Useful for analyzing why the agent answered or
	// acted a certain way. Also available inside Detail (key "reasoning").
	Reasoning        *string           `json:"reasoning,omitempty"`
	ToolName         *string           `json:"tool_name,omitempty"`
	ToolParams       any               `json:"tool_params,omitempty"`
	ToolSuccess      *bool             `json:"tool_success,omitempty"`
	ToolSummary      *string           `json:"tool_summary,omitempty"`
	ToolResult       string            `json:"tool_result,omitempty"`
	APIResponse      string            `json:"api_response,omitempty"`
	Rag              any               `json:"rag,omitempty"`
	DurationMs       *int              `json:"duration_ms,omitempty"`
	Model            *string           `json:"model,omitempty"`
	TokensUsed       int               `json:"tokens_used"`
	PromptTokens     int               `json:"prompt_tokens"`
	CompletionTokens int               `json:"completion_tokens"`
	EmbeddingTokens  int               `json:"embedding_tokens"`
	Tokens           *AgentEventTokens `json:"tokens,omitempty"`
	CreatedAt        string            `json:"created_at"`
}

// ListAgentLogsResponse is the paginated response for listing agent logs.
type ListAgentLogsResponse struct {
	Logs  []AgentLogItem `json:"logs"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	Total int64          `json:"total"`
}

// ListAgentLogsParams holds optional filters when listing agent logs.
type ListAgentLogsParams struct {
	ConversationUUID string
	ExternalID       string
	Page             int
	Size             int
}

// ListConsultasItem is one cached external API response of the conversation
// (the "API memory" that feeds the agent's [CONSULTAS RECENTES] section).
type ListConsultasItem struct {
	Tool       string         `json:"tool"`
	Params     map[string]any `json:"params,omitempty"`
	Response   string         `json:"response"`
	ObtainedAt string         `json:"obtained_at"`
}

// ListConsultasResponse is the conversation's API memory (last 24h).
type ListConsultasResponse struct {
	Consultas []ListConsultasItem `json:"consultas"`
	Total     int                 `json:"total"`
}

// AgentLogStats holds aggregated statistics for agent usage.
type AgentLogStats struct {
	AgentUUID             string              `json:"agent_uuid"`
	AgentName             string              `json:"agent_name"`
	TotalCalls            int64               `json:"total_calls"`
	TotalErrors           int64               `json:"total_errors"`
	TotalTokens           int64               `json:"total_tokens"`
	TotalPromptTokens     int64               `json:"total_prompt_tokens"`
	TotalCompletionTokens int64               `json:"total_completion_tokens"`
	TotalEmbeddingTokens  int64               `json:"total_embedding_tokens"`
	AvgDurationMs         float64             `json:"avg_duration_ms"`
	ByModel               []AgentLogModelStat `json:"by_model"`
	ByConversation        []AgentLogConvStat  `json:"by_conversation"`
}

// AgentLogModelStat holds per-model usage statistics.
type AgentLogModelStat struct {
	Model               string  `json:"model"`
	Calls               int64   `json:"calls"`
	TotalTokens         int64   `json:"total_tokens"`
	AvgDurationMs       float64 `json:"avg_duration_ms"`
	AvgPromptTokens     float64 `json:"avg_prompt_tokens"`
	AvgCompletionTokens float64 `json:"avg_completion_tokens"`
	AvgEmbeddingTokens  float64 `json:"avg_embedding_tokens"`
}

// AgentLogConvStat holds per-conversation token usage.
type AgentLogConvStat struct {
	ConversationUUID       *string `json:"conversation_uuid,omitempty"`
	ConversationExternalID *string `json:"conversation_external_id,omitempty"`
	Calls                  int64   `json:"calls"`
	TotalTokens            int64   `json:"total_tokens"`
}

// ─── OpenRouter Workspace ───────────────────────────────────────────────────

type WorkspaceCredits struct {
	TotalCredits float64 `json:"total_credits"`
	TotalUsage   float64 `json:"total_usage"`
}

type ActivityItem struct {
	Date               string  `json:"date"`
	Model              string  `json:"model"`
	ProviderName       string  `json:"provider_name"`
	Usage              float64 `json:"usage"`
	Requests           int     `json:"requests"`
	PromptTokens       int     `json:"prompt_tokens"`
	CompletionTokens   int     `json:"completion_tokens"`
	ReasoningTokens    int     `json:"reasoning_tokens"`
	ByokUsageInference float64 `json:"byok_usage_inference"`
}

type KeyInfo struct {
	Label          string  `json:"label"`
	Limit          float64 `json:"limit"`
	LimitRemaining float64 `json:"limit_remaining"`
	Usage          float64 `json:"usage"`
	IsFreeTier     bool    `json:"is_free_tier"`
}

// ─── MCP Integration ──────────────────────────────────────────────────────────

// CreateMcpIntegrationRequest is the body for registering a new MCP server integration.
type CreateMcpIntegrationRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	BaseURL     string `json:"base_url"`
	Token       string `json:"token"`
	// ApiIP is the internal IP to reach the MCP server (optional). When set,
	// the Synapse MCP client connects via this IP and derives the Host header
	// from BaseURL.
	ApiIP string `json:"api_ip,omitempty"`
}

type UpdateMcpIntegrationRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	BaseURL     *string `json:"base_url,omitempty"`
	Token       *string `json:"token,omitempty"`
	ApiIP       *string `json:"api_ip,omitempty"`
}

// ToggleMcpIntegrationRequest is the body for activating or deactivating an MCP integration.
type ToggleMcpIntegrationRequest struct {
	IsActive bool `json:"is_active"`
}

type McpIntegrationResponse struct {
	UUID        string `json:"uuid"`
	TenantUUID  string `json:"tenant_uuid"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BaseURL     string `json:"base_url"`
	ApiIP       string `json:"api_ip,omitempty"`
	IsActive    bool   `json:"is_active"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// McpIntegrationListResponse is the list of MCP integrations for a tenant.
type McpIntegrationListResponse struct {
	Items []McpIntegrationResponse `json:"integrations"`
	Total int                      `json:"total"`
}

// McpToolParameter describes one parameter of a tool exposed by an MCP integration.
type McpToolParameter struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Required    bool     `json:"required"`
	Enum        []string `json:"enum,omitempty"`
}

// McpToolDefinition describes a tool exposed by an MCP integration's remote server.
type McpToolDefinition struct {
	Name        string             `json:"name"`
	DisplayName string             `json:"display_name"`
	Description string             `json:"description"`
	Parameters  []McpToolParameter `json:"parameters"`
}

// McpToolsListResponse is the response of listing the tools exposed by an MCP integration.
type McpToolsListResponse struct {
	Tools []McpToolDefinition `json:"tools"`
}

// ─── External API tools ───────────────────────────────────────────────────────

// ExternalApiParamDef describes one input the AI fills when calling an external API
// tool. It becomes a property of the tool's JSON Schema and is interpolated as
// {{name}} into the URL/headers/body according to Location.
//
// A param with Type "file" is exposed to the LLM as a plain string (a file URL)
// in the function-calling schema; the executor downloads that URL and attaches
// it as binary in the multipart body (data:...;base64,... values are also
// accepted). Location "form" marks a text field of a multipart/form_urlencoded
// body and Location "file" marks its file field.
type ExternalApiParamDef struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // string|number|integer|boolean|array|object|file
	Description string   `json:"description"`
	Required    bool     `json:"required"`
	Location    string   `json:"location"` // query|path|header|body|form|file
	Enum        []string `json:"enum,omitempty"`
}

// CreateExternalApiRequest is the body for registering a new external API tool.
type CreateExternalApiRequest struct {
	// TenantUUID is required for SYSTEM_ADMIN; omit for TENANT_ADMIN (uses JWT tenant).
	TenantUUID *string `json:"tenant_uuid,omitempty"`
	Name       string  `json:"name"`
	// Description is an internal, human-facing label.
	Description string `json:"description,omitempty"`
	// UsagePrompt is the description the AI reads to decide when to call this tool.
	UsagePrompt string `json:"usage_prompt"`
	// Method is the HTTP method (GET, POST, PUT, PATCH, DELETE).
	Method string `json:"method"`
	// URL may contain {{param}} placeholders (e.g. ".../orders/{{order_id}}").
	URL string `json:"url"`
	// Headers values may contain {{param}} placeholders. May carry secrets.
	Headers map[string]string `json:"headers,omitempty"`
	// BodyTemplate is a JSON body with {{param}} placeholders (POST/PUT/PATCH).
	BodyTemplate string `json:"body_template,omitempty"`
	// BodyType selects how the executor builds the request body:
	// none|json|multipart|form_urlencoded|raw. Empty = json (backwards compatible).
	BodyType   string                `json:"body_type,omitempty"`
	Parameters []ExternalApiParamDef `json:"parameters,omitempty"`
	// EmbedModel condenses large responses via ephemeral RAG. Empty = no condensing.
	EmbedModel string `json:"embed_model,omitempty"`
	// EmbedThreshold is the char count above which the response is condensed (0 = default 8000).
	EmbedThreshold int `json:"embed_threshold,omitempty"`
	TimeoutSecs    int `json:"timeout_secs,omitempty"`
	// OperationContract carries the optional operation semantics and public evidence projection.
	OperationContract json.RawMessage `json:"operation_contract,omitempty" swaggertype:"object"`
}

// UpdateExternalApiRequest is the body for partially updating an external API tool.
type UpdateExternalApiRequest struct {
	Name           *string                `json:"name,omitempty"`
	Description    *string                `json:"description,omitempty"`
	UsagePrompt    *string                `json:"usage_prompt,omitempty"`
	Method         *string                `json:"method,omitempty"`
	URL            *string                `json:"url,omitempty"`
	Headers        *map[string]string     `json:"headers,omitempty"`
	BodyTemplate   *string                `json:"body_template,omitempty"`
	BodyType       *string                `json:"body_type,omitempty"`
	Parameters     *[]ExternalApiParamDef `json:"parameters,omitempty"`
	EmbedModel     *string                `json:"embed_model,omitempty"`
	EmbedThreshold *int                   `json:"embed_threshold,omitempty"`
	TimeoutSecs    *int                   `json:"timeout_secs,omitempty"`
	IsActive       *bool                  `json:"is_active,omitempty"`
	// OperationContract carries the optional operation semantics and public evidence projection.
	OperationContract json.RawMessage `json:"operation_contract,omitempty" swaggertype:"object"`
}

// ExternalApiResponse describes a registered external API tool.
type ExternalApiResponse struct {
	UUID         string            `json:"uuid"`
	TenantUUID   string            `json:"tenant_uuid"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	UsagePrompt  string            `json:"usage_prompt"`
	Method       string            `json:"method"`
	URL          string            `json:"url"`
	Headers      map[string]string `json:"headers"`
	BodyTemplate string            `json:"body_template"`
	// BodyType is the request body mode: none|json|multipart|form_urlencoded|raw.
	BodyType       string                `json:"body_type"`
	Parameters     []ExternalApiParamDef `json:"parameters"`
	EmbedModel     string                `json:"embed_model"`
	EmbedThreshold int                   `json:"embed_threshold"`
	TimeoutSecs    int                   `json:"timeout_secs"`
	IsActive       bool                  `json:"is_active"`
	CreatedAt      string                `json:"created_at"`
	UpdatedAt      string                `json:"updated_at"`
	// OperationContract carries the optional operation semantics and public evidence projection.
	OperationContract json.RawMessage `json:"operation_contract,omitempty" swaggertype:"object"`
}

// ExternalApiListResponse is the list of external API tools for a tenant.
type ExternalApiListResponse struct {
	Items []ExternalApiResponse `json:"api_tools"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
	Total int                   `json:"total"`
}

// ─── Thought (Working Memory) ──────────────────────────────────────────────────

// ThoughtItem represents a single thought stored in the agent's working memory
// (Redis-backed, per conversation). Thoughts are created by the model using tools
// like armazenar_pensamento and retrieved via buscas.
type ThoughtItem struct {
	ID        string `json:"id"`
	Label     string `json:"label,omitempty"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ThoughtSearchParams holds query parameters for searching thoughts in a conversation.
// ConversationUUID or ExternalID is required; when ExternalID is set, the search hits the
// memory shared by all agents that handled that attendance (thoughts are scoped by
// external_id when the conversation has one). Query filters by keyword (case-insensitive,
// content+label).
type ThoughtSearchParams struct {
	ConversationUUID string
	ExternalID       string
	Query            string
}

// ThoughtSearchResponse is the response from the thoughts search endpoint.
type ThoughtSearchResponse struct {
	Thoughts []ThoughtItem `json:"thoughts"`
	Total    int           `json:"total"`
}

// ─── Dispatch Queue ───────────────────────────────────────────────────────────

// QueueActiveConsumer represents an active consumer of a Redis Stream group.
type QueueActiveConsumer struct {
	Name         string `json:"name"`
	PendingCount int64  `json:"pending_count"`
	IdleMs       int64  `json:"idle_ms"`
}

// QueueSummary describes the state of a stream and its consumer group.
type QueueSummary struct {
	Stream       string                `json:"stream"`
	Group        string                `json:"group"`
	TotalPending int64                 `json:"total_pending"`
	Consumers    []QueueActiveConsumer `json:"consumers,omitempty"`
}

// QueueStatsResponse aggregates metrics from both dispatch streams.
type QueueStatsResponse struct {
	Jobs    QueueSummary `json:"jobs"`
	Outputs QueueSummary `json:"outputs"`
}

// QueuedJob is a job in the dispatch queue (pending or processing).
type QueuedJob struct {
	RedisID    string `json:"redis_id"`
	JobID      string `json:"job_id"`
	TenantUUID string `json:"tenant_uuid,omitempty"`
	AgentUUID  string `json:"agent_uuid,omitempty"`
	Destino    string `json:"destino,omitempty"`
	Message    string `json:"message,omitempty"`
	ExternalID string `json:"external_id,omitempty"`
	EnqueuedAt string `json:"enqueued_at"`
	Status     string `json:"status"`
	Consumer   string `json:"consumer,omitempty"`
	RetryCount int64  `json:"retry_count"`
	IdleMs     int64  `json:"idle_ms,omitempty"`
	LastError  string `json:"last_error,omitempty"`
	RawPayload string `json:"raw,omitempty"`
}

// PagedJobs contains a paginated list of jobs plus the stream total and a cursor
// for the next page (opaque Redis stream ID).
type PagedJobs struct {
	Total      int64       `json:"total"`
	Items      []QueuedJob `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
}

// ListQueuedJobsParams holds the optional filters and cursor for listing jobs.
type ListQueuedJobsParams struct {
	TenantUUID string
	Cursor     string
	Count      int64
}

// ─── Swarm (System Agent) ─────────────────────────────────────────────────────

// SwarmStatus is the lifecycle status of a swarm or of one of its tasks.
type SwarmStatus string

// Swarm/task lifecycle statuses. A task goes queued → running → done|failed;
// pause/resume and stop can interrupt it, and the watchdog marks stalled tasks
// (running without progress) that are later finished as failed.
const (
	// SwarmStatusQueued: task accepted and waiting for a dispatch worker slot.
	SwarmStatusQueued SwarmStatus = "queued"
	// SwarmStatusRunning: task being executed by a subagent right now.
	SwarmStatusRunning SwarmStatus = "running"
	// SwarmStatusDone: task finished with a report.
	SwarmStatusDone SwarmStatus = "done"
	// SwarmStatusFailed: task finished with an error (see SwarmTask.Error).
	SwarmStatusFailed SwarmStatus = "failed"
	// SwarmStatusPaused: swarm paused by the user — running tasks were cancelled
	// (no token spend) and queued tasks wait for a resume.
	SwarmStatusPaused SwarmStatus = "paused"
	// SwarmStatusStopped: swarm stopped by the user — every child job was
	// cancelled and the consolidation runs with whatever reports exist.
	SwarmStatusStopped SwarmStatus = "stopped"
	// SwarmStatusStalled: task running without progress past the stall threshold,
	// flagged by the watchdog; finished as failed if the stall persists.
	SwarmStatusStalled SwarmStatus = "stalled"
	// SwarmStatusExpired: swarm without any transition past the watchdog's zombie
	// threshold — it is closed and releases the conversation's swarm slot.
	SwarmStatusExpired SwarmStatus = "expired"
)

// Permission modes of a system-agent conversation (ChatRequest.PermissionMode).
const (
	// PermissionModeAlwaysAsk is the default: every plan apply requires explicit
	// user authorization.
	PermissionModeAlwaysAsk = "always_ask"
	// PermissionModeAskWhenNeeded auto-applies create-only plans; plans with
	// updates/deletes still require explicit authorization.
	PermissionModeAskWhenNeeded = "ask_when_needed"
	// PermissionModeNeverAsk auto-applies every finalized plan without asking
	// (the "yolo" mode). Every auto-apply is audited in the agent logs.
	PermissionModeNeverAsk = "never_ask"
)

// Swarm modes of a system-agent conversation (ChatRequest.SwarmMode).
const (
	// SwarmModeOn instructs the system agent to decompose the task and open a swarm.
	SwarmModeOn = "on"
	// SwarmModeOff is the default: the agent decides on its own whether to open a swarm.
	SwarmModeOff = "off"
)

// SwarmTask is one ephemeral subagent task of a swarm: it runs with zeroed
// conversation history (base system prompt + task prompt only) and cannot
// write — plan/apply tools are blocked in the subagent role.
type SwarmTask struct {
	TaskID string `json:"task_id"`
	Title  string `json:"title"`
	// Role is the subagent role requested by the orchestrator (e.g. "deep" runs
	// the full model on critical subtasks; empty uses the economic tier of the
	// Builder's model).
	Role string `json:"role,omitempty"`
	// Model is the LLM effectively assigned to the subagent.
	Model  string      `json:"model,omitempty"`
	Status SwarmStatus `json:"status"`
	// Activity is a short note of the subagent's CURRENT action (e.g.
	// "executando sistema_listar_agentes"), refreshed on every subagent step
	// and cleared when the task finishes — it powers the live activity line of
	// the swarm panel.
	Activity string `json:"activity,omitempty"`
	// JobID is the dispatch job executing this task (correlates with agent_logs).
	JobID string `json:"job_id,omitempty"`
	// Report is the subagent's final report, aggregated into the consolidation
	// turn of the main conversation.
	Report     string `json:"report,omitempty"`
	QueuedAt   string `json:"queued_at,omitempty"`
	StartedAt  string `json:"started_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`
	// LastProgressAt is the task's liveness signal, refreshed on every subagent
	// tool call; the watchdog uses it to detect stalled tasks.
	LastProgressAt string `json:"last_progress_at,omitempty"`
	// Error holds the instructive error (and the partial report) of a failed
	// task — the post-mortem without digging through logs.
	Error string `json:"error,omitempty"`
}

// SwarmHistoryEntry is one entry of the swarm's transition timeline (ring
// buffer, max 50, kept inside the swarm state): every status change
// (queued→running→done…), pause, resume, stop and watchdog action, with a
// timestamp. TaskID is empty on swarm-level entries.
type SwarmHistoryEntry struct {
	Ts     string      `json:"ts"`
	TaskID string      `json:"task_id,omitempty"`
	From   SwarmStatus `json:"from,omitempty"`
	To     SwarmStatus `json:"to"`
	Detail string      `json:"detail,omitempty"`
}

// SwarmCounters aggregates the swarm's progress by task status.
type SwarmCounters struct {
	Total   int `json:"total"`
	Queued  int `json:"queued"`
	Running int `json:"running"`
	Done    int `json:"done"`
	Failed  int `json:"failed"`
	Paused  int `json:"paused"`
	Stopped int `json:"stopped"`
}

// SwarmState is the full state of a swarm of the Builder system agent, stored
// server-side in Redis (24h TTL renewed on access). There is at most one
// active swarm per conversation. GetSwarm returns it; History is the audit
// trail and powers the tracking timeline.
type SwarmState struct {
	SwarmID          string `json:"swarm_id"`
	ConversationUUID string `json:"conversation_uuid"`
	// ParentJobID is the dispatch job of the orchestrator turn that opened the swarm.
	ParentJobID string      `json:"parent_job_id,omitempty"`
	Status      SwarmStatus `json:"status"`
	// PermissionMode is the conversation's permission mode in effect when the
	// swarm was opened (see the PermissionMode* constants).
	PermissionMode string              `json:"permission_mode,omitempty"`
	Tasks          []SwarmTask         `json:"tasks"`
	History        []SwarmHistoryEntry `json:"history,omitempty"`
	Counters       SwarmCounters       `json:"counters"`
}

// SwarmEventPayload is the payload of the AgentEvent events with category
// EventCategorySwarm (see monitor.go), exposed in the typed AgentEvent.Swarm
// field and mirrored in Detail for legacy consumers: one event per task
// transition (queued/running/done/failed/paused/stopped/stalled), feeding the
// live swarm cards on the frontend. TaskID/Title/Role/Model describe the
// task; swarm-level events (pause/resume/stop of the whole swarm) omit
// TaskID.
type SwarmEventPayload struct {
	SwarmID string      `json:"swarm_id"`
	TaskID  string      `json:"task_id,omitempty"`
	Title   string      `json:"title,omitempty"`
	Role    string      `json:"role,omitempty"`
	Model   string      `json:"model,omitempty"`
	Status  SwarmStatus `json:"status"`
	// Activity is a short note of the subagent's CURRENT action (e.g.
	// "executando sistema_listar_agentes") on live task events — the same note
	// exposed per task in SwarmTask.Activity.
	Activity         string `json:"activity,omitempty"`
	Progress         int    `json:"progress,omitempty"`
	Error            string `json:"error,omitempty"`
	ConversationUUID string `json:"conversation_uuid,omitempty"`
	TenantUUID       string `json:"tenant_uuid,omitempty"`
}

// SwarmTraceEntry is one entry of a subagent task's execution trace: Kind
// classifies the entry (e.g. tool call, LLM delta), Delta carries the content
// fragment and Ts the timestamp.
type SwarmTraceEntry struct {
	Kind  string `json:"kind"`
	Delta string `json:"delta"`
	Ts    string `json:"ts"`
}

// SwarmTrace is the execution trace of one swarm task's subagent, persisted
// server-side in Redis for 24h: the ordered entries the subagent produced
// while working on the task, for post-mortem inspection and for rehydrating
// the task's live view after a page reload.
type SwarmTrace struct {
	SwarmID   string            `json:"swarm_id"`
	TaskID    string            `json:"task_id"`
	Entries   []SwarmTraceEntry `json:"entries"`
	UpdatedAt string            `json:"updated_at"`
}

// ─── Efficiency Classification ────────────────────────────────────────────────

// EfficiencyClassification é uma classificação de eficiência personalizada de um
// agente: rótulo aplicado ao final do atendimento (ex.: "resolvido", "sem
// resposta") com a ação automática associada.
type EfficiencyClassification struct {
	UUID        string `json:"uuid"`
	AgentUUID   string `json:"agent_uuid"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	// Action é a ação automática disparada ao aplicar a classificação:
	// "transfer" | "close".
	Action    string `json:"action"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// CreateEfficiencyClassificationRequest is the body for creating an efficiency
// classification of an agent.
type CreateEfficiencyClassificationRequest struct {
	Slug        string `json:"slug"`
	Description string `json:"description"`
	// Action: "transfer" | "close".
	Action   string `json:"action"`
	IsActive bool   `json:"is_active"`
}

// UpdateEfficiencyClassificationRequest is the body for updating an efficiency
// classification (o slug é imutável).
type UpdateEfficiencyClassificationRequest struct {
	Description string `json:"description"`
	// Action: "transfer" | "close".
	Action   string `json:"action"`
	IsActive bool   `json:"is_active"`
}

// EfficiencyClassificationListResponse is the list of efficiency classifications
// of an agent.
type EfficiencyClassificationListResponse struct {
	Items []EfficiencyClassification `json:"classifications"`
	Total int                        `json:"total"`
}
