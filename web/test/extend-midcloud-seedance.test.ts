import { expect, test } from "bun:test";
import { officialVideoCapabilityPreset } from "@/lib/model-capabilities";
import type { ModelProtocolDefinition } from "@/lib/model-protocols";
import { initialChannelModelValues, validateChannelModelProtocol } from "@/pages/admin/components/channel-model-editor-form";
import { parseProtocolManifest, protocolExampleModel, protocolExampleRequest, protocolExampleResponse } from "@/pages/admin/request-protocols/protocol-form";
import type { ChannelModel } from "@/services/api/wallet";

const manifest = parseProtocolManifest(await Bun.file(new URL("../../plugin-packages/midcloud-seedance-20/manifest.json", import.meta.url)).text());
const provider = manifest.contributes.providers[0];
const definition: ModelProtocolDefinition = {
    value: provider.id,
    label: provider.label,
    capability: "video",
    create: provider.create.path,
    contentType: "application/json",
    media: "url",
    enabled: true,
};

test("MidCloud 协议校验使用 Seedance 2.0 标准版示例和顶层视频地址", () => {
    const example = protocolExampleRequest(protocolExampleModel(provider));
    expect(example.model).toBe("doubao-seedance-2-0-260128");
    expect(example.output).toMatchObject({ duration: 10, resolution: "480p", aspectRatio: "16:9" });
    expect(protocolExampleResponse("video")).toMatchObject({ video_url: "https://example.com/result.mp4" });
});

for (const model of ["doubao-seedance-2-0-260128", "doubao-seedance-2-0-fast-260128", "doubao-seedance-2-0-mini-260615"]) {
    test(`MidCloud 视频表单按上游型号 ${model} 提供分辨率和多模态参考选项`, () => {
        validateChannelModelProtocol("video", provider.id, [definition]);
        const item = { protocol: provider.id, modelKey: "local-alias", providerModelKey: model, capability: "video", priceTiers: [{ operation: "*" }] } as ChannelModel;
        const video = initialChannelModelValues(item, [definition]).capabilityConfig?.video;
        expect(video).toEqual(officialVideoCapabilityPreset(provider.id, model, definition));
        expect(video?.references).toMatchObject({ maxImages: 9, maxVideos: 3, maxAudios: 3 });
        expect(video?.ratios).toContain("adaptive");
        expect(video?.resolutions).toEqual(model === "doubao-seedance-2-0-260128" ? ["480p", "720p", "1080p"] : ["480p", "720p"]);
    });
}
