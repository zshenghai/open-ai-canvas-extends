package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"

	"yingce/backend/internal/protocol"
)

const (
	midCloudSeedanceID      = "midcloud-seedance-20"
	midCloudSeedanceModel   = "doubao-seedance-2-0-260128"
	midCloudSeedance25ID    = "midcloud-seedance-25"
	midCloudSeedance25Model = "doubao-seedance-2-5-260628"
	midCloudSeedanceTasks   = "/doubao/api/v3/contents/generations/tasks"
)

func TestMidCloudSeedance(t *testing.T) {
	for _, tc := range []struct{ id, model string }{
		{midCloudSeedanceID, midCloudSeedanceModel},
		{midCloudSeedance25ID, midCloudSeedance25Model},
	} {
		t.Run(tc.id, func(t *testing.T) {
			t.Run("editor", func(t *testing.T) { testMidCloudSeedanceProtocolEditorAndPresets(t, tc.id, tc.model) })
			t.Run("references", func(t *testing.T) { testMidCloudSeedanceCanvasReferences(t, tc.id, tc.model) })
			t.Run("runtime", func(t *testing.T) { testMidCloudSeedanceVideoRuntime(t, tc.id, tc.model) })
		})
	}
}

func testMidCloudSeedanceProtocolEditorAndPresets(t *testing.T, id, modelID string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", id+".yingce-plugin"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := protocol.ParsePluginPackage(data)
	if err != nil {
		t.Fatal(err)
	}
	provider := pkg.Manifest.Contributes.Providers[0]
	if !isEditableDeclarativeProtocolManifest(pkg.Manifest) || provider.BaseURL != "https://ai.mid-cloud.cn" ||
		apiURL(provider.BaseURL, "/models") != "https://ai.mid-cloud.cn/v1/models" {
		t.Fatalf("unexpected MidCloud manifest or catalog URL for %s", provider.ID)
	}
	var models []string
	for _, param := range provider.Parameters {
		if param.Name == "model" {
			models = param.Values
		}
	}
	wantModels := []string{midCloudSeedanceModel, "doubao-seedance-2-0-fast-260128", "doubao-seedance-2-0-mini-260615"}
	if id == midCloudSeedance25ID {
		wantModels = []string{midCloudSeedance25Model, "doubao-seedance-2-5-flash-261115"}
	}
	if provider.ID != id || !slices.Equal(models, wantModels) {
		t.Fatalf("editor %s models: %v", provider.ID, models)
	}
	for _, name := range models {
		video := DefaultModelCapabilityConfigForModel(provider.ID, name).Video
		maxSeconds, maxImages, maxVideos, maxAudios := 15, 9, 3, 3
		if id == midCloudSeedance25ID {
			maxSeconds, maxImages, maxVideos, maxAudios = 30, 30, 10, 10
			if name != modelID {
				maxImages, maxVideos, maxAudios = 10, 5, 5
			}
		}
		if video == nil || video.DefaultRatio != "adaptive" || video.DefaultResolution != "720p" || video.Duration.Default != 5 ||
			!videoDurationAllowed(video.Duration, -1) || videoDurationAllowed(video.Duration, 0) ||
			video.Duration.Min != 4 || video.Duration.Max != maxSeconds || video.References.MaxImages != maxImages ||
			video.References.MaxVideos != maxVideos || video.References.MaxAudios != maxAudios ||
			!slices.Contains(video.Operations, "reference_to_video") || slices.Contains(video.Resolutions, "1080p") != (name == modelID) ||
			slices.Contains(video.Operations, "audio_to_video") != (id == midCloudSeedance25ID) {
			t.Fatalf("unexpected preset for %s: %#v", name, video)
		}
		video.Duration.Automatic = false
		config, err := NormalizeModelCapabilityConfigForModel("video", id, name, &ModelCapabilityConfig{Version: 1, Video: video})
		if err != nil || !videoDurationAllowed(config.Video.Duration, -1) {
			t.Fatalf("legacy channel for %s did not gain automatic duration: %v", name, err)
		}
		spec, err := CapabilitySpecFromModelCapabilityConfig(config, "video")
		if err != nil || !MatchCapability(spec, ModelRequestIntent{Capability: "video", Options: map[string]any{"videoSeconds": -1}}).Matched {
			t.Fatalf("auto duration unavailable for routing %s: %v", name, err)
		}
	}
	// 后台校验示例只传 output，响应里的视频地址位于顶层。
	check := RequestProtocolCheck{
		Manifest: pkg.ManifestRaw, Phase: "poll", TaskID: "example-task",
		Request: protocol.GenerationRequest{
			Model: models[0], Prompt: "人物向镜头走来",
			Output: protocol.OutputOptions{Duration: 10, AspectRatio: "16:9", Resolution: "480p"},
			Images: []protocol.MediaReference{{URL: "https://example.com/reference.png", Kind: "image"}},
		},
		Response: json.RawMessage(`{"id":"example-task","status":"succeeded","video_url":"https://example.com/result.mp4"}`),
	}
	checked, err := checkDeclarativeRequestProtocol(t.Context(), check)
	if err != nil {
		t.Fatal(err)
	}
	body := checked.Create.Body.(map[string]any)
	if body["duration"] != float64(10) || body["resolution"] != "480p" || body["ratio"] != "16:9" || checked.Poll == nil {
		t.Fatalf("editor request: %#v", body)
	}
	for _, prefix := range []string{"", "/v1", "/doubao", "/doubao/api/v3/"} {
		base := provider.BaseURL + prefix
		create, err := protocolRequestURL(base, checked.Create)
		if err != nil || create != provider.BaseURL+midCloudSeedanceTasks {
			t.Fatalf("create URL for %s = %q, %v", base, create, err)
		}
		poll, err := protocolRequestURL(base, *checked.Poll)
		if err != nil || poll != create+"/example-task" {
			t.Fatalf("poll URL for %s = %q, %v", base, poll, err)
		}
	}
	check.Phase = "create"
	check.Response = json.RawMessage(`{"upstream_task_id":"cgt_internal"}`)
	if _, err := checkDeclarativeRequestProtocol(t.Context(), check); err == nil {
		t.Fatal("accepted missing MidCloud task ID")
	}
}

func testMidCloudSeedanceCanvasReferences(t *testing.T, id, modelID string) {
	t.Helper()
	adapter := loadOfficialProtocolAdapterForTest(t, id+".yingce-plugin")
	input := canvasGenerationInput{
		Mode: "video", Prompt: "镜头按参考移动",
		Config:          providerConfig{InterfaceType: id, Model: modelID, VideoSeconds: "10", Size: "16:9", VQuality: "480p"},
		VideoCapability: DefaultModelCapabilityConfigForModel(id, modelID).Video,
		Metadata:        map[string]any{"videoEditOperation": "reference_to_video"},
		ReferenceImages: []providerMedia{{ID: "image", Role: "reference", URL: "https://cdn.example/file/resource.jpg"}},
	}
	for _, withVideo := range []bool{false, true} {
		want := []string{"", "reference_image"}
		if withVideo {
			input.ReferenceVideos = []providerMedia{{ID: "video", URL: "https://cdn.example/file/resource.mp4", DurationMs: 5000}}
			want = append(want, "reference_video")
		}
		if err := validateVideoTask(input.VideoCapability, input); err != nil {
			t.Fatal(err)
		}
		spec, err := adapter.BuildCreate(t.Context(), protocol.RequestContext{Request: protocolRequestFromInput(input)})
		if err != nil {
			t.Fatal(err)
		}
		body := spec.Body.(map[string]any)
		items := body["content"].([]any)
		if len(items) != len(want) || fmt.Sprint(body["duration"]) != "10" || body["ratio"] != "16:9" || body["resolution"] != "480p" {
			t.Fatalf("canvas reference request: %#v", body)
		}
		for i, item := range items {
			if role, _ := item.(map[string]any)["role"].(string); role != want[i] {
				t.Fatalf("content[%d] role = %q, want %q", i, role, want[i])
			}
		}
	}
}

func testMidCloudSeedanceVideoRuntime(t *testing.T, id, modelID string) {
	t.Helper()
	allowLoopbackProviderTest(t)
	adapter := loadOfficialProtocolAdapterForTest(t, id+".yingce-plugin")
	registry, err := protocol.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	var creates, polls, downloads, frames atomic.Int32
	picture := mediaTestPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/output.mp4" && r.URL.Path != "/frame.png" && (r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json") {
			t.Error("missing channel bearer authentication or JSON content type")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST " + midCloudSeedanceTasks:
			count := creates.Add(1)
			var body struct {
				Model, Ratio string
				Content      []struct{ Type, Role string }
				Duration     int
				LastFrame    *bool `json:"return_last_frame"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != modelID ||
				len(body.Content) != 2 || body.Content[0].Type != "text" || body.Content[1].Role != "first_frame" ||
				body.Duration != -1 || body.LastFrame == nil || *body.LastFrame != (count == 1) {
				t.Errorf("unexpected create payload: %#v, %v", body, err)
			}
			if id == midCloudSeedance25ID && body.Ratio != "adaptive" {
				t.Errorf("first frame ratio = %q", body.Ratio)
			}
			fmt.Fprint(w, `{"id":"task_mock","upstream_task_id":"cgt_internal"}`)
		case "GET " + midCloudSeedanceTasks + "/task_mock":
			if polls.Add(1) == 1 {
				fmt.Fprint(w, `{"status":"processing"}`)
				return
			}
			if creates.Load() == 1 {
				fmt.Fprintf(w, `{"status":"succeeded","duration":7,"content":{"video_url":"http://%s/output.mp4","last_frame_url":"http://%s/frame.png"}}`, r.Host, r.Host)
			} else {
				fmt.Fprintf(w, `{"status":"succeeded","duration":7,"video_url":"http://%s/output.mp4"}`, r.Host)
			}
		case "GET /output.mp4":
			downloads.Add(1)
			w.Header().Set("Content-Type", "video/mp4")
			fmt.Fprint(w, "video")
		case "GET /frame.png":
			frames.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	input := canvasGenerationInput{
		Mode: "video", Prompt: "茶壶展示",
		Config:          providerConfig{BaseURL: server.URL + "/v1", Size: "16:9", APIKey: "test-key", InterfaceType: id, Model: modelID, VideoSeconds: "-1"},
		Metadata:        map[string]any{"videoOperation": "image_to_video"},
		ReferenceImages: []providerMedia{{URL: "https://cdn.example/file/resource.jpg"}},
	}
	result, err := runVideoTaskForTest(withProtocolRegistry(t.Context(), registry), input)
	if err != nil || result["mode"] != "video" || creates.Load() != 1 || polls.Load() != 2 || downloads.Load() != 1 || frames.Load() != 1 {
		t.Fatalf("create=%d poll=%d download=%d result=%v err=%v", creates.Load(), polls.Load(), downloads.Load(), result, err)
	}
	if result["lastFrame"] == nil || result["lastFrame"].(map[string]any)["mimeType"] != "image/png" ||
		result["usage"] == nil || result["usage"].(map[string]any)["outputDurationSeconds"] != float64(7) {
		t.Fatalf("missing tail frame or actual duration: %v", result)
	}
	input.Metadata["providerOptions"] = map[string]any{id: map[string]any{"return_last_frame": false}}
	result, err = runVideoTaskForTest(withProtocolRegistry(t.Context(), registry), input)
	if err != nil || result["mode"] != "video" || result["lastFrame"] != nil || frames.Load() != 1 {
		t.Fatalf("video without last frame: %v, %v", result, err)
	}
}
