package app

import (
	"encoding/json"
	"fmt"

	"yingce/backend/internal/model"
	"yingce/backend/internal/repository"
)

func (s *Service) settleMidCloudAutomaticBilling(task model.Task, order *model.BillingOrder, providerRequestID string) (bool, error) {
	if order.BillingMode != "per_second" && order.BillingMode != "token" {
		return false, nil
	}
	if task.InputJSON == "" {
		return false, nil
	}
	var input map[string]any
	// 此处只检查非敏感的协议和时长字段，无需解密渠道凭据。
	if err := json.Unmarshal([]byte(task.InputJSON), &input); err != nil {
		return true, err
	}
	config, _ := input["config"].(map[string]any)
	if midCloudAutomaticSeconds(config) == 0 && input["automaticVideoDuration"] != true {
		return false, nil
	}
	durationMs, durationErr := s.outputVideoDurationMs(task)
	if order.BillingMode == "per_second" && durationErr != nil {
		return true, durationErr
	}
	output := repository.AutomaticVideoUsage{DurationMs: durationMs}
	if durationErr == nil && (order.BillingMode == "token" || order.CostBillingMode == "token") {
		// 使用成片尺寸和实际时长计算兜底用量。没有可靠的尺寸或参考时长时只使用上游用量。
		if resourceID, _ := taskOutputResource(task.ResultJSON, task.Type); resourceID != "" {
			if resource, err := s.repo.ResourceForUser(task.UserID, resourceID); err == nil && resource.Kind == "video" && resource.Width > 0 && resource.Height > 0 {
				dimensions := videoDimensions{int64(resource.Width), int64(resource.Height)}
				referenceMillis := int64(0)
				if order.ReferenceVideoBilled {
					referenceMillis = order.ReferenceVideoMillis
				}
				if !order.ReferenceVideoBilled || referenceMillis > 0 {
					output.FormulaTokens, _ = arkVideoFormulaTokens(dimensions, 24, durationMs, referenceMillis)
				}
			}
		}
	}
	if order.Status == model.BillingStatusRefunded {
		return true, s.repo.RestoreRefundedAutomaticVideoBillingOrder(order.ID, providerRequestID, output)
	}
	if err := s.repo.SettleAutomaticVideoBillingOrder(order.ID, providerRequestID, output); err != nil {
		return true, fmt.Errorf("自动时长视频结算失败：%w", err)
	}
	return true, nil
}
