import { expect, test } from "bun:test";

import { displayBrandText, displayPluginVendor } from "../src/lib/extend-brand";
import { getPluginDocumentation } from "../src/pages/plugins/plugin-documentation";

test("厂商列仅替换独立品牌，保留第三方名称和联合署名", () => {
    expect(displayPluginVendor("Yingce / 万有引力")).toBe("中云 / 万有引力");
    expect(displayPluginVendor("影策团队")).toBe("中云团队");
    expect(displayPluginVendor("影策中转站 / 影策科技")).toBe("影策中转站 / 影策科技");
    expect(displayPluginVendor("沧元算力 / 影绘")).toBe("沧元算力 / 影绘");
});

test("内置文档显示中云并保留可复制的原始清单、代码示例和外部服务名", async () => {
    const manifest = await Bun.file(new URL("../../plugin-packages/autodl-comfyui/manifest.json", import.meta.url)).json();
    const rendered = getPluginDocumentation(manifest);
    const marker = "<!-- YINGCE_MANIFEST_CONTRACT_START -->";
    expect(rendered).toContain("中云统一视频请求");
    expect(rendered.split(marker)[1]).toBe(manifest.documentation.trim().split(marker)[1]);
    expect(getPluginDocumentation(manifest, "uploaded")).toBe(manifest.documentation.trim());
    expect(getPluginDocumentation({ ...manifest, documentation: "" })).toContain("作者：中云社区");
    expect(getPluginDocumentation({ ...manifest, author: "影策社区", documentation: "" })).toContain("厂商 / 平台：中云社区");
    expect(displayBrandText("登录影策中转站 https://example.org/影策；`影策`；影策画布")).toBe("登录影策中转站 https://example.org/影策；`影策`；中云画布");
});
