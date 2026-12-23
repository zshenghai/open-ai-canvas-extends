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
	midCloudSeedanceID    = "midcloud-seedance-20"
	midCloudSeedanceModel = "doubao-seedance-2-0-260128"
	midCloudSeedanceTasks = "/doubao/api/v3/contents/generations/tasks"
)

func TestMidCloudSeedanceProtocolEditorAndPresets(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "plugin-packages", midCloudSeedanceID+".yingce-plugin"))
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
	if len(models) != 3 || models[0] != midCloudSeedanceModel {
		t.Fatalf("editor example model list: %v", models)
	}
	for _, model := range models {
		video := DefaultModelCapabilityConfigForModel(provider.ID, model).Video
		if video.DefaultRatio != "adaptive" || video.DefaultResolution != "720p" || video.Duration.Default != 5 ||
			video.Duration.Min != 4 || video.Duration.Max != 15 || video.References.MaxImages != 9 ||
			video.References.MaxVideos != 3 || video.References.MaxAudios != 3 ||
			!slices.Contains(video.Operations, "reference_to_video") || slices.Contains(video.Resolutions, "1080p") != (model == midCloudSeedanceModel) {
			t.Fatalf("unexpected preset for %s: %#v", model, video)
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

func TestMidCloudSeedanceCanvasReferences(t *testing.T) {
	adapter := loadOfficialProtocolAdapterForTest(t, midCloudSeedanceID+".yingce-plugin")
	input := canvasGenerationInput{
		Mode: "video", Prompt: "镜头按参考移动",
		Config:          providerConfig{InterfaceType: midCloudSeedanceID, Model: midCloudSeedanceModel, VideoSeconds: "10", Size: "16:9", VQuality: "480p"},
		VideoCapability: DefaultModelCapabilityConfigForModel(midCloudSeedanceID, midCloudSeedanceModel).Video,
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

func TestMidCloudSeedanceVideoRuntime(t *testing.T) {
	allowLoopbackProviderTest(t)
	adapter := loadOfficialProtocolAdapterForTest(t, midCloudSeedanceID+".yingce-plugin")
	registry, err := protocol.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	var creates, polls, downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/output.mp4" && (r.Header.Get("Authorization") != "Bearer test-key" || r.Header.Get("Content-Type") != "application/json") {
			t.Error("missing channel bearer authentication or JSON content type")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST " + midCloudSeedanceTasks:
			creates.Add(1)
			var body struct {
				Model   string
				Content []struct{ Type, Role string }
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Model != midCloudSeedanceModel ||
				len(body.Content) != 2 || body.Content[0].Type != "text" || body.Content[1].Role != "first_frame" {
				t.Errorf("unexpected create payload: %#v, %v", body, err)
			}
			fmt.Fprint(w, `{"id":"task_mock","upstream_task_id":"cgt_internal"}`)
		case "GET " + midCloudSeedanceTasks + "/task_mock":
			if polls.Add(1) == 1 {
				fmt.Fprint(w, `{"status":"processing"}`)
				return
			}
			fmt.Fprintf(w, `{"status":"succeeded","content":{"video_url":"http://%s/output.mp4"}}`, r.Host)
		case "GET /output.mp4":
			downloads.Add(1)
			w.Header().Set("Content-Type", "video/mp4")
			fmt.Fprint(w, "video")
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	input := canvasGenerationInput{
		Mode: "video", Prompt: "茶壶展示",
		Config:          providerConfig{BaseURL: server.URL + "/v1", APIKey: "test-key", InterfaceType: midCloudSeedanceID, Model: midCloudSeedanceModel},
		Metadata:        map[string]any{"videoOperation": "image_to_video"},
		ReferenceImages: []providerMedia{{URL: "https://cdn.example/file/resource.jpg"}},
	}
	result, err := runVideoTaskForTest(withProtocolRegistry(t.Context(), registry), input)
	if err != nil || result["mode"] != "video" || creates.Load() != 1 || polls.Load() != 2 || downloads.Load() != 1 {
		t.Fatalf("create=%d poll=%d download=%d result=%v err=%v", creates.Load(), polls.Load(), downloads.Load(), result, err)
	}
}
