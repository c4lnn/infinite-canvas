import assert from "node:assert/strict";
import test from "node:test";
import { channelIdForActiveModel, defaultConfig, resolveModelForCapability, type AiConfig, type LocalModelChannel } from "./use-config-store";

const imageModel = "gpt-image-2";
const legacyKey: LocalModelChannel = {
    id: "sub2api-key:101",
    protocol: "openai",
    name: "Legacy Key",
    baseUrl: "sub2api://gateway",
    apiKey: "",
    models: ["sora-2", "gemini-3-pro-preview", "gpt-4o-mini-tts"],
    imageModels: [],
};
const imageKey: LocalModelChannel = {
    ...legacyKey,
    id: "sub2api-key:102",
    name: "Image Key",
    models: [imageModel],
    imageModels: [imageModel],
};

const config: AiConfig = {
    ...defaultConfig,
    localChannels: [legacyKey, imageKey],
    models: [...legacyKey.models, ...imageKey.models],
    activeChannelId: legacyKey.id,
    videoModel: "sora-2",
    videoChannelId: legacyKey.id,
    textModel: "gemini-3-pro-preview",
    textChannelId: legacyKey.id,
};

test("image fallback only uses models and Keys approved for images", () => {
    for (const legacyModel of legacyKey.models) {
        assert.equal(resolveModelForCapability(config, legacyModel, "image"), imageModel);
        assert.equal(resolveModelForCapability({ ...config, localChannels: [legacyKey], models: legacyKey.models }, legacyModel, "image"), "");
    }
    assert.equal(channelIdForActiveModel({ ...config, model: imageModel }), imageKey.id);
});

test("an explicit Key remains available for historical video queries", () => {
    assert.equal(channelIdForActiveModel({ ...config, model: config.videoModel }), legacyKey.id);
});
