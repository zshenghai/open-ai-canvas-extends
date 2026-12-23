import type { PluginManifest } from "@/lib/plugins/plugin-types";
import { displayBrandText, pluginAttribution } from "@/lib/extend-brand";

const permissionLabels: Record<string, string> = {
    "canvas.read": "读取画布",
    "canvas.write": "修改画布",
    "asset.read": "读取素材",
    "asset.search": "搜索素材",
    "asset.import": "导入素材",
    "asset.upload": "上传素材",
    "generation.run": "调用生成",
    "ai.text": "调用已配置的文本/视觉理解模型",
    "media.read": "读取输入媒体",
    "external.open": "打开外部详情",
};

export function pluginPermissionLabel(permission: string) {
    return permissionLabels[permission] || permission;
}

export function getPluginDocumentation(manifest: PluginManifest, source?: string) {
    const documentation = manifest.documentation?.trim();
    if (documentation) return source === "uploaded" ? documentation : displayBrandText(documentation);

    const capabilities = (manifest.permissions || []).map(pluginPermissionLabel);
    const attribution = pluginAttribution(manifest.author);
    return [
        `# ${manifest.name}`,
        "",
        manifest.description || "该插件没有提供简介。",
        "",
        "## 插件信息",
        "",
        `- ${attribution.label}：${attribution.value || "未声明"}`,
        `- 版本：${manifest.version}`,
        `- 能力：${capabilities.join("、") || "未声明"}`,
        "",
        manifest.contributes?.providers?.length ? "> 此插件没有提供接入文档。请联系插件作者补充 `documentation`，不要仅凭清单字段推测上游接口。" : "> 该插件当前没有单独的使用文档。",
    ].join("\n");
}
