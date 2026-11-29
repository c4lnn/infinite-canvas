"use client";

import { useMemo } from "react";
import { create } from "zustand";
import { persist } from "zustand/middleware";

import type { ModelChannelProtocol } from "@/lib/model-channel";
import { apiGet } from "@/services/api/request";
import type { AdminPublicSettings } from "@/services/api/admin";
import { formatSub2APIChannelId, sub2APIKeyDisplayLabel, SUB2API_CHANNEL_PREFIX, type Sub2APIKeysPayload } from "@/services/api/sub2api";
import { useUserStore } from "@/stores/use-user-store";

export type LocalModelChannel = {
    id: string;
    protocol: ModelChannelProtocol;
    name: string;
    baseUrl: string;
    apiKey: string;
    models: string[];
    imageModels?: string[];
    modelCapabilities?: ModelCapabilities;
};

export type VideoMultiPromptItem = { prompt: string; duration: string };
export type VideoElementReference = { id: string; kind: "image" | "video" | "audio"; name: string; type: string; dataUrl?: string; url?: string; storageKey?: string; bytes?: number; width?: number; height?: number; durationMs?: number };
export type VideoElementItem = { name: string; description: string; references: VideoElementReference[] };

export type AiConfig = {
    channelMode: "remote" | "local";
    baseUrl: string;
    apiKey: string;
    model: string;
    imageModel: string;
    videoModel: string;
    textModel: string;
    videoSeconds: string;
    videoMode: string;
    videoNegativePrompt: string;
    videoMultiShot: string;
    videoShotType: string;
    videoMultiPrompt: VideoMultiPromptItem[];
    videoElementList: VideoElementItem[];
    vquality: string;
    videoGenerateAudio: string;
    videoWatermark: string;
    videoCharacterOrientation: string;
    systemPrompt: string;
    models: string[];
    imageModels: string[];
    videoModels: string[];
    textModels: string[];
    quality: string;
    size: string;
    videoSize: string;
    count: string;
    canvasImageCount: string;
    nodeRegenerateBehavior: "new-node" | "overwrite";
    timeout: string;
    apiMode: string;
    streamImages: string;
    streamPartialImages: string;
    responseFormatB64Json: string;
    codexCli: string;
    systemPrompts: {
        image: string;
        video: string;
        text: string;
    };
    localChannels: LocalModelChannel[];
    publicChannels: Array<{ id?: string; protocol?: LocalModelChannel["protocol"]; name?: string; baseUrl?: string; models?: string[]; modelCapabilities?: ModelCapabilities; weight?: number; timeout?: number; enabled?: boolean; remark?: string }>;
    syncStorageConfig: boolean;
    syncWebDAVStorageConfig: boolean;
    activeChannelId: string;
    imageChannelId: string;
    videoChannelId: string;
    textChannelId: string;
};

export const CONFIG_STORE_KEY = "infinite-canvas:ai_config_store";
export type ModelCapability = "image" | "video" | "text";
export type ModelCapabilities = Partial<Record<string, ModelCapability>>;

export const defaultConfig: AiConfig = {
    channelMode: "local",
    baseUrl: "",
    apiKey: "",
    model: "",
    imageModel: "",
    videoModel: "",
    textModel: "",
    videoSeconds: "6",
    videoMode: "std",
    videoNegativePrompt: "",
    videoMultiShot: "false",
    videoShotType: "intelligence",
    videoMultiPrompt: [{ prompt: "", duration: "1" }],
    videoElementList: [{ name: "", description: "", references: [] }],
    vquality: "720",
    videoGenerateAudio: "true",
    videoWatermark: "false",
    videoCharacterOrientation: "video",
    systemPrompt: "",
    models: [],
    imageModels: [],
    videoModels: [],
    textModels: [],
    quality: "auto",
    size: "1:1",
    videoSize: "1280x720",
    count: "1",
    canvasImageCount: "1",
    nodeRegenerateBehavior: "new-node",
    timeout: "600",
    apiMode: "images",
    streamImages: "",
    streamPartialImages: "1",
    responseFormatB64Json: "",
    codexCli: "",
    systemPrompts: {
        image: "",
        video: "",
        text: "",
    },
    localChannels: [],
    publicChannels: [],
    syncStorageConfig: false,
    syncWebDAVStorageConfig: false,
    activeChannelId: "",
    imageChannelId: "",
    videoChannelId: "",
    textChannelId: "",
};

type ConfigStore = {
    config: AiConfig;
    sub2apiState: Sub2APIKeysPayload | null;
    publicSettings: AdminPublicSettings | null;
    isPublicSettingsLoading: boolean;
    isConfigOpen: boolean;
    shouldPromptContinue: boolean;
    updateConfig: <K extends keyof AiConfig>(key: K, value: AiConfig[K]) => void;
    applySub2APIPayload: (payload: Sub2APIKeysPayload) => void;
    loadPublicSettings: () => Promise<void>;
    isAiConfigReady: (config: AiConfig, model: string) => boolean;
    openConfigDialog: (shouldPromptContinue?: boolean) => void;
    setConfigDialogOpen: (isOpen: boolean) => void;
    clearPromptContinue: () => void;
};

function resolveEffectiveConfig(config: AiConfig, modelChannel: AdminPublicSettings["modelChannel"] | null) {
    const localChannels = normalizeLocalChannels(config);
    const models = normalizeModelList(localChannels.flatMap((channel) => channel.models));
    const imageModels = filterChannelModelsByCapability(localChannels, "image");
    const imageSelection = resolveImageSelection(config, localChannels);
    return {
        ...config,
        channelMode: "local" as const,
        localChannels,
        models,
        imageModels,
        videoModels: filterChannelModelsByCapability(localChannels, "video"),
        textModels: filterChannelModelsByCapability(localChannels, "text"),
        ...imageSelection,
        systemPrompts: { ...defaultConfig.systemPrompts, ...(modelChannel?.systemPrompts || {}), ...(config.systemPrompts || {}) },
        publicChannels: [],
    };
}

function validDefault(model: string, models: string[]) {
    return models.includes(model) ? model : "";
}

function imageModelsForChannel(channel: Pick<LocalModelChannel, "models" | "imageModels" | "protocol" | "modelCapabilities">) {
    return channel.imageModels ?? filterModelsByCapability(channel.models, "image", channel.protocol, channel.modelCapabilities);
}

function resolveImageSelection(config: AiConfig, channels: LocalModelChannel[]) {
    const imageKey = channels.find((channel) => channel.id === config.imageChannelId && imageModelsForChannel(channel).includes(config.imageModel));
    const activeKey = channels.find((channel) => channel.id === config.activeChannelId &&
        channel.id !== config.videoChannelId && channel.id !== config.textChannelId && imageModelsForChannel(channel).includes(config.model));
    const imageModel = imageKey ? config.imageModel : "";
    return {
        imageModel,
        imageChannelId: imageKey?.id || "",
        model: activeKey ? config.model : imageModel,
        activeChannelId: activeKey?.id || imageKey?.id || "",
    };
}

function preferredModel(models: string[], predicate: (model: string) => boolean) {
    return models.find(predicate) || "";
}

function isVideoModelName(model: string) {
    const value = model.toLowerCase();
    return (
        value === "wan2.2animate-v4-motion_retargeting" ||
        value.includes("video") ||
        value.includes("seedance") ||
        value.includes("sora") ||
        value.includes("veo") ||
        value.includes("kling") ||
        value.includes("hailuo") ||
        value.includes("minimax-h3") ||
        value.includes("skyreels") ||
        value.includes("happyhorse") ||
        value.includes("runway") ||
        value.includes("aleph") ||
        value.includes("vidu") ||
        value.includes("pixverse") ||
        value.includes("omni-flash") ||
        value.includes("gemini-omni-video") ||
        value.includes("veo3.1") ||
        value.includes("veo-3.1") ||
        value.includes("infinitalk") ||
        value.includes("wan2-5") ||
        value.includes("wan2.5") ||
        value.includes("wan2-6") ||
        value.includes("wan2.6") ||
        value.includes("wan2-7") ||
        value.includes("wan2.7") ||
        value.includes("wan2-7-r2v") ||
        value.includes("wan2.7-r2v") ||
        value.includes("wan2-7-videoedit") ||
        value.includes("wan2.7-videoedit") ||
        value.includes("wan/2-5") ||
        value.includes("wan/2-6") ||
        value.includes("wan/2-7-text-to-video") ||
        value.includes("wan/2-7-image-to-video") ||
        value.includes("wan/2-7-videoedit") ||
        value.includes("wan/2-7-r2v") ||
        (value.includes("sd") && !value.includes("sdxl")) ||
        (value.includes("grok-imagine") && (value.includes("/upscale") || value.includes("/extend")))
    );
}

function isImageModelName(model: string) {
    const value = model.toLowerCase();
    return !isVideoModelName(model) && !isAudioModelName(model) && (
        value.includes("image") ||
        value.includes("nano-banana") ||
        value.includes("seedream") ||
        value.includes("gpt-image") ||
        value.includes("cogview") ||
        value.includes("dall-e") ||
        value.includes("dalle") ||
        value.includes("imagen") ||
        value.includes("flux") ||
        value.includes("kontext") ||
        value.includes("4o-image") ||
        value.includes("4o image") ||
        value.includes("gpt-4o-image") ||
        value.includes("z-image") ||
        value.includes("qwen/image") ||
        value.includes("qwen2/image") ||
        value.includes("qwen/text-to-image") ||
        value.includes("qwen2/text-to-image") ||
        value.includes("ideogram") ||
        value.includes("recraft") ||
        value.includes("sdxl") ||
        value.includes("stable-diffusion") ||
        value.includes("midjourney") ||
        value.includes("wan2-7-image") ||
        value.includes("wan2.7-image") ||
        value.includes("wan/2-7-image") ||
        value.includes("topaz/image") ||
        value.includes("gemini-omni-character") ||
        (value.includes("grok-imagine") && !value.includes("video"))
    );
}

function isAudioModelName(model: string) {
    const value = model.toLowerCase();
    const base = value.split("/").pop() || value;
    return base === "tts" || value.includes("audio") || value.includes("tts") || value.includes("speech") || value.includes("voice") || value.includes("music") || value.includes("sound") || value.includes("elevenlabs") || value.includes("suno") || value.includes("lyrics") || value.includes("vocal") || value.includes("midi") || value.includes("wav");
}

function isTextModelName(model: string) {
    return !isImageModelName(model) && !isVideoModelName(model) && !isAudioModelName(model);
}

export function modelMatchesCapability(model: string, capability?: ModelCapability, protocol = "", modelCapabilities: ModelCapabilities = {}) {
    if (!capability) return true;
    if (Object.hasOwn(modelCapabilities, model)) return modelCapabilities[model] === capability;
    if (protocol === "autodl") {
        return capability === "video" && (model.startsWith("minimax_h3_") || model === "wan2.2animate-v4-motion_retargeting");
    }
    if (protocol === "gemini") {
        const value = model.toLowerCase();
        const video = /^models\/veo-|^veo-/.test(value);
        const audio = value.includes("tts");
        const image = !video && !audio && value.includes("image");
        if (capability === "video") return video;
        if (capability === "image") return image;
        return !video && !audio && !image;
    }
    if (capability === "image") return isImageModelName(model);
    if (capability === "video") return isVideoModelName(model);
    return isTextModelName(model);
}

export function filterModelsByCapability(models: string[], capability?: ModelCapability, protocol = "", modelCapabilities: ModelCapabilities = {}) {
    return capability ? models.filter((model) => modelMatchesCapability(model, capability, protocol, modelCapabilities)) : models;
}

export function filterChannelModelsByCapability(channels: Array<{ protocol?: LocalModelChannel["protocol"]; models: string[]; imageModels?: string[]; modelCapabilities?: ModelCapabilities }>, capability: ModelCapability, allowedModels?: string[]) {
    const allowed = allowedModels ? new Set(allowedModels) : null;
    return normalizeModelList(channels.flatMap((channel) =>
        capability === "image" && channel.imageModels ? channel.imageModels : filterModelsByCapability(channel.models, capability, channel.protocol || "", channel.modelCapabilities),
    )).filter((model) => !allowed || allowed.has(model));
}

export function selectableModelsByCapability(config: AiConfig, capability?: ModelCapability) {
    if (!capability) return config.models;
    const channels = config.channelMode === "remote" ? config.publicChannels.map((channel) => ({ ...channel, models: channel.models || [] })) : normalizeLocalChannels(config);
    return filterChannelModelsByCapability(channels, capability, config.models);
}

export function resolveModelForCapability(config: AiConfig, currentModel: string | undefined, capability: ModelCapability) {
    const selectableModels = selectableModelsByCapability(config, capability);
    if (capability === "image") {
        return (currentModel && validDefault(currentModel, selectableModels)) || validDefault(config.imageModel, selectableModels) || selectableModels[0] || "";
    }
    const configuredModel = capability === "video" ? config.videoModel : config.textModel;
    const fallbackModel = capability === "video" ? defaultConfig.videoModel : defaultConfig.textModel;
    const channels = config.channelMode === "remote" ? config.publicChannels : config.localChannels;
    const matches = (model: string | undefined) => Boolean(model && (selectableModels.length || channels.some((channel) => channel.models?.includes(model) && channel.modelCapabilities?.[model]) ? selectableModels.includes(model) : modelMatchesCapability(model, capability)));
    if (matches(currentModel)) return currentModel!;
    if (matches(configuredModel)) return configuredModel;
    return selectableModels[0] || (matches(fallbackModel) ? fallbackModel : "");
}

function isAiConfigReady(config: AiConfig, model: string) {
    const trimmed = model.trim();
    if (!trimmed || !useUserStore.getState().token) return false;
    const channel = localChannelForActiveModel({ ...config, model: trimmed });
    return Boolean(channel?.id?.startsWith(SUB2API_CHANNEL_PREFIX) && channel.models.includes(trimmed));
}

function buildSub2APILocalChannels(payload: Sub2APIKeysPayload): LocalModelChannel[] {
    return (payload.keys || [])
        .filter((key) => key.enabled && key.available)
        .map((key) => {
            return {
                id: key.channelId || formatSub2APIChannelId(key.id),
                protocol: (key.protocol || "openai") as ModelChannelProtocol,
                name: sub2APIKeyDisplayLabel(key),
                baseUrl: "sub2api://gateway",
                apiKey: "",
                models: Array.isArray(key.models) ? key.models : [],
                imageModels: key.imageModels,
            };
        });
}

export const useConfigStore = create<ConfigStore>()(
    persist(
        (set, get) => ({
            config: defaultConfig,
            sub2apiState: null,
            publicSettings: null,
            isPublicSettingsLoading: false,
            isConfigOpen: false,
            shouldPromptContinue: false,
            updateConfig: (key, value) =>
                set((state) => ({
                    config: {
                        ...state.config,
                        [key]: value,
                    },
                })),
            applySub2APIPayload: (payload) =>
                set((state) => {
                    const localChannels = buildSub2APILocalChannels(payload);
                    const models = normalizeModelList(localChannels.flatMap((ch) => ch.models));
                    const defaults = payload.defaults;
                    const imageChannelId = formatSub2APIChannelId(defaults.image?.keyId || 0);
                    const imageModel = defaults.image?.model || "";
                    return {
                        sub2apiState: payload,
                        config: {
                            ...state.config,
                            channelMode: "local",
                            baseUrl: "",
                            apiKey: "",
                            localChannels,
                            models,
                            imageModels: filterChannelModelsByCapability(localChannels, "image"),
                            videoModels: filterChannelModelsByCapability(localChannels, "video"),
                            textModels: filterChannelModelsByCapability(localChannels, "text"),
                            imageChannelId,
                            activeChannelId: imageChannelId,
                            imageModel,
                            model: imageModel,
                        },
                    };
                }),
            loadPublicSettings: async () => {
                if (get().isPublicSettingsLoading) return;
                set({ isPublicSettingsLoading: true });
                try {
                    set({ publicSettings: await apiGet<AdminPublicSettings>("/api/settings") });
                } finally {
                    set({ isPublicSettingsLoading: false });
                }
            },
            isAiConfigReady: (config, model) => isAiConfigReady(config, model),
            openConfigDialog: (shouldPromptContinue = false) => set({ isConfigOpen: true, shouldPromptContinue }),
            setConfigDialogOpen: (isConfigOpen) => set({ isConfigOpen }),
            clearPromptContinue: () => set({ shouldPromptContinue: false }),
        }),
        {
            name: CONFIG_STORE_KEY,
            partialize: (state) => ({ config: state.config }),
            merge: (persisted, current) => {
                const persistedState = (persisted || {}) as Partial<ConfigStore>;
                const {
                    imageWorkflowRef: _ignoredImageWorkflowRef,
                    videoWorkflowRef: _ignoredVideoWorkflowRef,
                    audioWorkflowRef: _ignoredAudioWorkflowRef,
                    workflowSyncTouched: _ignoredWorkflowSyncTouched,
                    publicChannels: _ignoredPublicChannels,
                    audioModel: retiredAudioModel,
                    audioChannelId: retiredAudioChannelId,
                    ...persistedConfig
                } = (persistedState.config || {}) as Partial<AiConfig> & Record<string, unknown>;
                const config = { ...defaultConfig, ...(persistedConfig as Partial<AiConfig>) };
                const localChannels = normalizeLocalChannels(config);
                const localModels = normalizeModelList(localChannels.flatMap((channel) => channel.models));
                const imageModels = filterChannelModelsByCapability(localChannels, "image");
                const imageSelection = resolveImageSelection({
                    ...config,
                    model: config.model === retiredAudioModel ? "" : config.model,
                    activeChannelId: config.activeChannelId === retiredAudioChannelId ? "" : config.activeChannelId,
                }, localChannels);
                return {
                    ...current,
                    config: {
                        ...config,
                        localChannels,
                        publicChannels: [],
                        models: localModels,
                        baseUrl: "",
                        apiKey: "",
                        videoChannelId: config.videoChannelId || "",
                        textChannelId: config.textChannelId || "",
                        ...imageSelection,
                        syncStorageConfig: config.syncStorageConfig === true,
                        syncWebDAVStorageConfig: config.syncWebDAVStorageConfig === true,
                        channelMode: "local",
                        videoModel: config.videoModel || "",
                        textModel: config.textModel || "",
                        systemPrompts: {
                            image: config.systemPrompts?.image || defaultConfig.systemPrompts.image,
                            video: config.systemPrompts?.video || defaultConfig.systemPrompts.video,
                            text: config.systemPrompts?.text || defaultConfig.systemPrompts.text,
                        },
                        videoSeconds: config.videoSeconds || "6",
                        videoMode: config.videoMode || "std",
                        videoNegativePrompt: config.videoNegativePrompt || "",
                        videoMultiShot: config.videoMultiShot || "false",
                        videoShotType: config.videoShotType || "intelligence",
                        videoMultiPrompt: Array.isArray(config.videoMultiPrompt) && config.videoMultiPrompt.length ? config.videoMultiPrompt : defaultConfig.videoMultiPrompt,
                        videoElementList: Array.isArray(config.videoElementList) && config.videoElementList.length ? config.videoElementList : defaultConfig.videoElementList,
                        vquality: config.vquality || "720",
                        videoGenerateAudio: config.videoGenerateAudio || defaultConfig.videoGenerateAudio,
                        videoWatermark: config.videoWatermark || "false",
                        videoCharacterOrientation: config.videoCharacterOrientation === "image" ? "image" : "video",
                        canvasImageCount: config.canvasImageCount || "1",
                        imageModels,
                        videoModels: filterChannelModelsByCapability(localChannels, "video"),
                        textModels: filterChannelModelsByCapability(localChannels, "text"),
                    },
                };
            },
        },
    ),
);

function normalizeModelList(models: string[]) {
    return Array.from(new Set((models || []).map((model) => model.trim()).filter(Boolean)));
}

export function useEffectiveConfig() {
    const config = useConfigStore((state) => state.config);
    const modelChannel = useConfigStore((state) => state.publicSettings?.modelChannel || null);
    return useMemo(() => resolveEffectiveConfig(config, modelChannel), [config, modelChannel]);
}

export function normalizeLocalChannels(config: Partial<AiConfig>): LocalModelChannel[] {
    const channels = Array.isArray(config.localChannels) ? config.localChannels : [];
    return channels
        .filter((channel) => Boolean(channel?.id?.startsWith(SUB2API_CHANNEL_PREFIX)))
        .map((channel, index) => ({
            id: channel.id,
            protocol: channel.protocol || "openai",
            name: typeof channel.name === "string" ? channel.name : `Key #${index + 1}`,
            baseUrl: "sub2api://gateway",
            apiKey: "",
            models: Array.isArray(channel.models) ? channel.models.filter(Boolean) : [],
            imageModels: channel.imageModels,
            modelCapabilities: channel.modelCapabilities || {},
        }));
}

export function channelIdForActiveModel(config: AiConfig) {
    const channels = normalizeLocalChannels(config);
    let firstImageKey = "";
    for (const channel of channels) {
        if (!imageModelsForChannel(channel).includes(config.model)) continue;
        if (channel.id === config.activeChannelId) return channel.id;
        if (!firstImageKey || channel.id === config.imageChannelId) firstImageKey = channel.id;
    }
    if (firstImageKey) return firstImageKey;
    if (config.activeChannelId && channels.some((channel) => channel.id === config.activeChannelId && channel.models?.includes(config.model))) {
        return config.activeChannelId;
    }
    const selectedChannelId = config.model === config.imageModel ? config.imageChannelId : config.model === config.videoModel ? config.videoChannelId : config.model === config.textModel ? config.textChannelId : "";
    if (selectedChannelId && channels.some((channel) => channel.id === selectedChannelId && channel.models?.includes(config.model))) {
        return selectedChannelId;
    }
    if (config.activeChannelId) return config.activeChannelId;
    if (selectedChannelId) return selectedChannelId;
    if (modelMatchesCapability(config.model, "image") && config.imageChannelId) return config.imageChannelId;
    if (modelMatchesCapability(config.model, "video") && config.videoChannelId) return config.videoChannelId;
    if (modelMatchesCapability(config.model, "text") && config.textChannelId) return config.textChannelId;
    return "";
}

export function localChannelForActiveModel(config: AiConfig) {
    const channels = normalizeLocalChannels(config);
    const preferredId = channelIdForActiveModel(config);
    return channels.find((channel) => channel.id === preferredId && channel.models.includes(config.model)) || channels.find((channel) => channel.models.includes(config.model)) || channels.find((channel) => channel.id === preferredId) || channels[0];
}

export function channelProtocolForConfig(config: AiConfig): LocalModelChannel["protocol"] {
    const channel = config.channelMode === "remote"
        ? config.publicChannels.find((item) => item.id === channelIdForActiveModel(config)) || config.publicChannels[0]
        : localChannelForActiveModel(config);
    return channel?.protocol || "openai";
}

