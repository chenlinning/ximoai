package modelcatalog

import (
	"reflect"
	"testing"
)

func TestGLMForcedThinkingModelMetadata(t *testing.T) {
	for _, model := range []string{"glm-5.3", "glm-5.3-flash", "glm-5.3-flashx", "glm-5.3-flashx-legal", "glm-5.4"} {
		metadata, ok := PublicMetadataFor("zhipu", model)
		if !ok {
			t.Fatalf("missing GLM metadata for %s", model)
		}
		if metadata.Brand != "Zhipu AI" || !reflect.DeepEqual(metadata.ReasoningLevels, []string{"low", "high", "max"}) || metadata.ThinkingSupported {
			t.Fatalf("unexpected metadata for %s: %#v", model, metadata)
		}
	}
}
