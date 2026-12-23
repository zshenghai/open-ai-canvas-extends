package app

import (
	"testing"

	"yingce/backend/internal/model"
)

func TestAppearanceStoredBrandDefaults(t *testing.T) {
	svc, db, _, admin := newAppearanceTestService(t)
	const data = `{"schemaVersion":12,"brandName":"影策","canvas":{"agentName":"影策"},"seoTitle":"影策","seoDescription":"影策，面向 AI 影视与短剧创作的工作台。","footerCopyright":"© 2025 影策. All rights reserved."}`
	if err := db.Create(&model.SystemSetting{Key: appearanceSettingKey, ValueJSON: data}).Error; err != nil {
		t.Fatal(err)
	}
	setting, err := svc.AdminAppearance(admin)
	if err != nil {
		t.Fatal(err)
	}
	if setting.BrandName != "中云" || setting.Canvas.AgentName != "中云" || setting.Public.SEOTitle != "中云" || setting.Public.SEODescription != "中云，面向 AI 影视与短剧创作的工作台。" || setting.Public.FooterCopyright != "© 2025 中云. All rights reserved." {
		t.Fatalf("unexpected stored brand: %q, %q, %q, %q, %q", setting.BrandName, setting.Canvas.AgentName, setting.Public.SEOTitle, setting.Public.SEODescription, setting.Public.FooterCopyright)
	}
	var stored model.SystemSetting
	if err := db.First(&stored, "key = ?", appearanceSettingKey).Error; err != nil || stored.ValueJSON != data {
		t.Fatalf("reading appearance changed the saved record: %q, %v", stored.ValueJSON, err)
	}

	setting.BrandName = "星河"
	setting.Canvas.AgentName = "小鱼"
	setting.SEOTitle = "星河影视"
	setting.SEODescription = "星河的影策工具"
	setting.FooterCopyright = "© 2025 星河影策. All rights reserved."
	saved, err := svc.UpdateAppearance(admin, setting.AppearanceSetting)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Public.BrandName != setting.BrandName || saved.Public.Canvas.AgentName != setting.Canvas.AgentName || saved.Public.SEOTitle != setting.SEOTitle || saved.Public.SEODescription != setting.SEODescription || saved.Public.FooterCopyright != setting.FooterCopyright {
		t.Fatal("custom appearance was overwritten")
	}
}
