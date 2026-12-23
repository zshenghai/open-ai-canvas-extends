package app

import (
	"encoding/json"
	"fmt"
	"strings"

	"yingce/backend/internal/protocol"
)

func isMidCloudSeedance(protocolID string) bool {
	return protocolID == "midcloud-seedance-20" || protocolID == "midcloud-seedance-25"
}

func midCloudAutomaticSeconds(config map[string]any) int64 {
	id := stringValue(config["interfaceType"])
	if !isMidCloudSeedance(id) || strings.TrimSpace(fmt.Sprint(config["videoSeconds"])) != "-1" {
		return 0
	}
	return int64(officialVideoPreset(id, "").Duration.Max)
}

// 编辑模式由插件强制使用 -1，路由和报价也必须使用同一个时长。
func midCloudVideoEdit(input map[string]any) bool {
	metadata, _ := input["metadata"].(map[string]any)
	providers, _ := metadata["providerOptions"].(map[string]any)
	options, _ := providers["midcloud-seedance-25"].(map[string]any)
	return options["omni_reference_task_type"] == "edit"
}

func attachMidCloudDuration(id string, body []byte, result *protocol.Result) {
	if result == nil || !isMidCloudSeedance(id) {
		return
	}
	var response struct {
		Duration float64 `json:"duration"`
	}
	if json.Unmarshal(body, &response) != nil || response.Duration <= 0 || response.Duration > float64(officialVideoPreset(id, "").Duration.Max) {
		return
	}
	if result.Usage == nil {
		result.Usage = make(map[string]any)
	}
	result.Usage["outputDurationSeconds"] = response.Duration
}

const lastFrameRole = "last_frame"

// 人工查询失败任务时媒体已经存入资源库，无需再下载或写入新的恢复记录。
func storedVideoWithLastFrame(result []byte) *mediaCheckpoint {
	type media struct {
		ResourceID string `json:"resourceId"`
	}
	var output struct {
		Video     media `json:"video"`
		LastFrame media `json:"lastFrame"`
	}
	if json.Unmarshal(result, &output) != nil || output.Video.ResourceID == "" || output.LastFrame.ResourceID == "" {
		return nil
	}
	return &mediaCheckpoint{Mode: "video", Items: []mediaCheckpointItem{
		{ResourceID: output.Video.ResourceID},
		{ResourceID: output.LastFrame.ResourceID, Reference: protocol.MediaReference{Kind: "image", Role: lastFrameRole}},
	}}
}

func midCloudLastFrame(images []protocol.MediaReference) (protocol.MediaReference, bool) {
	for _, image := range images {
		if image.URL != "" || image.DataURL != "" {
			image.Kind, image.Role = "image", lastFrameRole
			return image, true
		}
	}
	return protocol.MediaReference{}, false
}

func isVideoLastFrame(mode string, reference protocol.MediaReference) bool {
	return mode == "video" && reference.Kind == "image" && reference.Role == lastFrameRole
}

func resultMediaKind(mode string, reference protocol.MediaReference) string {
	if isVideoLastFrame(mode, reference) {
		return "image"
	}
	return mode
}

func protocolMediaOutput(mode string, items []any, references []protocol.MediaReference) map[string]any {
	output := map[string]any{"mode": mode}
	switch mode {
	case "image":
		output["images"] = items
	case "video":
		output["video"] = items[0]
		for index, reference := range references {
			if isVideoLastFrame(mode, reference) {
				output["lastFrame"] = items[index]
				break
			}
		}
	case "audio":
		output["audio"] = items[0]
	}
	return output
}
