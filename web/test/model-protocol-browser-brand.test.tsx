import { expect, spyOn, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";

import { ModelProtocolBrowser } from "../src/components/model-protocol-browser";
import { modelProtocolSummary } from "../src/lib/model-protocols";
import { fetchPluginProviderCatalog } from "../src/services/api/plugin-catalog";
import { http } from "../src/services/api/request";

test("后台和个人渠道的调用协议列表、悬浮提示和选中来源使用同一厂商名", async () => {
    const providers = await Promise.all(
        ["agnes-video-25", "atlascloud-video", "autodl-comfyui"].map(async (id) => {
            const manifest = await Bun.file(new URL("../../plugin-packages/" + id + "/manifest.json", import.meta.url)).json();
            const provider = manifest.contributes.providers[0];
            return { id: provider.id, name: provider.label, vendor: manifest.author, version: manifest.version, categories: ["video"], create: provider.create.method + " " + provider.create.path, enabled: true };
        }),
    );
    const get = spyOn(http, "get").mockResolvedValue({ providers });
    try {
        for (const scope of ["admin.system-channel", "user.custom-channel"]) {
            const protocols = await fetchPluginProviderCatalog(scope);
            const selected = providers[0];
            const html = renderToStaticMarkup(<ModelProtocolBrowser capability="video" value={selected.id} protocols={protocols} />);
            for (const vendor of ["Agnes AI / 中云", "Atlas Cloud / 中云", "中云社区"]) expect(html).toContain('title="' + vendor + '"');
            expect(html).not.toContain("影策");
            expect(html).toContain("Agnes AI / 中云 · " + selected.version);
            expect(modelProtocolSummary(selected.id, protocols)).toContain("Agnes AI / 中云");
            expect(protocols[0].create).toBe(selected.create);
            expect(selected.vendor).toBe("Agnes AI / 中云");
        }
    } finally {
        get.mockRestore();
    }
});
