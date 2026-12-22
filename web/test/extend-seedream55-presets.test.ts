import { expect, test } from "bun:test";
import { resolveImageParameters, updateImageParameterSchema } from "../src/lib/image-parameters";
import { imageSizePresets } from "../src/lib/image-size-presets";
import { defaultImageCapabilityConfig } from "../src/lib/model-capabilities";
import type { ModelProtocolDefinition } from "../src/lib/model-protocols";
import { changeChannelModelCapability, initialChannelModelValues, updateChannelModelUpstreamCapabilities } from "../src/pages/admin/components/channel-model-editor-form";
import type { ChannelModel } from "../src/services/api/wallet";

const model = "doubao-seedream-5-5-261028";
const protocol = "volcengine-ark-image";
const manifest = await Bun.file(new URL("../../plugin-packages/volcengine-ark-seedream/manifest.json", import.meta.url)).json();
const provider = manifest.contributes.providers[0];
const protocols = [{ value: protocol, capability: "image", enabled: true, imageParameters: provider.imageParameters, create: provider.create.path }] as ModelProtocolDefinition[];

function selectProtocolFirst() {
    const blank = changeChannelModelCapability({ ...initialChannelModelValues(null, protocols), capability: "image", protocol }, protocols);
    return updateChannelModelUpstreamCapabilities({ ...blank, providerModelKey: model }, protocols);
}

test("Seedream 5.5 loads model sizes when the protocol was selected first and when reopening a saved empty table", () => {
    const selected = selectProtocolFirst();
    const image = selected.capabilityConfig!.image!;
    const expected = defaultImageCapabilityConfig(protocol, model).size.presets;
    expect(image.size.presets).toEqual(expected);
    expect(image.resolution.default).toBe("2k");
    const saved = { ...selected, capabilityConfig: { version: 1, image: { ...image, size: { ...image.size, presets: [] } } } } as ChannelModel;
    expect(initialChannelModelValues(saved, protocols).capabilityConfig!.image!.size.presets).toEqual(expected);
});

test("Seedream 5.5 honors the saved ratio and tier, then re-adds the exact 2K dimensions", () => {
    const image = selectProtocolFirst().capabilityConfig!.image!;
    const parameters = image.parameters!.map((field) => {
        if (field.name === "size") return { ...field, values: ["16:9"], default: "16:9" };
        if (field.name === "imageResolution") return { ...field, values: ["1.5k"], default: "1.5k" };
        return field;
    });
    const saved = { ...image, parameters, size: { ...image.size, presets: [] } };
    const restored = resolveImageParameters(saved, provider.imageParameters, model, protocol);
    expect(restored.size.presets?.map((p) => p.size)).toEqual(["2048x1152"]);
    const expanded = updateImageParameterSchema(
        restored,
        parameters.map((p) => (p.name === "imageResolution" ? { ...p, values: ["1.5k", "2k"] } : p)),
        provider.imageParameters,
        protocol,
        model,
    );
    expect(expanded.size.presets?.map((p) => p.size)).toEqual(["2048x1152", "2816x1584"]);
    const custom = [{ ratio: "16:9", tier: "1.5k", width: 1920, height: 1080, size: "1920x1080" }];
    expect(resolveImageParameters({ ...saved, size: { ...saved.size, presets: custom } }, provider.imageParameters, model, protocol).size.presets).toEqual(custom);
    const fixed = { ...saved, parameters: parameters.map((p) => (p.name === "imageResolution" ? { ...p, enabled: false } : p)), size: { ...saved.size, defaultTier: undefined } };
    expect(imageSizePresets(resolveImageParameters(fixed, provider.imageParameters, model, protocol)).map((p) => p.size)).toEqual(["2048x1152"]);
    const disabled = { ...saved, parameters: parameters.map((p) => (p.name === "size" ? { ...p, enabled: false } : p)) };
    expect(imageSizePresets(resolveImageParameters(disabled, provider.imageParameters, model, protocol))).toHaveLength(0);
    expect(imageSizePresets(resolveImageParameters(saved, provider.imageParameters, "doubao-seedream-5-0-pro-260628", protocol))).toHaveLength(0);
});
