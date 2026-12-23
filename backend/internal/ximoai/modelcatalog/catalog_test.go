package modelcatalog

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

func TestRegistryIsAuditedAndLoads(t *testing.T) {
	registry, err := RegistryForTest()
	if err != nil {
		t.Fatal(err)
	}
	if len(registry.Models) == 0 || len(registry.Profiles) == 0 {
		t.Fatal("model registry is empty")
	}
	for _, record := range registry.Models {
		if !isVerifiedRecord(record) {
			t.Fatalf("record %s/%s is not fully audited", record.Platform, record.Model)
		}
	}
}

func TestLookupCompatibleAliasUsesUniqueUpstreamModelID(t *testing.T) {
	record, ok := Lookup("compatible-alias", "gpt-5")
	if !ok {
		t.Fatal("compatible alias did not match gpt-5")
	}
	if record.Platform != "openai" || record.Brand != "OpenAI" {
		t.Fatalf("unexpected match: %#v", record)
	}
}

func TestLookupBuiltInPlatformDoesNotCrossMatchAnotherProvider(t *testing.T) {
	_, ok := Lookup("anthropic", "gpt-5")
	if ok {
		t.Fatal("built-in platform cross-matched gpt-5")
	}
}

func TestLookupRegisteredPlatformsDoNotUseCompatibleAliasFallback(t *testing.T) {
	for _, platform := range domain.ConcretePlatformIDs() {
		if platform == domain.PlatformOpenAI {
			continue
		}
		if _, ok := Lookup(platform, "gpt-5"); ok {
			t.Fatalf("registered platform %q cross-matched an OpenAI model", platform)
		}
	}
	if _, ok := Lookup(domain.PlatformComposite, "gpt-5"); ok {
		t.Fatal("composite grouping must not resolve model metadata as a platform")
	}
}

func TestPublicMetadataDoesNotExposeInternalAccessProfile(t *testing.T) {
	metadata, ok := PublicMetadataFor("compatible-alias", "gpt-5")
	if !ok {
		t.Fatal("compatible alias did not match gpt-5")
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}
	serialized := strings.ToLower(string(raw))
	for _, forbidden := range []string{"endpoint", "protocol", "field", "upstream"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("public metadata contains %q: %s", forbidden, serialized)
		}
	}
}

func TestPublicMetadataSeparatesReasoningLevelsFromThinkingToggle(t *testing.T) {
	metadata, ok := PublicMetadataFor("kimi", "kimi-k2.6")
	if !ok {
		t.Fatal("kimi platform did not match kimi-k2.6")
	}
	if len(metadata.ReasoningLevels) != 0 || !metadata.ThinkingSupported {
		t.Fatalf("kimi-k2.6 should expose only thinking support: %#v", metadata)
	}

	metadata, ok = PublicMetadataFor("kimi", "kimi-k3")
	if !ok {
		t.Fatal("kimi platform did not match kimi-k3")
	}
	if len(metadata.ReasoningLevels) != 3 || metadata.ThinkingSupported {
		t.Fatalf("kimi-k3 should expose reasoning levels only: %#v", metadata)
	}
}

func TestClaude52And56MetadataSupportsEffortWithoutThinkingToggle(t *testing.T) {
	for _, model := range []string{"claude-fable-5-2", "claude-mythos-5-2", "claude-opus-5-6", "claude-sonnet-5-6"} {
		for _, platform := range []string{"anthropic", "compatible-alias"} {
			metadata, ok := PublicMetadataFor(platform, model)
			if !ok {
				t.Fatalf("missing verified metadata for %s/%s", platform, model)
			}
			want := []string{"low", "medium", "high", "xhigh", "max"}
			if metadata.Brand != "Anthropic" || !reflect.DeepEqual(metadata.ReasoningLevels, want) || metadata.ThinkingSupported {
				t.Fatalf("unexpected metadata for %s/%s: %#v", platform, model, metadata)
			}
		}
	}
}

func TestGPT62And63MetadataUsesHTTPReasoningLevels(t *testing.T) {
	for _, model := range []string{"gpt-6.2-sol", "gpt-6.2-astra", "gpt-6.3-astra", "gpt-6.3-astra-2026-12-11"} {
		for _, platform := range []string{"openai", "compatible-alias"} {
			metadata, ok := PublicMetadataFor(platform, model)
			if !ok {
				t.Fatalf("missing metadata for %s/%s", platform, model)
			}
			// Codex also advertises client task delegation as "ultra"; this
			// catalog describes the HTTP effort levels covered by gateway tests.
			want := []string{"low", "medium", "high", "xhigh", "max"}
			if metadata.Brand != "OpenAI" || !reflect.DeepEqual(metadata.ReasoningLevels, want) || metadata.ThinkingSupported {
				t.Fatalf("unexpected metadata for %s/%s: %#v", platform, model, metadata)
			}
			if !reflect.DeepEqual(metadata.Types, []string{"conversation"}) ||
				!reflect.DeepEqual(metadata.InvocationModes, []string{"sync", "stream"}) {
				t.Fatalf("unexpected invocation metadata: %#v", metadata)
			}
		}
	}
}

func TestKimiK31MetadataUsesRequiredReasoningLevels(t *testing.T) {
	for _, model := range []string{"k3.1-pro", "k3.1-pro-highspeed", "kimi-k3.1-pro", "kimi-k3.1-pro-highspeed"} {
		for _, platform := range []string{"kimi", "moonshot", "compatible-alias"} {
			metadata, ok := PublicMetadataFor(platform, model)
			if !ok {
				t.Fatalf("missing verified metadata for %s/%s", platform, model)
			}
			want := []string{"low", "high", "max"}
			if metadata.Brand != "Moonshot AI" || !reflect.DeepEqual(metadata.ReasoningLevels, want) || metadata.ThinkingSupported {
				t.Fatalf("unexpected metadata for %s/%s: %#v", platform, model, metadata)
			}
			if !reflect.DeepEqual(metadata.Types, []string{"conversation"}) ||
				!reflect.DeepEqual(metadata.InvocationModes, []string{"sync", "stream"}) {
				t.Fatalf("unexpected invocation metadata: %#v", metadata)
			}
		}
	}
}
