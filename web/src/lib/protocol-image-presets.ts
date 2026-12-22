import { IMAGE_RATIOS, IMAGE_RESOLUTIONS, imagePresetForRatio } from "./image-size-presets";
import type { ImageResolutionOption } from "./image-resolution-tiers";
import { seedream55ImagePresets } from "./seedream-image-presets";

export function protocolImageSizePresets(protocol?: string, model?: string): ImageResolutionOption[] {
    if (protocol === "volcengine-ark-image" && model?.trim() === "doubao-seedream-5-5-261028") {
        return seedream55ImagePresets();
    }
    if (protocol === "openai-image") {
        return IMAGE_RESOLUTIONS.flatMap((tier) => IMAGE_RATIOS.map((ratio) => imagePresetForRatio(tier, ratio)));
    }
    return [];
}
