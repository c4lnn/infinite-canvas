import { withBasePath } from "@/constant/env";
import { dataUrlToFile } from "@/lib/image-utils";
import { dataUrlToGeminiInlineData, isGeminiConfig } from "@/lib/gemini";
import { autoSyncImage, imageToDataUrl, resolveImageUrl, type UploadedImage } from "@/services/image-storage";
import { channelIdForActiveModel, channelProtocolForConfig, type AiConfig } from "@/stores/use-config-store";
import { useUserStore } from "@/stores/use-user-store";
import type { ReferenceImage } from "@/types/image";

function requireGenerationToken() {
    const token = useUserStore.getState().token;
    if (!token) throw new Error("请先登录后再使用生成服务");
    return token;
}

export type CanvasImageTask = {
    id: string;
    parent_task_id?: string;
    object?: string;
    source?: string;
    source_id?: string;
    node_id?: string;
    channelId?: string;
    userChannelId?: string;
    channelName?: string;
    model?: string;
    prompt?: string;
    status: "queued" | "processing" | "completed" | "failed" | string;
    progress?: number;
    url?: string;
    image_url?: string;
    image_urls?: string[];
    imageStorage?: Array<UploadedImage | null>;
    storageKey?: string;
    width?: number;
    height?: number;
    mimeType?: string;
    bytes?: number;
    started_at?: string;
    startedAt?: string;
    created_at?: string;
    createdAt?: string;
    completed_at?: string;
    error?: { message?: string };
    error_detail?: string;
};
export type CanvasImageTaskOptions = { nodeId?: string; source?: "canvas" | "image-workbench"; sourceId?: string; clientTaskId?: string; signal?: AbortSignal; onServerTask?: () => void };

export class ImageRequestError extends Error {
    detail?: string;

    constructor(message: string, detail?: unknown) {
        super(message);
        this.name = "ImageRequestError";
        this.detail = formatErrorDetail(detail);
    }
}

type ImageRequestParams = {
    n: number;
    quality: string;
    size?: string;
    streamPartialImages: number;
};

const QUALITY_BASE: Record<string, number> = {
    low: 1024,
    medium: 2048,
    high: 2880,
    standard: 1024,
    hd: 2048,
};
const QUALITY_ALIASES: Record<string, string> = {
    "1k": "low",
    "2k": "medium",
    "4k": "high",
};
const PROMPT_REWRITE_GUARD_PREFIX = "Use the following text as the complete prompt. Do not rewrite it:";

function normalizeQuality(quality: string) {
    const value = quality.trim().toLowerCase();
    if (!value || value === "auto") return "auto";
    const normalized = QUALITY_ALIASES[value] || value;
    return QUALITY_BASE[normalized] ? normalized : "auto";
}

function normalizeBoundedInteger(value: string | number, fallback: number, min: number, max: number) {
    const number = Math.floor(Math.abs(Number(value)));
    if (!Number.isFinite(number) || number < min) return fallback;
    return Math.max(min, Math.min(max, number));
}

function greatestCommonDivisor(a: number, b: number) {
    a = Math.round(a);
    b = Math.round(b);
    while (b) {
        const remainder = a % b;
        a = b;
        b = remainder;
    }
    return a;
}

function resolveSize(quality: string, ratio: string): string | undefined {
    const basePixels = QUALITY_BASE[quality];
    if (!basePixels || ratio === "auto" || !ratio) return undefined;

    const parts = ratio.split(":");
    if (parts.length !== 2) return undefined;
    const w = Number(parts[0]);
    const h = Number(parts[1]);
    if (!w || !h) return undefined;

    const a = greatestCommonDivisor(w, h);

    const unit = Math.round(Math.sqrt((basePixels * basePixels) / ((w / a) * (h / a))) / 16) * 16;
    return `${(w / a) * unit}x${(h / a) * unit}`;
}

function resolveRequestSize(quality: string | undefined, size: string) {
    const value = size.trim();
    if (!value || value === "auto") return undefined;
    if (/^\d+x\d+$/.test(value)) return value;
    // 用户只选了宽高比时,即使 quality=auto 也要折算成具体像素尺寸,避免 "1:1" 这种非法值发到 API。
    return resolveSize(quality && QUALITY_BASE[quality] ? quality : "low", value);
}

function createImageRequestParams(config: AiConfig): ImageRequestParams {
    const normalizedQuality = normalizeQuality(config.quality);
    const zhipu = isZhipuImageModel(config.model);
    const quality = zhipu ? normalizeZhipuImageQuality(config.model, normalizedQuality) : normalizedQuality;
    return {
        n: normalizeBoundedInteger(config.count, 1, 1, 15),
        quality,
        size: resolveRequestSize(quality, config.size),
        streamPartialImages: normalizeBoundedInteger(config.streamPartialImages, 1, 0, 3),
    };
}

function isGrokImageModel(model: string) {
    return model.trim().toLowerCase().startsWith("grok-imagine-image");
}

function isGrok2APIImageConfig(config: AiConfig) {
    return channelProtocolForConfig(config) === "grok2api" && isGrokImageModel(config.model);
}

function isZhipuImageModel(model: string) {
    const value = model.trim().toLowerCase();
    return value === "glm-image" || value.startsWith("cogview-");
}

function normalizeZhipuImageQuality(model: string, quality: string) {
    if (model.trim().toLowerCase() === "glm-image") return "hd";
    if (quality === "auto") return quality;
    return quality === "high" || quality === "hd" ? "hd" : "standard";
}

function applyImageGenerationParams(body: Record<string, unknown>, config: AiConfig, params: ImageRequestParams, operation: "generation" | "edit" = "generation") {
    const model = config.model.trim().toLowerCase();
    const zhipu = isZhipuImageModel(model);
    if (zhipu) {
        if (params.size) body.size = params.size;
        if (params.quality !== "auto") body.quality = params.quality;
        return;
    }

    const grok = isGrok2APIImageConfig(config) && (operation === "edit" || !model.includes("edit"));
    if (grok) {
        const size = config.size.trim().toLowerCase();
        if (size && size !== "auto") {
            const match = size.match(/^(\d+)x(\d+)$/);
            if (match) {
                const width = Number(match[1]);
                const height = Number(match[2]);
                const divisor = greatestCommonDivisor(width, height);
                body.aspect_ratio = `${width / divisor}:${height / divisor}`;
            } else {
                body.aspect_ratio = size;
            }
        }
        if (params.quality !== "auto") {
            body.resolution = operation === "edit" && model.includes("edit") ? "1k" : QUALITY_BASE[params.quality] > 1024 ? "2k" : "1k";
        }
        return;
    }

    if (params.size) body.size = params.size;
    if (params.quality && !config.codexCli) body.quality = params.quality;
}

function applyImageGenerationOptions(body: Record<string, unknown>, config: AiConfig, params: ImageRequestParams) {
    if (isZhipuImageModel(config.model)) return;
    if (params.n > 1) body.n = params.n;
    if (config.responseFormatB64Json) body.response_format = "b64_json";
    if (config.streamImages) {
        body.stream = true;
        body.partial_images = params.streamPartialImages;
    }
}

function assertImageReferencesSupported(model: string, references: ReferenceImage[]) {
    if (references.length && isZhipuImageModel(model)) throw new ImageRequestError("智谱 GLM-Image 和 CogView 仅支持文生图");
}

async function fetchErrorDetail(response: Response, fallback: string) {
    try {
        const text = await response.text();
        if (!text.trim()) return { message: `${fallback}：${response.status}`, detail: `${response.status} ${response.statusText}` };
        try {
            const payload = JSON.parse(text) as { error?: { message?: string }; msg?: string; message?: string };
            return { message: payload.msg || payload.error?.message || payload.message || `${fallback}：${response.status}`, detail: payload };
        } catch {
            return { message: text.trim() || `${fallback}：${response.status}`, detail: text };
        }
    } catch {
        return { message: `${fallback}：${response.status}`, detail: `${response.status} ${response.statusText}` };
    }
}

function formatErrorDetail(detail: unknown) {
    if (detail == null) return "";
    if (typeof detail === "string") return detail;
    try {
        return JSON.stringify(detail, null, 2);
    } catch {
        return String(detail);
    }
}

function withSystemPrompt(config: AiConfig, prompt: string) {
    const systemPrompt = (config.systemPrompts.image || config.systemPrompt).trim();
    return systemPrompt ? `${systemPrompt}\n\n${prompt}` : prompt;
}

function withPromptGuard(config: AiConfig, prompt: string) {
    return config.codexCli ? `${PROMPT_REWRITE_GUARD_PREFIX}\n${prompt}` : prompt;
}

async function createGrokImageEditBody(config: AiConfig, prompt: string, references: ReferenceImage[], params: ImageRequestParams) {
    const body: Record<string, unknown> = {
        model: config.model,
        prompt: withPromptGuard(config, withSystemPrompt(config, prompt)),
        images: await Promise.all(references.map(async (image) => ({ url: await imageToDataUrl(image) }))),
    };
    if (params.n > 1) body.n = params.n;
    applyImageGenerationParams(body, config, params, "edit");
    if (config.responseFormatB64Json) body.response_format = "b64_json";
    if (config.streamImages) {
        body.stream = true;
        body.partial_images = params.streamPartialImages;
    }
    return body;
}

function createResponsesImageTool(config: AiConfig, params: ImageRequestParams, isEdit: boolean) {
    const tool: Record<string, unknown> = {
        type: "image_generation",
        action: isEdit ? "edit" : "generate",
        size: params.size || "auto",
    };
    if (params.quality && !config.codexCli) tool.quality = params.quality;
    if (config.streamImages) tool.partial_images = params.streamPartialImages;
    return tool;
}

function createResponsesInput(config: AiConfig, prompt: string, inputImageDataUrls: string[]) {
    const text = config.codexCli ? `${PROMPT_REWRITE_GUARD_PREFIX}\n${prompt}` : prompt;
    if (!inputImageDataUrls.length) return text;
    return [
        {
            role: "user",
            content: [
                { type: "input_text", text },
                ...inputImageDataUrls.map((dataUrl) => ({
                    type: "input_image",
                    image_url: dataUrl,
                })),
            ],
        },
    ];
}

function createChatImageBody(config: AiConfig, prompt: string, inputImageDataUrls: string[], params: ImageRequestParams) {
    const image = geminiImageSettings(config.model, config.quality, config.size, params.size);
    const imageConfig = {
        ...(image.aspectRatio ? { aspect_ratio: image.aspectRatio } : {}),
        ...(image.imageSize ? { image_size: image.imageSize } : {}),
    };
    const text = withPromptGuard(config, withSystemPrompt(config, prompt));
    return {
        model: config.model,
        messages: [{
            role: "user",
            content: inputImageDataUrls.length
                ? [{ type: "text", text }, ...inputImageDataUrls.map((url) => ({ type: "image_url", image_url: { url } }))]
                : text,
        }],
        modalities: ["image", "text"],
        ...(Object.keys(imageConfig).length ? { image_config: imageConfig } : {}),
        stream: false,
    };
}

async function syncCanvasImageTask(task: CanvasImageTask): Promise<CanvasImageTask> {
    if (!["completed", "complete", "done", "succeeded", "success"].includes((task.status || "").toLowerCase())) return task;
    const urls = [...new Set([...(task.image_urls || []), task.image_url || task.url || ""].map((url) => url.trim()).filter(Boolean))];
    const imageStorage = await Promise.all(urls.map((url, index) => autoSyncImage(url, `${task.id}:${task.started_at}:${index}`, index === 0 ? task.storageKey : undefined)));
    if (!imageStorage.some(Boolean)) return task;
    const syncedUrls = urls.map((url, index) => imageStorage[index]?.url || url);
    const stored = imageStorage[0];
    return { ...task, ...(stored ? { storageKey: stored.storageKey, bytes: stored.bytes, mimeType: stored.mimeType } : {}), url: syncedUrls[0], image_url: syncedUrls[0], ...(task.image_urls?.length ? { image_urls: syncedUrls } : {}), imageStorage };
}

export async function createCanvasImageTask(config: AiConfig, prompt: string, references: ReferenceImage[], options: CanvasImageTaskOptions = {}): Promise<CanvasImageTask> {
    const token = requireGenerationToken();
    const singleImageConfig = { ...config, channelMode: "local" as const, count: "1" };
    const request = await createCanvasImageTaskRequest(singleImageConfig, prompt, references, createImageRequestParams(singleImageConfig), options, token);
    options.signal?.throwIfAborted();
    options.onServerTask?.();
    const response = await fetch(withBasePath("/api/v1/canvas/image-tasks"), request);
    if (!response.ok) {
        const error = await fetchErrorDetail(response, "图片任务创建失败");
        throw new ImageRequestError(error.message, error.detail);
    }
    const payload = (await response.json()) as { code?: number; msg?: string; data?: CanvasImageTask };
    if (payload.code !== 0 || !payload.data) throw new ImageRequestError(payload.msg || "图片任务创建失败", payload);
    void useUserStore.getState().hydrateUser();
    return syncCanvasImageTask(payload.data);
}

export async function pollCanvasImageTaskStatus(taskId: string, signal?: AbortSignal): Promise<CanvasImageTask> {
    const token = requireGenerationToken();
    const response = await fetch(withBasePath(`/api/v1/canvas/image-tasks/${encodeURIComponent(taskId)}`), {
        signal,
        headers: { Authorization: `Bearer ${token}` },
    });
    if (!response.ok) {
        const error = await fetchErrorDetail(response, "读取图片任务失败");
        throw new ImageRequestError(error.message, error.detail);
    }
    const payload = (await response.json()) as { code?: number; msg?: string; data?: CanvasImageTask };
    if (payload.code !== 0 || !payload.data) throw new ImageRequestError(payload.msg || "读取图片任务失败", payload);
    return syncCanvasImageTask(payload.data);
}

async function createCanvasImageTaskRequest(config: AiConfig, prompt: string, references: ReferenceImage[], params: ImageRequestParams, options: CanvasImageTaskOptions, token: string): Promise<RequestInit> {
    assertImageReferencesSupported(config.model, references);
    const taskChannelId = channelIdForActiveModel(config);
    const tokenHeaders = { Authorization: `Bearer ${token}` };
    const jsonHeaders = { ...tokenHeaders, "Content-Type": "application/json" };
    const meta = { nodeId: options.nodeId || "", source: options.source || "canvas", sourceId: options.sourceId || "", clientTaskId: options.clientTaskId || "", prompt, channelId: taskChannelId };
    if (isGeminiConfig(config)) {
        const body = await createGeminiImageBody(config, prompt, references, params);
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: references.length ? "/images/edits" : "/images/generations", ...meta, request: body }),
        };
    }
    if (references.length && isAgnesImageModel(config.model)) {
        const imageUrls = await Promise.all(
            references.map(async (ref) => {
                const resolvedUrl = await resolveImageUrl(ref.storageKey, "");
                for (const url of [ref.dataUrl, ref.url, resolvedUrl]) {
                    const publicUrl = publicHttpUrl(url);
                    if (publicUrl) return publicUrl;
                }
                return imageToDataUrl(ref);
            }),
        );
        const body: Record<string, unknown> = {
            model: config.model,
            prompt: withPromptGuard(config, withSystemPrompt(config, prompt)),
            extra_body: { image: imageUrls },
        };
        applyAgnesImageSize(body, config, params);
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: "/images/generations", ...meta, request: body }),
        };
    }
    if (config.apiMode === "chat" && !isZhipuImageModel(config.model)) {
        const inputImageDataUrls = references.length ? await Promise.all(references.map((image) => imageToDataUrl(image))) : [];
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: "/chat/completions", ...meta, request: createChatImageBody(config, prompt, inputImageDataUrls, params) }),
        };
    }
    if (config.apiMode === "responses" && !isZhipuImageModel(config.model)) {
        const inputImageDataUrls = references.length ? await Promise.all(references.map((image) => imageToDataUrl(image))) : [];
        const body: Record<string, unknown> = {
            model: config.model,
            input: createResponsesInput(config, withSystemPrompt(config, prompt), inputImageDataUrls),
            tools: [createResponsesImageTool(config, params, inputImageDataUrls.length > 0)],
            tool_choice: "required",
        };
        if (config.streamImages) body.stream = true;
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: "/responses", ...meta, request: body }),
        };
    }
    if (references.length && isGrok2APIImageConfig(config)) {
        const body = await createGrokImageEditBody(config, prompt, references, params);
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: "/images/edits", ...meta, request: body }),
        };
    }
    if (references.length) {
        const formData = new FormData();
        formData.set("_canvas_endpoint", "/images/edits");
        formData.set("_canvas_source", meta.source);
        formData.set("_canvas_node_id", meta.nodeId);
        formData.set("_canvas_source_id", meta.sourceId);
        formData.set("_canvas_task_id", meta.clientTaskId);
        formData.set("_canvas_prompt", meta.prompt);
        if (meta.channelId) formData.set("_canvas_channel_id", meta.channelId);
        formData.set("model", config.model);
        formData.set("prompt", withPromptGuard(config, withSystemPrompt(config, prompt)));
        if (params.n > 1) formData.set("n", String(params.n));
        if (params.quality && !config.codexCli) formData.set("quality", params.quality);
        if (config.responseFormatB64Json) formData.set("response_format", "b64_json");
        if (config.streamImages) {
            formData.set("stream", "true");
            formData.set("partial_images", String(params.streamPartialImages));
        }
        if (params.size) formData.set("size", params.size);
        const files = await Promise.all(references.map(async (image) => dataUrlToFile({ ...image, dataUrl: await imageToDataUrl(image) })));
        files.forEach((file) => formData.append("image", file));
        return { method: "POST", headers: tokenHeaders, body: formData };
    }
    if (isAgnesImageModel(config.model)) {
        const body: Record<string, unknown> = {
            model: config.model,
            prompt: withPromptGuard(config, withSystemPrompt(config, prompt)),
        };
        applyAgnesImageSize(body, config, params);
        return {
            method: "POST",
            headers: jsonHeaders,
            body: JSON.stringify({ endpoint: "/images/generations", ...meta, request: body }),
        };
    }
    const body: Record<string, unknown> = {
        model: config.model,
        prompt: withPromptGuard(config, withSystemPrompt(config, prompt)),
    };
    applyImageGenerationParams(body, config, params);
    applyImageGenerationOptions(body, config, params);
    return {
        method: "POST",
        headers: jsonHeaders,
        body: JSON.stringify({ endpoint: "/images/generations", ...meta, request: body }),
    };
}

async function createGeminiImageBody(config: AiConfig, prompt: string, references: ReferenceImage[], params: ImageRequestParams) {
    const image = geminiImageSettings(config.model, config.quality, config.size, params.size);
    const parts: Array<Record<string, unknown>> = [{ text: withPromptGuard(config, prompt) }];
    const dataUrls = await Promise.all(references.map(imageToDataUrl));
    parts.push(...dataUrls.map(dataUrlToGeminiInlineData));
    const systemPrompt = (config.systemPrompts.image || config.systemPrompt).trim();
    return {
        model: config.model,
        ...(systemPrompt ? { systemInstruction: { parts: [{ text: systemPrompt }] } } : {}),
        contents: [{ role: "user", parts }],
        generationConfig: { responseModalities: ["TEXT", "IMAGE"], imageConfig: image },
    };
}

function geminiImageSettings(model: string, quality: string, size: string, resolvedSize?: string) {
    const aspectRatio = normalizeGeminiImageRatio(size);
    const normalizedQuality = quality.trim().toLowerCase();
    const preset = `${size} ${resolvedSize || ""}`.toLowerCase();
    const imageSize = normalizedQuality === "low" ? "1K" : normalizedQuality === "medium" ? "2K" : normalizedQuality === "high" ? "4K" : preset.includes("6272x2688") || preset.includes("3840x2160") || preset.includes("2160x3840") ? "4K" : preset.includes("2048x") || preset.includes("3136x1344") ? "2K" : "";
    return {
        ...(aspectRatio ? { aspectRatio } : {}),
        ...(!model.toLowerCase().includes("2.5") && imageSize ? { imageSize } : {}),
    };
}

function normalizeGeminiImageRatio(value: string) {
    const normalized = value.trim().toLowerCase();
    const exact: Record<string, string> = {
        "1:1": "1:1", "2048x2048": "1:1", "3:2": "3:2", "2:3": "2:3", "4:3": "4:3", "3:4": "3:4",
        "16:9": "16:9", "2048x1152": "16:9", "3840x2160": "16:9", "9:16": "9:16", "1152x2048": "9:16", "2160x3840": "9:16",
        "21:9": "21:9", "3136x1344": "21:9", "6272x2688": "21:9",
    };
    if (exact[normalized]) return exact[normalized];
    if (normalized === "auto") return "";
    const dimensions = normalized.match(/^(\d+)x(\d+)$/);
    if (!dimensions) return "1:1";
    const ratio = Number(dimensions[1]) / Number(dimensions[2]);
    const ratios: Array<[string, number]> = [["1:1", 1], ["3:2", 1.5], ["2:3", 2 / 3], ["4:3", 4 / 3], ["3:4", 3 / 4], ["16:9", 16 / 9], ["9:16", 9 / 16], ["21:9", 21 / 9]];
    return ratios.reduce((best, current) => Math.abs(current[1] - ratio) < Math.abs(best[1] - ratio) ? current : best)[0];
}

function isAgnesImageModel(model: string) {
    const m = model.toLowerCase().replace(/[\s_]+/g, "-");
    return m.startsWith("agnes-image") || m.startsWith("agens-image");
}

function isAgnesImage21Model(model: string) {
    const m = model.toLowerCase().replace(/[\s_]+/g, "-");
    return m.startsWith("agnes-image-2.1") || m.startsWith("agnes-image-2.5");
}

function normalizeAgnesImage21Ratio(value: string) {
    const ratio = value.trim().toLowerCase();
    if (["1:1", "3:4", "4:3", "16:9", "9:16", "2:3", "3:2", "21:9"].includes(ratio)) {
        return ratio;
    }
    if (ratio === "2048x2048") return "1:1";
    if (ratio === "2048x1152" || ratio === "3840x2160") return "16:9";
    if (ratio === "1152x2048" || ratio === "2160x3840") return "9:16";
    if (ratio === "3136x1344" || ratio === "6272x2688") return "21:9";
    return "1:1";
}

function applyAgnesImageSize(
    body: Record<string, unknown>,
    config: AiConfig,
    params: ImageRequestParams,
) {
    if (!isAgnesImage21Model(config.model)) {
        if (params.size) body.size = params.size;
        return;
    }
    body.size = ({
        auto: "1K",
        low: "2K",
        medium: "3K",
        high: "4K",
    } as Record<string, string>)[params.quality] || "1K";
    body.ratio = normalizeAgnesImage21Ratio(config.size);
}

function publicHttpUrl(value?: string) {
    if (!value || value.startsWith("blob:") || value.startsWith("data:")) return "";
    try {
        const url = new URL(value, typeof window === "undefined" ? undefined : window.location.origin);
        if (!["http:", "https:"].includes(url.protocol)) return "";
        if (["localhost", "127.0.0.1", "::1"].includes(url.hostname)) return "";
        return url.href;
    } catch {
        return "";
    }
}

export async function listCanvasImageTasks(sources: Array<"image-workbench" | "canvas"> = []) {
    const token = useUserStore.getState().token;
    if (!token) return [];
    const query = sources.length ? `?${sources.map((source) => `source=${encodeURIComponent(source)}`).join("&")}` : "";
    const response = await fetch(withBasePath(`/api/v1/canvas/image-tasks${query}`), {
        headers: { Authorization: `Bearer ${token}` },
    });
    if (!response.ok) {
        const error = await fetchErrorDetail(response, "读取图片任务失败");
        throw new ImageRequestError(error.message, error.detail);
    }
    const payload = (await response.json()) as { code?: number; msg?: string; data?: CanvasImageTask[] };
    if (payload.code !== 0 || !Array.isArray(payload.data)) throw new ImageRequestError(payload.msg || "读取图片任务失败", payload);
    return payload.data;
}

export async function batchCanvasImageTaskStatus(ids: string[]) {
    const taskIds = Array.from(new Set(ids.map((id) => id.trim()).filter(Boolean)));
    const token = useUserStore.getState().token;
    if (!token || !taskIds.length) return [];
    const response = await fetch(withBasePath("/api/v1/canvas/image-tasks/status"), {
        method: "POST",
        headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
        body: JSON.stringify({ ids: taskIds }),
    });
    if (!response.ok) {
        const error = await fetchErrorDetail(response, "读取图片任务失败");
        throw new ImageRequestError(error.message, error.detail);
    }
    const payload = (await response.json()) as { code?: number; msg?: string; data?: CanvasImageTask[] };
    if (payload.code !== 0 || !Array.isArray(payload.data)) throw new ImageRequestError(payload.msg || "读取图片任务失败", payload);
    return Promise.all(payload.data.map((task) => syncCanvasImageTask(task)));
}

export async function deleteCanvasImageTask(task?: CanvasImageTask | null) {
    const token = useUserStore.getState().token;
    if (!token || !task?.id) return;
    const response = await fetch(withBasePath(`/api/v1/canvas/image-tasks/${encodeURIComponent(task.id)}`), {
        method: "DELETE",
        headers: { Authorization: `Bearer ${token}` },
    });
    if (!response.ok) {
        const error = await fetchErrorDetail(response, "删除图片任务失败");
        throw new ImageRequestError(error.message, error.detail);
    }
    const payload = (await response.json()) as { code?: number; msg?: string };
    if (payload.code !== 0) throw new ImageRequestError(payload.msg || "删除图片任务失败", payload);
}
