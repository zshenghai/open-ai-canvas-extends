package app

import (
	"strings"
	"time"

	"yingce/backend/internal/kernel"
)

// 旧站保存外观时可能一并写入默认文案。只识别完整的旧默认值，保留自定义文案。
func upgradeStoredBrand(value *AppearanceSetting) {
	const old = kernel.LegacyBrandName
	if value.BrandName == old {
		value.BrandName = defaultAppearanceBrandName
	}
	if value.Canvas.AgentName == old {
		value.Canvas.AgentName = defaultAppearanceBrandName
	}
	if value.SEOTitle == old {
		value.SEOTitle = ""
	}
	if value.SEODescription == effectiveAppearanceSEODescription(AppearanceSetting{BrandName: old}) {
		value.SEODescription = ""
	}
	if prefix, ok := strings.CutSuffix(value.FooterCopyright, " "+old+". All rights reserved."); ok {
		if _, err := time.Parse("© 2006", prefix); err == nil {
			value.FooterCopyright = prefix + " " + value.BrandName + ". All rights reserved."
		}
	}
}
