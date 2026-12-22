package app

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

func TestSeedream55MissingPresetsReachArkRequest(t *testing.T) {
	const ark = "volcengine-ark-image"
	adapter := imageParameterTestAdapter(t, "volcengine-ark-seedream", ark)
	registry, err := protocol.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	// 先选协议再填模型名时，旧表单保存的是通用比例和像素的混合列表。
	saved := DefaultModelCapabilityConfigForModel(ark, "")
	size := protocol.ImageParameter{Name: "size", Label: "尺寸", Type: "string", Encoding: "pixels", Default: "1:1"}
	for _, value := range saved.Image.Size.Values {
		size.Values = append(size.Values, value)
	}
	saved.Image.Parameters = []protocol.ImageParameter{size, {
		Name: "imageResolution", Label: "分辨率", Type: "string", Values: []any{"1k", "1.5k", "2k"}, Default: "2k",
	}}
	raw, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := normalizedChannelModelCapability(&model.ChannelModel{
		Capability: "image", Protocol: ark, ModelKey: "studio-image", ProviderModelKey: seedream55Model, CapabilityConfigJSON: string(raw),
	}, registry)
	if err != nil {
		t.Fatal(err)
	}
	if err := imageSizePresetReadyError(resolved.Image, ark); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(resolved.Image.Size.Presets, seedream55ImagePresets()) {
		t.Fatalf("expected all 24 Seedream presets, got %#v", resolved.Image.Size.Presets)
	}
	reopened, err := NormalizeModelCapabilityConfigForModel("image", ark, seedream55Model, resolved, registry)
	if err != nil || !slices.Equal(reopened.Image.Size.Presets, resolved.Image.Size.Presets) {
		t.Fatalf("presets changed after reopening the channel: %v", err)
	}
	for _, tc := range []struct{ ratio, tier, pixels string }{
		{"16:9", "2k", "2816x1584"}, {"1:1", "1.5k", "1536x1536"}, {"9:16", "1k", "800x1424"},
	} {
		input := canvasGenerationInput{Mode: "image", Prompt: "test", Config: providerConfig{
			Model: seedream55Model, InterfaceType: ark, Size: tc.ratio, ImageResolution: tc.tier, CapabilityConfig: resolved,
		}}
		if err := validateImageTaskWithResolvedSize(nil, &input, resolved.Image); err != nil {
			t.Fatal(err)
		}
		if err := validateResolvedImageCapability(&input); err != nil {
			t.Fatal(err)
		}
		if err := validateSeedream55Input(input); err != nil {
			t.Fatal(err)
		}
		spec, err := adapter.BuildCreate(context.Background(), protocol.RequestContext{Request: protocolRequestFromInput(input)})
		if err != nil {
			t.Fatal(err)
		}
		body, ok := spec.Body.(map[string]any)
		if !ok || body["size"] != tc.pixels {
			t.Fatalf("%s %s sent %#v, want size %s", tc.tier, tc.ratio, spec.Body, tc.pixels)
		}
	}
}

func TestSeedream55RespectConfiguredPresets(t *testing.T) {
	const ark = "volcengine-ark-image"
	disabled := false
	for _, tc := range []struct {
		name, model, provider                                        string
		sizeDisabled, resolutionDisabled, emptyTiers, omitResolution bool
		ratio                                                        string
		presets                                                      []ImageSizePreset
		want                                                         string
	}{
		{name: "selected ratio and tier", want: "2816x1584"},
		{name: "fixed tier", resolutionDisabled: true, want: "2048x1152"},
		{name: "model default without resolution switch", omitResolution: true, want: "2816x1584"},
		{name: "manual", presets: []ImageSizePreset{{Ratio: "16:9", Tier: "2k", Size: "2560x1440", Width: 2560, Height: 1440}}, want: "2560x1440"},
		{name: "size disabled", sizeDisabled: true},
		{name: "no tier selected", emptyTiers: true},
		{name: "unknown ratio", ratio: "17:11"},
		{name: "other model", model: "doubao-seedream-5-0-pro-260628"},
		{name: "other protocol", provider: "custom-image"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			provider := firstNonEmpty(tc.provider, ark)
			profile := DefaultModelCapabilityConfigForModel(ark, seedream55Model)
			profile.Image.Size.Presets = tc.presets
			profile.Image.Parameters = []protocol.ImageParameter{
				{Name: "size", Label: "尺寸", Type: "string", Encoding: "pixels", Values: []any{"16:9"}, Default: "16:9", Binding: "aspectRatio"},
				{Name: "imageResolution", Label: "分辨率", Type: "string", Values: []any{"2k"}, Default: "2k", Binding: "resolution"},
			}
			if tc.sizeDisabled {
				profile.Image.Parameters[0].Enabled = &disabled
			}
			if tc.ratio != "" {
				profile.Image.Parameters[0].Values = []any{tc.ratio}
				profile.Image.Parameters[0].Default = tc.ratio
			}
			if tc.emptyTiers {
				profile.Image.Parameters[1].Values = nil
				profile.Image.Parameters[1].Default = nil
			}
			if tc.resolutionDisabled {
				profile.Image.Parameters[1].Enabled = &disabled
				profile.Image.Size.DefaultTier = "1.5k"
			}
			if tc.omitResolution {
				profile.Image.Parameters = profile.Image.Parameters[:1]
			}
			resolved, err := NormalizeModelCapabilityConfigForModel("image", provider, firstNonEmpty(tc.model, seedream55Model), profile)
			if err != nil {
				t.Fatal(err)
			}
			active := activeImageSizePresets(resolved.Image)
			if tc.want == "" && len(active) != 0 || tc.want != "" && (len(active) != 1 || active[0].Size != tc.want) {
				t.Fatalf("active presets = %#v, want %q", active, tc.want)
			}
		})
	}
}
