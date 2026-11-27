import { apiGet, apiPost } from "@/services/api/request";
import type { AiConfig } from "@/stores/use-config-store";
import type { ChannelTranslation } from "@/lib/channel-parameter-translation";
import { toProviderPayload, type UserS3StorageProvider, type UserStorageProvider, type UserWebDAVStorageProvider } from "@/services/image-storage";

export type UserConfigPayload = {
    modelConfig?: Partial<AiConfig> & { channelTranslations?: ChannelTranslation[] };
    storageProvider?: {
        s3?: Partial<UserS3StorageProvider>;
        webdav?: Partial<UserWebDAVStorageProvider>;
    };
    imageHistory?: unknown;
    assetData?: unknown;
    syncCapabilities?: {
        userData?: boolean;
        assets?: boolean;
    };
};

export type StorageCapacityResult = {
    bytes: number;
    limitBytes: number;
    overLimit: boolean;
    checkedAt: string;
    providerName: string;
};

export async function fetchUserConfig(token: string) {
    return apiGet<UserConfigPayload>("/api/v1/user-config", undefined, token);
}

export async function syncUserModelConfig(token: string, config: AiConfig, channelTranslations?: ChannelTranslation[]) {
    return apiPost<UserConfigPayload>("/api/v1/user-config/model", { config: { ...config, ...(channelTranslations === undefined ? {} : { channelTranslations }) } }, token);
}

export type UserStorageProviders = {
    s3?: UserS3StorageProvider;
    webdav?: UserWebDAVStorageProvider;
};

export async function syncUserStorageProvider(token: string, provider: UserStorageProviders) {
    return apiPost<UserConfigPayload>("/api/v1/user-config/storage", {
        provider: {
            ...(provider.s3 ? { s3: toProviderPayload(provider.s3) } : {}),
            ...(provider.webdav ? { webdav: toProviderPayload(provider.webdav) } : {}),
        },
    }, token);
}

export async function measureUserStorageProvider(token: string, provider: UserStorageProvider) {
    return apiPost<StorageCapacityResult>("/api/v1/storage/measure", { provider: toProviderPayload(provider) }, token);
}

export async function fetchUserImageHistory<T>(token: string) {
    return apiGet<T>("/api/v1/user-data/image-history", undefined, token);
}

export async function syncUserImageHistory<T>(token: string, data: T) {
    return apiPost<T>("/api/v1/user-data/image-history", { data }, token);
}

export async function fetchUserAssetData<T>(token: string) {
    return apiGet<T>("/api/v1/user-data/assets", undefined, token);
}

export async function syncUserAssetData<T>(token: string, data: T) {
    return apiPost<T>("/api/v1/user-data/assets", { data }, token);
}
