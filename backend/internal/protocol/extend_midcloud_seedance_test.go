package protocol

import (
	"reflect"
	"strings"
	"testing"
)

const (
	midCloudSeedance = "midcloud-seedance-20"
	midCloudStandard = "doubao-seedance-2-0-260128"
	midCloudFast     = "doubao-seedance-2-0-fast-260128"
	midCloudMini     = "doubao-seedance-2-0-mini-260615"
)

func TestMidCloudSeedanceCreate(t *testing.T) {
	adapter := officialPackageAdapter(t, midCloudSeedance+".yingce-plugin", midCloudSeedance)
	meta := adapter.Metadata()
	if meta.PluginID != midCloudSeedance || !meta.RequiresPublicMediaURLs || meta.VideoReferences == nil || meta.VideoReferences.Layout != "content" || meta.Cancel != "" {
		t.Fatalf("unexpected plugin contract for %s", meta.ID)
	}
	build := func(request GenerationRequest) map[string]any {
		t.Helper()
		spec, err := adapter.BuildCreate(t.Context(), RequestContext{Request: request})
		if err != nil {
			t.Fatal(err)
		}
		return manifestTestBody(t, spec)
	}
	for _, model := range []string{midCloudStandard, midCloudFast, midCloudMini} {
		got := build(GenerationRequest{Model: model, Prompt: "镜头平移"})
		want := map[string]any{
			"model": model, "duration": float64(5), "resolution": "720p", "ratio": "adaptive",
			"generate_audio": false, "watermark": false,
			"content": []any{map[string]any{"type": "text", "text": "镜头平移"}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("text request: %#v", got)
		}
	}

	frames := build(GenerationRequest{
		Model: midCloudStandard, Prompt: "  ", Duration: -1, Resolution: "1080P",
		Images: []MediaReference{
			{URL: "https://cdn.example/end.jpg", Role: "last_frame", Order: 2},
			{URL: "https://cdn.example/start.jpg", Role: "first_frame", Order: 1},
		},
	})
	items := frames["content"].([]any)
	if frames["duration"] != float64(-1) || frames["resolution"] != "1080p" || len(items) != 2 ||
		items[0].(map[string]any)["role"] != "first_frame" || items[1].(map[string]any)["role"] != "last_frame" {
		t.Fatalf("frames: %#v", frames)
	}
	if got := build(GenerationRequest{Model: midCloudStandard, Prompt: "自动", Extra: map[string]any{"videoSeconds": "-1"}}); got["duration"] != float64(-1) {
		t.Fatalf("smart duration: %#v", got)
	}

	const image = "https://cdn.example/file/resource.jpg?expires=123&variant=original"
	got := build(GenerationRequest{
		Model: midCloudFast, Prompt: "动作参考", Output: OutputOptions{
			Duration: 15, Resolution: "480P", AspectRatio: "9:16", GenerateAudio: true, Watermark: true,
		},
		Images: []MediaReference{{URL: image, Role: "subject_reference"}},
		Videos: []MediaReference{{URL: "https://cdn.example/ref.mp4"}},
		Audios: []MediaReference{{URL: "https://cdn.example/ref.mp3"}},
		ProviderOptions: map[string]map[string]any{
			midCloudSeedance:       {"bitrate_mode": "high", "return_last_frame": true, "seed": 0, "draft": true},
			"volcengine-ark-video": {"priority": 1},
		},
	})
	want := map[string]any{
		"model": midCloudFast, "resolution": "480p", "ratio": "9:16", "duration": float64(15),
		"generate_audio": true, "watermark": true, "bitrate_mode": "high", "return_last_frame": true, "seed": float64(0),
		"content": []any{
			map[string]any{"type": "text", "text": "动作参考"},
			map[string]any{"type": "image_url", "role": "reference_image", "image_url": map[string]any{"url": image}},
			map[string]any{"type": "video_url", "role": "reference_video", "video_url": map[string]any{"url": "https://cdn.example/ref.mp4"}},
			map[string]any{"type": "audio_url", "role": "reference_audio", "audio_url": map[string]any{"url": "https://cdn.example/ref.mp3"}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("multimodal request: %#v", got)
	}
}

func TestMidCloudSeedanceValidation(t *testing.T) {
	adapter := officialPackageAdapter(t, midCloudSeedance+".yingce-plugin", midCloudSeedance)
	for _, tc := range []struct {
		name    string
		request GenerationRequest
		message string
	}{
		{"other version", GenerationRequest{Model: "doubao-seedance-2-5-260628"}, "模型 ID"},
		{"blank", GenerationRequest{Prompt: "  "}, "至少需要"},
		{"too short", GenerationRequest{Duration: 3}, "时长"},
		{"too long", GenerationRequest{Duration: 16}, "时长"},
		{"ratio", GenerationRequest{AspectRatio: "2:1"}, "画幅"},
		{"fast", GenerationRequest{Model: midCloudFast, Resolution: "1080p"}, "1080p"},
		{"mini", GenerationRequest{Model: midCloudMini, Resolution: "1080P"}, "1080p"},
		{"images", GenerationRequest{Images: make([]MediaReference, 10)}, "9 张"},
		{"videos", GenerationRequest{Videos: make([]MediaReference, 4)}, "3 个参考视频"},
		{"audios", GenerationRequest{Images: []MediaReference{{URL: "https://cdn.example/ref.jpg"}}, Audios: make([]MediaReference, 4)}, "3 个参考音频"},
		{"audio without visuals", GenerationRequest{Prompt: "节奏", Audios: []MediaReference{{URL: "https://cdn.example/a.mp3"}}}, "搭配"},
		{"end without start", GenerationRequest{Images: []MediaReference{{Role: "last_frame"}}}, "首帧"},
		{"mixed modes", GenerationRequest{Images: []MediaReference{{Role: "first_frame"}, {Role: "reference_image"}}}, "混用"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.request.Model == "" {
				tc.request.Model = midCloudStandard
			}
			_, err := adapter.BuildCreate(t.Context(), RequestContext{Request: tc.request})
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("error = %v, want %q", err, tc.message)
			}
		})
	}
}

func TestMidCloudSeedanceResponses(t *testing.T) {
	for _, id := range []string{midCloudSeedance, midCloudSeedance25} {
		t.Run(id, func(t *testing.T) { checkMidCloudSeedanceResponses(t, id) })
	}
}

func checkMidCloudSeedanceResponses(t *testing.T, id string) {
	t.Helper()
	adapter := officialPackageAdapter(t, id+".yingce-plugin", id)
	created, err := adapter.ParseCreate(t.Context(), []byte(`{"id":"task_123","upstream_task_id":"cgt_internal"}`))
	if err != nil || created.TaskID != "task_123" || created.Status != StatusPending {
		t.Fatalf("create: %#v, %v", created, err)
	}
	missing, err := adapter.ParseCreate(t.Context(), []byte(`{"upstream_task_id":"cgt_internal"}`))
	if err != nil || missing.TaskID != "" {
		t.Fatalf("unexpected fallback to upstream ID: %#v, %v", missing, err)
	}
	for _, tc := range []struct {
		input   string
		status  Status
		message string
	}{
		{`{"status":"processing"}`, StatusProcessing, ""},
		{`{"status":"failed","error":{"message":"素材不可读"}}`, StatusFailed, "素材不可读"},
		{`{"error":{"code":"invalid_request","message":"模型未授权"}}`, StatusFailed, "模型未授权"},
		{`{"status":"expired","fail_reason":"任务过期"}`, StatusFailed, "任务过期"},
		{`{"status":"success","video_url":"https://cdn.example/out.mp4"}`, StatusSucceeded, ""},
		{`{"status":"succeeded","content":{"video_url":"https://cdn.example/out.mp4","last_frame_url":"https://cdn.example/end.jpg"},"usage":{"total_tokens":123}}`, StatusSucceeded, ""},
	} {
		poll, err := adapter.ParsePoll(t.Context(), PollContext{TaskID: created.TaskID}, []byte(tc.input))
		if err != nil || poll.TaskID != created.TaskID || poll.Status != tc.status || poll.Message != tc.message {
			t.Fatalf("parse %s: %#v, %v", tc.input, poll, err)
		}
		result := poll.Result
		if tc.status == StatusSucceeded && (result == nil || len(result.Videos) != 1 || result.Videos[0].URL != "https://cdn.example/out.mp4" || !result.Videos[0].Ephemeral) {
			t.Fatalf("video: %#v", result)
		}
		if strings.Contains(tc.input, "last_frame_url") && (len(result.Images) != 1 || result.Images[0].URL != "https://cdn.example/end.jpg" || result.Usage["total_tokens"] != float64(123)) {
			t.Fatalf("last frame and usage: %#v", result)
		}
	}
}
