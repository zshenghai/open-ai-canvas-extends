export const DEFAULT_BRAND_NAME = "中云";

// 插件清单的 author 也用于协议厂商列，只转换独立的品牌名，保留联名厂商。
export function displayPluginVendor(author = "") {
    return author.replace(/(^|\/)(\s*)(?:影策|Yingce)(?=(?:社区|团队)?\s*(?:\/|$))/g, "$1$2" + DEFAULT_BRAND_NAME);
}

export function pluginAttribution(author?: string) {
    const value = displayPluginVendor(author);
    return { label: value === (author || "") ? "作者" : "厂商 / 平台", value };
}

// 只用于平台说明。插件内的示例、清单原文、链接及外部服务名需保持原样。
export function displayBrandText(value = "") {
    if (!value.includes("影策")) return value;
    return value.replace(/```[\s\S]*?```|`[^`\n]*`|https?:\/\/[^\s)<>，。；]+|影策(?!中转站)/g, (part) => (part === "影策" ? DEFAULT_BRAND_NAME : part));
}
