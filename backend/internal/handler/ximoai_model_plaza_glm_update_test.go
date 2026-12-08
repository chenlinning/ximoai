package handler

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestGLMModelPlazaMetadataKeepsAliasAndOverrides(t *testing.T) {
	for _, model := range []string{"glm-5.3", "glm-5.3-flash", "glm-5.3-flashx", "glm-5.4"} {
		input := modelMetadataResolutionInput{Platform: service.PlatformZhipu, Model: "public-model", RecognitionModel: model}
		levels := []string{"high"}
		override := &service.ModelMetadataOverride{ReasoningLevels: &levels}
		details := buildModelPlazaMetadata(input, override, true)
		require.Equal(t, []string{"low", "high", "max"}, details.Editor.Automatic.ReasoningLevels)
		require.Equal(t, levels, details.ReasoningLevels)
		require.False(t, details.ThinkingSupported)

		public := buildModelPlazaMetadata(input, override, false)
		require.Nil(t, public.Editor)
		raw, err := json.Marshal(ximoAIUserSupportedModel{Name: input.Model, Platform: input.Platform, ReasoningLevels: public.ReasoningLevels, recognitionName: model})
		require.NoError(t, err)
		require.NotContains(t, string(raw), model)
	}
}
