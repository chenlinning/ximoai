package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestBuildModelPlazaMetadataReturnsCompactPublicContract(t *testing.T) {
	details := buildModelPlazaMetadata(modelMetadataResolutionInput{
		Platform:     service.PlatformOpenAI,
		Kind:         "",
		Protocol:     "openai_compatible",
		Model:        "custom-model",
		Capabilities: []string{"responses"},
		BillingModes: []string{string(service.BillingModeToken)},
	}, nil, false)

	require.Equal(t, "Other", details.Brand)
	require.Equal(t, []string{modelTypeConversation}, details.Types)
	require.Equal(t, []string{"sync", "stream"}, details.InvocationModes)
	require.Nil(t, details.Editor)
}

func TestModelPlazaPerRequestImageAliasesUseMappedTarget(t *testing.T) {
	platform, ok := ximoAIModelPlazaPlatformFor(service.PlatformOpenAI)
	require.True(t, ok)
	input := modelMetadataResolutionInput{
		Platform: service.PlatformOpenAI, Model: "custom-img", RecognitionModel: "gpt-image-2.6-flare",
		Capabilities: platform.Capabilities, BillingModes: []string{string(service.BillingModePerRequest)},
	}
	image := buildModelPlazaMetadata(input, nil, false)
	require.Equal(t, []string{modelTypeImage}, image.Types)
	require.ElementsMatch(t, []string{modelInvocationSync, modelInvocationAsync}, image.InvocationModes)

	input.Model, input.RecognitionModel = "gpt-image-fake", "custom-text"
	require.Equal(t, []string{modelTypeConversation}, buildModelPlazaMetadata(input, nil, false).Types)
}

func TestAutomaticMetadataUsesActualUpstreamModelForFixedPlatform(t *testing.T) {
	details := buildModelPlazaMetadata(modelMetadataResolutionInput{
		Platform:         service.PlatformOpenAI,
		Protocol:         "openai_compatible",
		Model:            "ximo-gpt",
		RecognitionModel: "gpt-5",
	}, nil, false)

	require.Equal(t, "OpenAI", details.Brand)
	require.Equal(t, []string{modelTypeConversation}, details.Types)
	require.ElementsMatch(t, []string{modelInvocationSync, modelInvocationStream}, details.InvocationModes)
	require.Equal(t, []string{"none", "low", "medium", "high", "xhigh", "max"}, details.ReasoningLevels)
	require.False(t, details.ThinkingSupported)
}

func TestAutomaticClaude52MetadataUsesMappedUpstreamModel(t *testing.T) {
	details := buildModelPlazaMetadata(modelMetadataResolutionInput{
		Platform:         service.PlatformAnthropic,
		Protocol:         "anthropic",
		Model:            "ximo-claude",
		RecognitionModel: "claude-fable-5-2",
	}, nil, false)

	require.Equal(t, "Anthropic", details.Brand)
	require.Equal(t, []string{"low", "medium", "high", "xhigh", "max"}, details.ReasoningLevels)
	require.False(t, details.ThinkingSupported)
	model := ximoAIUserSupportedModel{Name: "ximo-claude", Platform: service.PlatformAnthropic, recognitionName: "claude-fable-5-2"}
	raw, err := json.Marshal(model)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "claude-fable-5-2")
}

func TestGPT62And63ModelPlazaPreservesAliasAndAdministratorOverride(t *testing.T) {
	for _, upstreamModel := range []string{"gpt-6.2-sol", "gpt-6.2-astra", "gpt-6.3-astra", "gpt-6.3-astra-2026-12-11"} {
		input := modelMetadataResolutionInput{
			Platform: service.PlatformOpenAI, Model: "public-model",
			RecognitionModel: upstreamModel, Protocol: "openai",
		}
		levels := []string{"high"}
		override := &service.ModelMetadataOverride{ReasoningLevels: &levels}
		details := buildModelPlazaMetadata(input, override, true)
		require.Equal(t, []string{"low", "medium", "high", "xhigh", "max"}, details.Editor.Automatic.ReasoningLevels)
		require.Equal(t, levels, details.ReasoningLevels)
		require.False(t, details.ThinkingSupported)

		public := buildModelPlazaMetadata(input, override, false)
		require.Nil(t, public.Editor)
		raw, err := json.Marshal(ximoAIUserSupportedModel{
			Name: input.Model, Platform: input.Platform, Brand: public.Brand,
			Types: public.Types, InvocationModes: public.InvocationModes,
			ReasoningLevels: public.ReasoningLevels, recognitionName: upstreamModel,
		})
		require.NoError(t, err)
		require.Contains(t, string(raw), `"name":"public-model"`)
		require.Contains(t, string(raw), `"reasoning_levels":["high"]`)
		for _, internal := range []string{upstreamModel, "endpoint", "field", "metadata_editor", "recognition"} {
			require.NotContains(t, string(raw), internal)
		}
	}
}

func TestModelPlazaKeepsRecognitionNameOutOfPublicModelJSON(t *testing.T) {
	model := ximoAIUserSupportedModel{
		Name:            "ximo-gpt",
		Platform:        service.PlatformOpenAI,
		recognitionName: "gpt-5",
	}
	raw, err := json.Marshal(model)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "gpt-5")
	require.NotContains(t, string(raw), "recognition")
}

func TestModelPlazaModelJSONContainsOnlyPublicCatalogFields(t *testing.T) {
	details := buildModelPlazaMetadata(modelMetadataResolutionInput{
		Platform: service.PlatformOpenAI, Protocol: "openai", Model: "custom-model",
		Capabilities: []string{"responses"}, BillingModes: []string{string(service.BillingModeToken)},
	}, nil, false)
	model := ximoAIUserSupportedModel{
		Name: "custom-model", Platform: service.PlatformOpenAI, Brand: details.Brand, Pricing: &userSupportedModelPricing{BillingMode: string(service.BillingModeToken)},
		Types: details.Types, InvocationModes: details.InvocationModes,
	}
	raw, err := json.Marshal(model)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal(raw, &decoded))
	for _, key := range []string{"name", "platform", "brand", "pricing", "types", "invocation_modes"} {
		_, exists := decoded[key]
		require.Truef(t, exists, "model catalog must expose %q", key)
	}
	for _, key := range []string{"metadata_editor", "brand_editor", "capabilities", "protocols", "api_documentation"} {
		require.NotContains(t, decoded, key)
	}
	serialized := strings.ToLower(string(raw))
	for _, forbidden := range []string{"api_key", "base_url", "upstream_url", "mapped_model", "account_id"} {
		require.NotContains(t, serialized, forbidden)
	}
}

func TestAvailableChannelModelJSONOmitsUnsetModelPlazaBrand(t *testing.T) {
	raw, err := json.Marshal(ximoAIUserSupportedModel{Name: "custom-model", Platform: service.PlatformOpenAI})
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"brand"`)
	require.NotContains(t, string(raw), `"brand_editor"`)
}

func TestBuildModelPlazaMetadataUsesAdministratorOverridesAndCompleteOptions(t *testing.T) {
	brand := "XimoAI Lab"
	types := []string{modelTypeTTS}
	modes := []string{modelInvocationSync, modelInvocationBidirectional}
	levels := []string{"low", "high"}
	thinking := true
	saved := &service.ModelMetadataOverride{
		Platform: service.PlatformOpenAI, Model: "image-model", Brand: &brand, Types: &types, InvocationModes: &modes,
		ReasoningLevels: &levels, ThinkingSupported: &thinking,
	}
	details := buildModelPlazaMetadata(modelMetadataResolutionInput{
		Platform: saved.Platform, Protocol: "openai", Model: saved.Model,
		Capabilities: []string{"images"},
		BillingModes: []string{string(service.BillingModeImage)},
	}, saved, true)

	require.Equal(t, brand, details.Brand)
	require.Equal(t, types, details.Types)
	require.Equal(t, modes, details.InvocationModes)
	require.Equal(t, levels, details.ReasoningLevels)
	require.True(t, details.ThinkingSupported)
	require.NotNil(t, details.Editor)
	require.Equal(t, allModelTypeOptions(), details.Editor.Options.Types)
	require.Equal(t, allModelInvocationModeOptions(), details.Editor.Options.InvocationModes)
	require.Equal(t, service.XimoAIModelReasoningLevelOptions(), details.Editor.Options.ReasoningLevels)
}
