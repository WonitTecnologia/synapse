package synapse

import (
	"context"
	"fmt"
)

// ─── Interface ────────────────────────────────────────────────────────────────

// ModelPresetCase manages AI model presets: the main and fallback models for
// text, image and audio that an agent uses. With a SYSTEM_ADMIN token it manages
// the global presets; with a tenant token it lists the global ones and manages
// those of the tenant.
type ModelPresetCase interface {
	List(ctx context.Context) (*ListModelPresetsResponse, error)
	Get(ctx context.Context, presetUUID string) (*ModelPreset, error)
	// Create checks every model against OpenRouter: it must accept the input
	// (text, image or audio) and support tools. An invalid one answers 400 with
	// the field in APIError.Causes; OpenRouter unavailable answers 503.
	Create(ctx context.Context, req ModelPresetRequest) (*ModelPreset, error)
	// Update replaces the preset and, in the same transaction, the models of every
	// agent that uses it. For a global preset that means agents of all tenants.
	Update(ctx context.Context, presetUUID string, req ModelPresetRequest) (*ModelPreset, error)
	// Delete answers 409 while there are agents using the preset; AsAPIError gives
	// them in APIError.Agents.
	Delete(ctx context.Context, presetUUID string) error
}

// ─── Types ────────────────────────────────────────────────────────────────────

// ModelPresetRequest is the body for creating or replacing a preset. Model ids go
// without the speed suffix: speed is chosen per agent (ModelSpeed).
type ModelPresetRequest struct {
	Name               string `json:"name"`
	Description        string `json:"description"`
	Model              string `json:"model"`
	FallbackModel      string `json:"fallback_model"`
	ImageModel         string `json:"image_model"`
	ImageFallbackModel string `json:"image_fallback_model"`
	AudioModel         string `json:"audio_model"`
	AudioFallbackModel string `json:"audio_fallback_model"`
	// Global presets only; nil keeps the current value. Exactly one preset is
	// recommended: marking another one replaces it.
	Position    *int  `json:"position,omitempty"`
	Recommended *bool `json:"recommended,omitempty"`
	Active      *bool `json:"active,omitempty"`
}

// ModelPresetAgent identifies an agent that uses a preset.
type ModelPresetAgent struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// ModelPresetUsage tells who uses a preset. Agents lists only the caller's tenant
// agents; SYSTEM_ADMIN receives just the counts.
type ModelPresetUsage struct {
	AgentsCount  int                `json:"agents_count"`
	TenantsCount int                `json:"tenants_count"`
	Agents       []ModelPresetAgent `json:"agents"`
}

// ModelPreset describes a preset.
type ModelPreset struct {
	UUID               string `json:"uuid"`
	Global             bool   `json:"global"`
	Slug               string `json:"slug,omitempty"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	Model              string `json:"model"`
	FallbackModel      string `json:"fallback_model"`
	ImageModel         string `json:"image_model"`
	ImageFallbackModel string `json:"image_fallback_model"`
	AudioModel         string `json:"audio_model"`
	AudioFallbackModel string `json:"audio_fallback_model"`
	// Modalities holds, per model id, the inputs OpenRouter reports.
	Modalities  map[string][]string `json:"modalities"`
	Position    int                 `json:"position"`
	Recommended bool                `json:"recommended"`
	Active      bool                `json:"active"`
	ModelPresetUsage
	// UnavailableModels lists models of the preset no longer in the OpenRouter catalog.
	UnavailableModels []string `json:"unavailable_models"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
}

// ListModelPresetsResponse lists global presets first, then the tenant's.
type ListModelPresetsResponse struct {
	Presets []ModelPreset `json:"presets"`
}

// ─── Implementation ───────────────────────────────────────────────────────────

type modelPresetClient struct {
	http *httpClient
}

func newModelPresetClient(hc *httpClient) ModelPresetCase {
	return &modelPresetClient{http: hc}
}

func (m *modelPresetClient) List(ctx context.Context) (*ListModelPresetsResponse, error) {
	var out ListModelPresetsResponse
	if err := m.http.get(ctx, pathModelPreset, nil, &out); err != nil {
		return nil, fmt.Errorf("synapse/modelpreset.List: %w", err)
	}
	return &out, nil
}

func (m *modelPresetClient) Get(ctx context.Context, presetUUID string) (*ModelPreset, error) {
	var out ModelPreset
	if err := m.http.get(ctx, pathModelPreset+"/"+presetUUID, nil, &out); err != nil {
		return nil, fmt.Errorf("synapse/modelpreset.Get: %w", err)
	}
	return &out, nil
}

func (m *modelPresetClient) Create(ctx context.Context, req ModelPresetRequest) (*ModelPreset, error) {
	var out ModelPreset
	if err := m.http.post(ctx, pathModelPreset, req, &out); err != nil {
		return nil, fmt.Errorf("synapse/modelpreset.Create: %w", err)
	}
	return &out, nil
}

func (m *modelPresetClient) Update(ctx context.Context, presetUUID string, req ModelPresetRequest) (*ModelPreset, error) {
	var out ModelPreset
	if err := m.http.put(ctx, pathModelPreset+"/"+presetUUID, req, &out); err != nil {
		return nil, fmt.Errorf("synapse/modelpreset.Update: %w", err)
	}
	return &out, nil
}

func (m *modelPresetClient) Delete(ctx context.Context, presetUUID string) error {
	if err := m.http.delete(ctx, pathModelPreset+"/"+presetUUID, nil); err != nil {
		return fmt.Errorf("synapse/modelpreset.Delete: %w", err)
	}
	return nil
}
