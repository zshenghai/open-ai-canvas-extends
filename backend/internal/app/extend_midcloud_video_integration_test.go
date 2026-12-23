package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"yingce/backend/internal/model"
	"yingce/backend/internal/protocol"
)

func TestMidCloudSeedanceLastFrameRecovery(t *testing.T) {
	allowLoopbackProviderTest(t)
	svc, db := newMediaRecoveryTestService(t)
	picture := mediaTestPNG(t)
	var videos, images atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /result.mp4":
			videos.Add(1)
			w.Header().Set("Content-Type", "video/mp4")
			fmt.Fprint(w, "mock video")
		case "GET /tail.png":
			if images.Add(1) == 1 {
				http.Error(w, "retry", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			t.Errorf("unexpected media request: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	config := providerConfig{BaseURL: server.URL, InterfaceType: midCloudSeedance25ID, VideoSeconds: "-1"}
	task := seedMediaTask(t, db, config)
	task.Type, task.Prompt = "canvas_video", "茶壶展示"
	task.InputJSON = mustJSON(canvasGenerationInput{Mode: "video", Config: config})
	if err := db.Save(task).Error; err != nil {
		t.Fatal(err)
	}
	result := &protocol.Result{
		Videos: []protocol.MediaReference{{URL: "/result.mp4"}},
		Images: []protocol.MediaReference{{URL: "/tail.png?signature=mock-secret"}},
		Usage:  map[string]any{"outputDurationSeconds": 7.25},
	}
	ctx := context.WithValue(withProviderAnalytics(t.Context(), svc, *task), mediaExecutionTaskKey{}, *task)
	_, err := finishProtocolResult(ctx, config, "video", task.ID, result, videoPollPolicy{})
	var failure *mediaRecoveryError
	if !errors.As(err, &failure) || !failure.retryable {
		t.Fatalf("expected retryable frame download error: %v", err)
	}
	restarted := &Service{repo: svc.repo, dataDir: svc.dataDir}
	saved, err := restarted.repo.Task(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	output, err := restarted.resumeTaskMedia(t.Context(), saved)
	if err != nil {
		t.Fatal(err)
	}
	raw := mustJSON(output)
	videoID, _ := taskOutputResource(raw, task.Type)
	if videoID == "" || videoID != output["video"].(map[string]any)["resourceId"] || output["lastFrame"].(map[string]any)["mimeType"] != "image/png" ||
		output["usage"].(map[string]any)["outputDurationSeconds"] != 7.25 || strings.Contains(raw, "mock-secret") {
		t.Fatalf("unexpected recovered result: %s", raw)
	}
	if err := restarted.finishTaskMediaRecovery(saved, output, nil); err != nil {
		t.Fatal(err)
	}
	if err := restarted.registerRecoveredMediaAssets(*saved); err != nil {
		t.Fatal(err)
	}
	var assets []model.Asset
	if err := db.Order("kind").Find(&assets, "user_id = ?", saved.UserID).Error; err != nil {
		t.Fatal(err)
	}
	if videos.Load() != 1 || images.Load() != 2 || len(assets) != 2 || assets[0].Kind != "image" || assets[0].Title != "茶壶展示 · 尾帧" || assets[1].Kind != "video" || assets[1].Title != "茶壶展示" {
		t.Fatalf("video downloads=%d frame downloads=%d assets=%+v", videos.Load(), images.Load(), assets)
	}
	if !strings.Contains(publicTaskInputJSON(saved.InputJSON), "automaticVideoDuration") {
		t.Fatalf("completed task lost automatic duration: %s", saved.InputJSON)
	}
}

func TestMidCloudSeedanceAutomaticBilling(t *testing.T) {
	for _, tc := range []struct {
		name, id, provider, mode, usage string
		seconds, amount                 int64
	}{
		{"measured", midCloudSeedanceID, midCloudSeedanceModel, "per_second", "measured", 15, 800_000},
		{"refunded", midCloudSeedance25ID, midCloudSeedance25Model, "per_second", "refund", 30, 700_000},
		{"no duration", midCloudSeedanceID, midCloudSeedanceModel, "per_second", "missing", 15, 0},
		{"formula", midCloudSeedanceID, midCloudSeedanceModel, "token", "measured", 15, 2_505_600},
		{"provider", midCloudSeedanceID, midCloudSeedanceModel, "token", "provider", 15, 160_000},
		{"no usage", midCloudSeedanceID, midCloudSeedanceModel, "token", "missing", 15, 0},
		{"zero usage", midCloudSeedanceID, midCloudSeedanceModel, "token", "zero", 15, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, db, channel, item, _ := newVideoTokenQuoteFixture(t)
			if err := db.AutoMigrate(&model.ApiCallLog{}, &model.Resource{}); err != nil {
				t.Fatal(err)
			}
			profile := DefaultModelCapabilityConfigForModel(tc.id, tc.provider)
			profile.Video.Duration.Automatic = false // 已有线路没有该字段。
			if err := db.Model(&item).Updates(map[string]any{"protocol": tc.id, "provider_model_key": tc.provider, "capability_config_json": mustJSON(profile)}).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&model.ChannelModelPriceTier{}).Where("channel_model_id = ?", item.ID).Updates(map[string]any{"provider_model_key": tc.provider, "billing_mode": tc.mode, "unit_price_microcredits": 100_000}).Error; err != nil {
				t.Fatal(err)
			}
			intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"vquality": "720p", "size": "16:9", "videoSeconds": "-1"}}
			quote, err := svc.QuoteChannelModel(testGroupUserID(svc), ChannelModelQuoteRequest{ChannelID: channel.ID, ModelKey: item.ModelKey, Intent: intent})
			if err != nil {
				t.Fatal(err)
			}
			if quote.AutomaticVideoSeconds != tc.seconds || !quote.Estimated || (tc.mode == "per_second" && quote.Quantity != tc.seconds) || (tc.mode == "token" && (quote.VideoTokenEstimate == nil || !quote.VideoTokenEstimate.Automatic || quote.VideoTokenEstimate.OutputSeconds != tc.seconds)) {
				t.Fatalf("invalid auto quote: %+v", quote)
			}
			input := quoteInput(intent, item.ModelKey)
			input["config"].(map[string]any)["channelId"] = channel.ID
			input, err = svc.resolveSystemChannelModelSelection(testGroupAccess(svc), input, "canvas_video", "")
			if err != nil {
				t.Fatal(err)
			}
			if err := svc.ValidateTaskCapability(input); err != nil {
				t.Fatal(err)
			}
			task := &model.Task{ID: "auto-video", Type: "canvas_video", UserID: "quote-user", InputJSON: publicTaskInputJSON(mustJSON(input))}
			order, err := svc.taskBillingOrder(task.UserID, task, input)
			if err != nil {
				t.Fatal(err)
			}
			if order.AmountMicrocredits != quote.AmountMicrocredits || order.VideoFormulaTokens != 0 {
				t.Fatalf("quote/reservation mismatch: %+v", order)
			}
			if err := svc.repo.ReserveBillingOrder(order); err != nil {
				t.Fatal(err)
			}
			task.BillingOrderID = order.ID
			switch tc.usage {
			case "measured":
				if err := db.Create(&model.Resource{ID: "clip", UserID: task.UserID, Kind: "video", Status: model.ResourceStatusReady, Width: 1280, Height: 720, DurationMs: 7250}).Error; err != nil {
					t.Fatal(err)
				}
				task.ResultJSON = `{"mode":"video","video":{"resourceId":"clip","storageKey":"resource:clip"},"usage":{"outputDurationSeconds":5}}`
			case "refund":
				if err := svc.repo.RefundBillingOrder(order.ID, "test"); err != nil {
					t.Fatal(err)
				}
				task.ResultJSON = `{"mode":"video","usage":{"outputDurationSeconds":7}}`
			case "provider", "zero":
				var tokens int64
				if tc.usage == "provider" {
					tokens = 10_000
				}
				if err := db.Create(&model.ApiCallLog{ID: "poll", BillingOrderID: order.ID, Status: model.ApiCallStatusSucceeded, UsageAvailable: true, OutputTokens: tokens}).Error; err != nil {
					t.Fatal(err)
				}
			}
			err = svc.settleRecoveredBilling(task, "generated")
			if tc.amount == 0 {
				if err == nil {
					t.Fatal("missing usage settled at reservation amount")
				}
				stored, lookupErr := svc.repo.BillingOrder(order.ID)
				if lookupErr != nil || stored.Status == model.BillingStatusSettled {
					t.Fatalf("missing usage: %+v, %v", stored, lookupErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if err := svc.settleRecoveredBilling(task, "generated"); err != nil {
				t.Fatal(err)
			}
			stored, err := svc.repo.BillingOrder(order.ID)
			if err != nil {
				t.Fatal(err)
			}
			if stored.Status != model.BillingStatusSettled || stored.ActualAmountMicrocredits != tc.amount || stored.RefundedAmountMicrocredits != quote.AmountMicrocredits-tc.amount {
				t.Fatalf("actual=%d, refund=%d, reserved=%d", stored.ActualAmountMicrocredits, stored.RefundedAmountMicrocredits, quote.AmountMicrocredits)
			}
			var account model.CreditAccount
			if err := db.First(&account, "user_id = ?", task.UserID).Error; err != nil {
				t.Fatal(err)
			}
			if account.AvailableMicrocredits != 10_000_000-tc.amount || account.ReservedMicrocredits != 250_000 {
				t.Fatalf("incorrect balance: %+v", account)
			}
		})
	}
}

func TestMidCloudSeedanceAutomaticDurationScopedToProtocol(t *testing.T) {
	svc, _, channel, item, _ := newVideoTokenQuoteFixture(t)
	intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"videoSeconds": -1}}
	if _, err := svc.QuoteChannelModel(testGroupUserID(svc), ChannelModelQuoteRequest{ChannelID: channel.ID, ModelKey: item.ModelKey, Intent: intent}); err == nil {
		t.Fatal("unrelated protocol accepted -1")
	}
}

func TestMidCloudSeedanceAutomaticLogicalModel(t *testing.T) {
	for _, policy := range []string{"channel", "unified"} {
		t.Run(policy, func(t *testing.T) {
			svc, db, _, item, _ := newVideoTokenQuoteFixture(t)
			profile := DefaultModelCapabilityConfigForModel(midCloudSeedance25ID, midCloudSeedance25Model)
			spec, err := CapabilitySpecFromModelCapabilityConfig(profile, "video")
			if err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&item).Updates(map[string]any{"protocol": midCloudSeedance25ID, "provider_model_key": midCloudSeedance25Model, "capability_config_json": mustJSON(profile)}).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&model.ChannelModelPriceTier{}).Where("channel_model_id = ?", item.ID).Updates(map[string]any{"provider_model_key": midCloudSeedance25Model, "billing_mode": "per_second", "unit_price_microcredits": 100_000}).Error; err != nil {
				t.Fatal(err)
			}
			logical := model.LogicalModel{ID: "logical-video", Code: "video", Capability: "video", Enabled: true, ActiveRevisionID: "revision", PricePolicy: policy, BillingMode: "per_second", UnitPriceMicrocredits: 200_000}
			revision := model.LogicalModelRevision{ID: logical.ActiveRevisionID, LogicalModelID: logical.ID, Version: 1, CapabilitySpecJSON: mustJSON(spec), DefaultOptionsJSON: `{"vquality":"720p","size":"16:9","videoSeconds":5,"videoGenerateAudio":true}`}
			route := model.LogicalModelRoute{ID: "route", LogicalModelRevisionID: revision.ID, ChannelModelID: item.ID, Enabled: true, Weight: 1}
			for _, row := range []any{&logical, &revision, &route} {
				if err := db.Create(row).Error; err != nil {
					t.Fatal(err)
				}
			}
			intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"videoSeconds": "-1"}}
			quote, err := svc.QuoteLogicalModel(testGroupUserID(svc), logical.ID, intent)
			if err != nil {
				t.Fatal(err)
			}
			expected := int64(3_000_000)
			if policy == "unified" {
				expected = 6_000_000
			}
			if !quote.Estimated || quote.AutomaticVideoSeconds != 30 || quote.AmountMicrocredits != expected || quote.Quantity != 30 {
				t.Fatalf("unexpected quote: %+v", quote)
			}
			for _, edit := range []bool{false, true} {
				input := map[string]any{"mode": "video", "config": map[string]any{}, "capabilityOptions": map[string]any{"videoSeconds": "-1"}}
				if edit {
					input["capabilityOptions"] = map[string]any{"videoSeconds": "5"}
					input["metadata"] = map[string]any{"providerOptions": map[string]any{midCloudSeedance25ID: map[string]any{"omni_reference_task_type": "edit"}}}
				}
				routed, resolved, err := svc.resolveTaskModelSelection(testGroupUserID(svc), input, logical.ID, "canvas_video", "", true)
				if err != nil {
					t.Fatal(err)
				}
				if fmt.Sprint(resolved["config"].(map[string]any)["videoSeconds"]) != "-1" || (edit && routed.Intent.requiredProtocol != midCloudSeedance25ID) {
					t.Fatalf("edit=%v: %+v", edit, resolved)
				}
				task := &model.Task{ID: "logical-auto", Type: "canvas_video", LogicalModelID: logical.ID, LogicalModelRevisionID: revision.ID, RouteID: route.ID, ChannelModelID: item.ID}
				order, err := svc.taskBillingOrder("quote-user", task, resolved)
				if err != nil {
					t.Fatal(err)
				}
				if order.AmountMicrocredits != quote.AmountMicrocredits || order.Quantity != quote.Quantity {
					t.Fatalf("edit=%v order=%+v", edit, order)
				}
			}
			assertVideoQuoteHasNoFinancialWrites(t, db)
		})
	}
}

func TestMidCloudSeedanceAutoPriceTier(t *testing.T) {
	intent := ModelRequestIntent{Capability: "video", Options: map[string]any{"videoSeconds": "-1"}}
	fixed := `{"videoSeconds":"5"}`
	channel := model.ChannelModel{Capability: "video", PriceTiers: []model.ChannelModelPriceTier{
		{ID: "fixed", Enabled: true, PriceConfigured: true, SelectorJSON: fixed, SelectorKey: fixed},
	}}
	if tier := channelModelPriceTierForIntent(channel, intent); tier != nil {
		t.Fatalf("auto used fixed 5s tier: %+v", tier)
	}
	channel.PriceTiers = append(channel.PriceTiers, model.ChannelModelPriceTier{ID: "any", Enabled: true, PriceConfigured: true, SelectorJSON: "{}", SelectorKey: "{}"})
	if tier := channelModelPriceTierForIntent(channel, intent); tier == nil || tier.ID != "any" {
		t.Fatalf("auto missed fallback tier: %+v", tier)
	}
}

func TestMidCloudSeedanceManualQueryRegistersLastFrame(t *testing.T) {
	svc, db := newMediaRecoveryTestService(t)
	task := seedMediaTask(t, db, providerConfig{InterfaceType: midCloudSeedance25ID, VideoSeconds: "-1"})
	task.Type, task.Status, task.Prompt = "canvas_video", model.TaskStatusFailed, "恢复任务"
	task.InputJSON = mustJSON(canvasGenerationInput{Mode: "video", Config: providerConfig{InterfaceType: midCloudSeedance25ID, VideoSeconds: "-1"}})
	if err := db.Save(task).Error; err != nil {
		t.Fatal(err)
	}
	for _, resource := range []model.Resource{
		{ID: "movie", UserID: task.UserID, Kind: "video", Status: model.ResourceStatusReady, MimeType: "video/mp4"},
		{ID: "frame", UserID: task.UserID, Kind: "image", Status: model.ResourceStatusReady, MimeType: "image/png"},
	} {
		if err := db.Create(&resource).Error; err != nil {
			t.Fatal(err)
		}
	}
	result := []byte(`{"video":{"resourceId":"movie","storageKey":"resource:movie"},"lastFrame":{"resourceId":"frame","storageKey":"resource:frame"}}`)
	if err := svc.saveTaskCompletionWithinStorageQuota(task, result, nil, false); err != nil {
		t.Fatal(err)
	}
	var assets []model.Asset
	if err := db.Order("kind").Find(&assets, "user_id = ?", task.UserID).Error; err != nil {
		t.Fatal(err)
	}
	if len(assets) != 2 || assets[0].Kind != "image" || assets[0].Title != "恢复任务 · 尾帧" || assets[1].Kind != "video" || task.Status != model.TaskStatusSucceeded {
		t.Fatalf("task status=%s assets=%+v", task.Status, assets)
	}
}
