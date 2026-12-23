import { expect, test } from "bun:test";
import { modelCapabilityConfigFor, normalizeVideoValue, officialVideoCapabilityPreset, videoDurationAllowed } from "@/lib/model-capabilities";
import { preserveVideoSettings } from "@/lib/media-settings";
import { normalizeVideoDuration } from "@/lib/video-generation-options";
import { modelQuoteDescription, requestCreditCost } from "@/lib/model-pricing";
import { projectLogicalCapability } from "@/lib/user-session";
import type { ModelProtocolDefinition } from "@/lib/model-protocols";
import { initialChannelModelValues, validateChannelModelProtocol } from "@/pages/admin/components/channel-model-editor-form";
import { parseProtocolManifest, protocolExampleModel, protocolExampleRequest, protocolExampleResponse } from "@/pages/admin/request-protocols/protocol-form";
import type { ChannelModel } from "@/services/api/wallet";

for (const [id, models] of [
    ["midcloud-seedance-20", ["doubao-seedance-2-0-260128", "doubao-seedance-2-0-fast-260128", "doubao-seedance-2-0-mini-260615"]],
    ["midcloud-seedance-25", ["doubao-seedance-2-5-260628", "doubao-seedance-2-5-flash-261115"]],
] as const) {
    const manifest = parseProtocolManifest(await Bun.file(new URL(`../../plugin-packages/${id}/manifest.json`, import.meta.url)).text());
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

    test(`${id} 校验示例使用对应版本的标准型号和顶层视频地址`, () => {
        expect(provider.id).toBe(id);
        const example = protocolExampleRequest(protocolExampleModel(provider));
        expect(example.model).toBe(models[0]);
        expect(example.output).toMatchObject({ duration: 10, resolution: "480p", aspectRatio: "16:9" });
        expect(protocolExampleResponse("video")).toMatchObject({ video_url: "https://example.com/result.mp4" });
    });
    for (const model of models) {
        test(`MidCloud 视频表单按上游型号 ${model} 提供分辨率和多模态参考选项`, () => {
            validateChannelModelProtocol("video", provider.id, [definition]);
            const item = { protocol: provider.id, modelKey: "local-alias", providerModelKey: model, capability: "video", priceTiers: [{ operation: "*" }] } as ChannelModel;
            const video = initialChannelModelValues(item, [definition]).capabilityConfig?.video;
            expect(video).toEqual(officialVideoCapabilityPreset(provider.id, model, definition));
            const is25 = id === "midcloud-seedance-25";
            const standard = model === models[0];
            const limits = standard ? { maxImages: 30, maxVideos: 10, maxAudios: 10 } : { maxImages: 10, maxVideos: 5, maxAudios: 5 };
            expect(video?.references).toMatchObject(is25 ? limits : { maxImages: 9, maxVideos: 3, maxAudios: 3 });
            expect(video?.duration).toMatchObject({ automatic: true, min: 4, max: is25 ? 30 : 15, default: 5 });
            const legacy = structuredClone(video!);
            delete legacy.duration.automatic;
            const profile = modelCapabilityConfigFor({ channels: [{ id: "studio", models: [model], modelCosts: [{ model, protocol: id, capabilityConfig: { version: 1, video: legacy } }] }] }, model).video!;
            expect(preserveVideoSettings(profile, { seconds: normalizeVideoDuration(-1) }, id).seconds).toBe("-1");
            expect(normalizeVideoValue(profile, { seconds: "-1" }).seconds).toBe("-1");
            expect(videoDurationAllowed(profile, 0)).toBe(false);
            expect(video?.ratios).toContain("adaptive");
            expect(video?.operations.includes("audio_to_video")).toBe(is25);
            expect(video?.resolutions).toEqual(standard ? ["480p", "720p", "1080p"] : ["480p", "720p"]);
        });
    }
}

test("自动时长跟随已发布的模型能力，切换到只支持固定时长的模型时恢复默认值", () => {
    const video = (values: number[]) => projectLogicalCapability({ version: 1, capability: "video", options: { videoSeconds: { values } } }, { videoSeconds: 5 }).video!;
    const automatic = video([4, 5, 6, -1]);
    expect(automatic.duration.values).toEqual([4, 5, 6]);
    expect(preserveVideoSettings(automatic, { seconds: "-1" }).seconds).toBe("-1");
    expect(preserveVideoSettings(video([4, 5, 6]), { seconds: "-1" }).seconds).toBe("5");
});

test("自动时长使用服务端预留报价，不显示一秒的本地估价", () => {
    const options = { channelMode: "remote", model: "video", modelCosts: [{ model: "video", billingMode: "per_second" as const, unitPriceMicrocredits: 1_000_000 }] };
    expect(requestCreditCost({ ...options, seconds: "-1" })).toBeNull();
    expect(requestCreditCost({ ...options, seconds: "5" })).toBe(5);
    expect(modelQuoteDescription({ logicalModelId: "video", billingMode: "per_second", quantity: 30, estimated: true, amountMicrocredits: 30_000_000, automaticVideoSeconds: 30 })).toContain("按 30 秒预留");
});
