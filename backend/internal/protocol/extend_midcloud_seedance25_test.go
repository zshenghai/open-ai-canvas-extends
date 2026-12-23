package protocol

import (
	"strings"
	"testing"
)

const (
	midCloudSeedance25 = "midcloud-seedance-25"
	midCloudStandard25 = "doubao-seedance-2-5-260628"
	midCloudFlash25    = "doubao-seedance-2-5-flash-261115"
)

func TestMidCloudSeedance25Create(t *testing.T) {
	adapter := officialPackageAdapter(t, midCloudSeedance25+".yingce-plugin", midCloudSeedance25)
	meta := adapter.Metadata()
	if meta.PluginID != midCloudSeedance25 || !meta.RequiresPublicMediaURLs || meta.VideoReferences == nil || meta.VideoReferences.Layout != "content" || meta.Cancel != "" {
		t.Fatalf("unexpected provider metadata for %s", meta.ID)
	}
	build := func(request GenerationRequest) map[string]any {
		t.Helper()
		spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
		if err != nil {
			t.Fatal(err)
		}
		if !spec.OriginPath || spec.Method != "POST" || spec.Path != "/doubao/api/v3/contents/generations/tasks" {
			t.Fatalf("unexpected path %s %s", spec.Method, spec.Path)
		}
		return manifestTestBody(t, spec)
	}
	for _, model := range []string{midCloudStandard25, midCloudFlash25} {
		got := build(GenerationRequest{Model: model, Prompt: "平移镜头", ProviderOptions: map[string]map[string]any{midCloudSeedance: {"seed": 123}, seedance25Provider: {"omni_reference_task_type": "edit"}}})
		if got["model"] != model || got["ratio"] != "adaptive" || got["resolution"] != "720p" || got["duration"] != float64(5) || len(got) != 7 || got["omni_reference_task_type"] != nil {
			t.Fatalf("text request: %#v", got)
		}
	}
	image := MediaReference{URL: "https://cdn.example/tea.jpg?expires=123&variant=original", Role: "first_frame", Order: 1}
	for _, images := range [][]MediaReference{nil, {image}} {
		got := build(GenerationRequest{Model: midCloudStandard25, Prompt: "镜头缓慢推近", Images: images,
			ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "auto"}}})
		if _, sent := got["omni_reference_task_type"]; sent {
			t.Fatalf("unexpected multimodal mode for text or frame input: %#v", got)
		}
	}
	last := MediaReference{URL: "https://cdn.example/last.jpg", Role: "last_frame", Order: 2}
	got := build(GenerationRequest{Model: midCloudStandard25, Images: []MediaReference{last, image}, AspectRatio: "16:9", Duration: 30, Resolution: "1080P"})
	items := got["content"].([]any)
	if got["ratio"] != "adaptive" || got["duration"] != float64(30) || got["resolution"] != "1080p" || len(items) != 2 || items[0].(map[string]any)["role"] != "first_frame" || items[1].(map[string]any)["role"] != "last_frame" {
		t.Fatalf("frames: %#v", got)
	}
	audio := MediaReference{URL: "https://cdn.example/audio.mp3"}
	got = build(GenerationRequest{Model: midCloudFlash25, Prompt: "  ", Audios: []MediaReference{audio}, Extra: map[string]any{"videoSeconds": "-1"}})
	items = got["content"].([]any)
	if got["duration"] != float64(-1) || len(items) != 1 || items[0].(map[string]any)["role"] != "reference_audio" {
		t.Fatalf("audio: %#v", got)
	}
	image.Role = "reference_image"
	video := MediaReference{URL: "https://cdn.example/video.mp4"}
	for _, kind := range []string{"auto", "reference", "edit", "extend"} {
		got = build(GenerationRequest{Model: midCloudStandard25, Images: []MediaReference{image}, Videos: []MediaReference{video}, Audios: []MediaReference{audio}, Output: OutputOptions{Duration: 20, AspectRatio: "9:16", Resolution: "480P", GenerateAudio: true},
			ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": kind, "output_format": "mov", "return_last_frame": true}}})
		expectedRatio, expectedDuration := "adaptive", float64(20)
		if kind == "reference" || kind == "auto" {
			expectedRatio = "9:16"
		}
		if kind == "edit" {
			expectedDuration = -1
		}
		items = got["content"].([]any)
		if len(items) != 3 || got["ratio"] != expectedRatio || got["duration"] != expectedDuration || got["omni_reference_task_type"] != kind || got["output_format"] != "mov" || got["generate_audio"] != true || got["return_last_frame"] != true {
			t.Fatalf("%s: %#v", kind, got)
		}
		for i, role := range []string{"reference_image", "reference_video", "reference_audio"} {
			if items[i].(map[string]any)["role"] != role {
				t.Fatalf("role %d: %#v", i, items[i])
			}
		}
		if items[0].(map[string]any)["image_url"].(map[string]any)["url"] != image.URL {
			t.Fatal("signed image URL changed")
		}
	}
}

func TestMidCloudSeedance25Validation(t *testing.T) {
	adapter := officialPackageAdapter(t, midCloudSeedance25+".yingce-plugin", midCloudSeedance25)
	for _, tc := range []struct {
		name    string
		request GenerationRequest
		message string
	}{
		{"2.0", GenerationRequest{Model: midCloudStandard, Prompt: "test"}, "模型 ID"},
		{"blank", GenerationRequest{Prompt: "  "}, "至少需要"},
		{"short", GenerationRequest{Prompt: "test", Duration: 3}, "时长"},
		{"long", GenerationRequest{Prompt: "test", Duration: 31}, "时长"},
		{"flash 1080p", GenerationRequest{Model: midCloudFlash25, Prompt: "test", Resolution: "1080p"}, "1080p"},
		{"flash images", GenerationRequest{Model: midCloudFlash25, Images: make([]MediaReference, 11)}, "图片"},
		{"flash videos", GenerationRequest{Model: midCloudFlash25, Videos: make([]MediaReference, 6)}, "参考视频"},
		{"flash audios", GenerationRequest{Model: midCloudFlash25, Audios: make([]MediaReference, 6)}, "参考音频"},
		{"images", GenerationRequest{Images: make([]MediaReference, 31)}, "图片"},
		{"mixed", GenerationRequest{Images: []MediaReference{{Role: "first_frame"}, {Role: "reference_image"}}}, "混用"},
		{"last", GenerationRequest{Images: []MediaReference{{Role: "last_frame"}}}, "首帧"},
		{"missing references", GenerationRequest{Prompt: "test", ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "reference"}}}, "需要参考图"},
		{"frame as reference", GenerationRequest{Images: []MediaReference{{Role: "first_frame"}}, ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "reference"}}}, "需要参考图"},
		{"edit", GenerationRequest{Prompt: "test", ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "edit"}}}, "参考视频"},
		{"extend", GenerationRequest{Prompt: "test", ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "extend"}}}, "参考视频"},
		{"invalid mode", GenerationRequest{Prompt: "test", ProviderOptions: map[string]map[string]any{midCloudSeedance25: {"omni_reference_task_type": "bad"}}}, "任务类型"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.request.Model == "" {
				tc.request.Model = midCloudStandard25
			}
			_, err := adapter.BuildCreate(t.Context(), RequestContext{Request: tc.request})
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("err=%v, expected %s", err, tc.message)
			}
		})
	}
}
