import { readSub2APIAuthToken } from "@/services/api/auth";
import { apiGet, apiPost } from "@/services/api/request";
import axios from "axios";
import { withBasePath } from "@/constant/env";

export const SUB2API_TOKEN_HEADER = "X-Sub2API-Token";
export const SUB2API_CHANNEL_PREFIX = "sub2api-key:";

export type Sub2APIDefaultItem = {
    keyId: number;
    model: string;
    reselectRequired?: boolean;
    invalidReason?: string;
};

export type Sub2APIDefaults = {
    image: Sub2APIDefaultItem;
    video: Sub2APIDefaultItem;
    text: Sub2APIDefaultItem;
    audio: Sub2APIDefaultItem;
};

export type Sub2APIKeyView = {
    id: number;
    channelId: string;
    name: string;
    groupId: number;
    groupName: string;
    platform: string;
    protocol: string;
    upstreamStatus: string;
    available: boolean;
    enabled: boolean;
    models: string[];
    audioModels: string[];
    lastSyncedAt: string;
    syncStale: boolean;
    syncError?: string;
};

export type Sub2APIKeysPayload = {
    keys: Sub2APIKeyView[];
    defaults: Sub2APIDefaults;
    syncRevision: number;
    upstreamTotal: number;
    listSyncError?: string;
    staleIgnored?: boolean;
};

export function formatSub2APIChannelId(keyId: number) {
    return keyId > 0 ? `${SUB2API_CHANNEL_PREFIX}${keyId}` : "";
}

export function parseSub2APIChannelId(channelId?: string | null) {
    const trimmed = (channelId || "").trim();
    if (!trimmed) return 0;
    const raw = trimmed.startsWith(SUB2API_CHANNEL_PREFIX) ? trimmed.slice(SUB2API_CHANNEL_PREFIX.length) : trimmed;
    const parsed = Number(raw);
    return Number.isInteger(parsed) && parsed > 0 ? parsed : 0;
}

export function sub2APIKeyDisplayLabel(key: Pick<Sub2APIKeyView, "name" | "groupName" | "platform">) {
    const groupPart = key.groupName?.trim() || key.platform?.trim() || "";
    return groupPart ? `${key.name} · ${groupPart}` : key.name;
}

export async function fetchSub2APIState(token: string) {
    return apiGet<Sub2APIKeysPayload>("/api/v1/sub2api/state", undefined, token);
}

export async function fetchSub2APIKeys(token: string, sub2apiToken = readSub2APIAuthToken()) {
    const response = await axios.request<{ code: number; data: Sub2APIKeysPayload; msg: string }>({
        url: withBasePath("/api/v1/sub2api/keys"),
        method: "GET",
        headers: {
            Authorization: `Bearer ${token}`,
            ...(sub2apiToken ? { [SUB2API_TOKEN_HEADER]: sub2apiToken } : {}),
        },
        validateStatus: () => true,
    });
    const payload = response.data;
    if (!payload || typeof payload !== "object") {
        throw new Error("读取 Sub2API API Key 列表失败");
    }
    if (response.status < 200 || response.status >= 300 || payload.code !== 0) {
        throw new Error(payload.msg || "读取 Sub2API API Key 列表失败");
    }
    return payload.data;
}

export async function enableSub2APIKeys(token: string, keyIds: number[], sub2apiToken = readSub2APIAuthToken()) {
    return apiPost<Sub2APIKeysPayload>("/api/v1/sub2api/keys/enable", { keyIds, token: sub2apiToken }, token);
}

export async function refreshSub2APIKeyModels(token: string, sub2apiToken = readSub2APIAuthToken()) {
    return apiPost<Sub2APIKeysPayload>("/api/v1/sub2api/keys/refresh", { token: sub2apiToken }, token);
}

export async function saveSub2APIDefaults(token: string, defaults: Sub2APIDefaults) {
    return apiPost<Sub2APIKeysPayload>("/api/v1/sub2api/defaults", defaults, token);
}
