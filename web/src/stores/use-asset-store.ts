"use client";

import { create } from "zustand";
import { persist, type PersistStorage, type StorageValue } from "zustand/middleware";

import { nanoid } from "nanoid";
import { localForageStorage, readScopedStorageValues, scopedUserStorageKey, waitForUserStoreReady } from "@/lib/localforage-storage";
import { cleanupUnusedImages, collectImageStorageKeys, resolveImageUrl, uploadImage } from "@/services/image-storage";
import { cleanupUnusedMedia, collectMediaStorageKeys, resolveMediaUrl } from "@/services/file-storage";
import { fetchUserAssetData, syncUserAssetData } from "@/services/api/user-config";
import { useUserStore } from "@/stores/use-user-store";

export type AssetKind = "text" | "image" | "video" | "audio";
export type TextAsset = AssetBase<"text"> & { data: { content: string } };
export type ImageAsset = AssetBase<"image"> & { data: { dataUrl: string; storageKey?: string; width: number; height: number; bytes: number; mimeType: string } };
export type VideoAsset = AssetBase<"video"> & { data: { url: string; storageKey?: string; width: number; height: number; bytes: number; mimeType: string } };
export type AudioAsset = AssetBase<"audio"> & { data: { url: string; storageKey?: string; bytes?: number; mimeType: string; durationMs?: number } };
export type Asset = TextAsset | ImageAsset | VideoAsset | AudioAsset;

type AssetBase<T extends AssetKind> = {
    id: string;
    kind: T;
    title: string;
    coverUrl: string;
    tags: string[];
    category?: string;
    source?: string;
    createdAt: string;
    updatedAt: string;
    metadata?: Record<string, unknown>;
};

type AssetStore = {
    assets: Asset[];
    addAsset: (asset: Omit<Asset, "id" | "createdAt" | "updatedAt">) => string;
    updateAsset: (id: string, patch: Partial<Omit<Asset, "id" | "createdAt">>) => void;
    removeAsset: (id: string) => void;
    hydrateAccountAssets: (token: string, syncEnabled?: boolean) => Promise<void>;
    syncAccountAssets: (token: string) => Promise<void>;
    stopAccountAssetSync: () => void;
    cleanupImages: (extra?: unknown, storageKeys?: ReadonlyMap<string, string>, ownerToken?: string) => void;
};

export const ASSET_STORE_KEY = "infinite-canvas:asset_store";
const CANVAS_SCOPED_PREFIX = "infinite-canvas:canvas_store:";
const ASSET_SCOPED_PREFIX = `${ASSET_STORE_KEY}:`;
let assetAccountRevision = 0;
let activeAssetAccountId = "";
let hydratedLocalAccountId = "";
let activeAssetSyncToken = "";
let accountAssetSyncEnabled = false;
let isHydratingAccountAssets = false;
let syncTimer: number | null = null;
let activeAssetHydration: {
    revision: number;
    accountId: string;
    token: string;
    promise: Promise<StorageValue<AssetStore> | null>;
} | null = null;

type AssetSnapshot = { assets: Asset[] };

function isActiveAssetSession(revision: number, accountId: string, token: string) {
    const current = useUserStore.getState();
    return (
        revision === assetAccountRevision &&
        Boolean(accountId) &&
        Boolean(token) &&
        current.user?.id === accountId &&
        current.token === token
    );
}

function resetAssetAccountState() {
    assetAccountRevision += 1;
    activeAssetAccountId = "";
    hydratedLocalAccountId = "";
    activeAssetSyncToken = "";
    accountAssetSyncEnabled = false;
    isHydratingAccountAssets = false;
    activeAssetHydration = null;
    if (syncTimer) {
        window.clearTimeout(syncTimer);
        syncTimer = null;
    }
}

async function resolveStoredAsset(asset: Asset): Promise<Asset> {
    if (asset.kind === "video" && asset.data.storageKey) return { ...asset, data: { ...asset.data, url: await resolveMediaUrl(asset.data.storageKey, asset.data.url) } };
    if (asset.kind === "audio" && asset.data.storageKey) return { ...asset, data: { ...asset.data, url: await resolveMediaUrl(asset.data.storageKey, asset.data.url) } };
    if (asset.kind !== "image") return asset;
    if (asset.data.storageKey)
        return {
            ...asset,
            coverUrl: asset.coverUrl.startsWith("blob:") ? await resolveImageUrl(asset.data.storageKey, asset.coverUrl) : asset.coverUrl,
            data: { ...asset.data, dataUrl: await resolveImageUrl(asset.data.storageKey, asset.data.dataUrl) },
        };
    if (!asset.data.dataUrl.startsWith("data:image/")) return asset;
    const image = await uploadImage(asset.data.dataUrl);
    return { ...asset, coverUrl: asset.coverUrl.startsWith("data:image/") ? image.url : asset.coverUrl, data: { ...asset.data, dataUrl: image.url, storageKey: image.storageKey, bytes: image.bytes, mimeType: image.mimeType } };
}

const assetStorage: PersistStorage<AssetStore> = {
    getItem: async () => {
        await waitForUserStoreReady();
        const userState = useUserStore.getState();
        const accountId = userState.user?.id || "";
        const token = userState.token;
        const revision = assetAccountRevision;
        const storageKey = scopedUserStorageKey(ASSET_STORE_KEY, accountId);
        if (!storageKey || !token) return null;

        if (
            activeAssetHydration &&
            activeAssetHydration.revision === revision &&
            activeAssetHydration.accountId === accountId &&
            activeAssetHydration.token === token
        ) {
            return activeAssetHydration.promise;
        }

        const promise = (async (): Promise<StorageValue<AssetStore> | null> => {
            const value = await localForageStorage.getItem(storageKey);
            if (!isActiveAssetSession(revision, accountId, token)) return null;
            if (!value) {
                hydratedLocalAccountId = accountId;
                return { state: { assets: [] as Asset[] }, version: 0 } as StorageValue<AssetStore>;
            }
            const parsed = JSON.parse(value) as StorageValue<AssetStore>;
            const assets = await Promise.all((Array.isArray(parsed?.state?.assets) ? parsed.state.assets : []).map(resolveStoredAsset));
            if (!isActiveAssetSession(revision, accountId, token)) return null;
            hydratedLocalAccountId = accountId;
            return { state: { assets }, version: parsed?.version ?? 0 } as StorageValue<AssetStore>;
        })();

        activeAssetHydration = { revision, accountId, token, promise };
        try {
            return await promise;
        } finally {
            if (activeAssetHydration?.promise === promise) {
                activeAssetHydration = null;
            }
        }
    },
    setItem: (_name, value) => {
        const userState = useUserStore.getState();
        const accountId = userState.user?.id || "";
        const storageKey = scopedUserStorageKey(ASSET_STORE_KEY, accountId);
        if (!storageKey || !userState.token || hydratedLocalAccountId !== accountId) return Promise.resolve();
        return localForageStorage.setItem(storageKey, JSON.stringify(value));
    },
    removeItem: () => {
        const storageKey = scopedUserStorageKey(ASSET_STORE_KEY, useUserStore.getState().user?.id);
        return storageKey ? localForageStorage.removeItem(storageKey) : Promise.resolve();
    },
};

export const useAssetStore = create<AssetStore>()(
    persist(
        (set, get) => ({
            assets: [],
            addAsset: (asset) => {
                const now = new Date().toISOString();
                const id = nanoid();
                set((state) => ({ assets: [{ ...asset, id, createdAt: now, updatedAt: now } as Asset, ...state.assets] }));
                scheduleAssetSync(get);
                return id;
            },
            updateAsset: (id, patch) =>
                set((state) => {
                    const assets = state.assets.map((asset) => (asset.id === id ? ({ ...asset, ...patch, updatedAt: new Date().toISOString() } as Asset) : asset));
                    window.setTimeout(() => scheduleAssetSync(get), 0);
                    return { assets };
                }),
            removeAsset: (id) =>
                set((state) => {
                    const deletedAsset = state.assets.find((asset) => asset.id === id);
                    const assets = state.assets.filter((asset) => asset.id !== id);
                    const userState = useUserStore.getState();
                    const ownerToken = userState.token;
                    const ownerAccountId = userState.user?.id || "";
                    const revision = assetAccountRevision;

                    if (deletedAsset && deletedAsset.kind !== "text" && deletedAsset.data.storageKey) {
                        const key = deletedAsset.data.storageKey;
                        window.setTimeout(async () => {
                            if (revision !== assetAccountRevision || useUserStore.getState().token !== ownerToken || useUserStore.getState().user?.id !== ownerAccountId) {
                                return;
                            }
                            const { useCanvasStore } = await import("@/app/(user)/canvas/stores/use-canvas-store");
                            const usedKeys = new Set<string>();
                            assets.forEach((a) => {
                                if (a.kind !== "text" && a.data.storageKey) usedKeys.add(a.data.storageKey);
                            });
                            const projects = useCanvasStore.getState().projects;
                            collectImageStorageKeys(projects, usedKeys);
                            collectMediaStorageKeys(projects, usedKeys);

                            // 保留同浏览器下其他账号本地缓存仍在引用的 storageKey，避免切号后物理删除误伤。
                            const otherAccountRecords = await readScopedStorageValues([CANVAS_SCOPED_PREFIX, ASSET_SCOPED_PREFIX]);
                            collectImageStorageKeys(otherAccountRecords, usedKeys);
                            collectMediaStorageKeys(otherAccountRecords, usedKeys);

                            try {
                                const localforage = (await import("localforage")).default;
                                const imageLogStore = localforage.createInstance({ name: "infinite-canvas", storeName: "image_generation_logs" });
                                await imageLogStore.iterate((log: any) => {
                                    if (log) {
                                        if (Array.isArray(log.images)) {
                                            log.images.forEach((img: any) => {
                                                if (img && img.storageKey) usedKeys.add(img.storageKey);
                                            });
                                        }
                                        if (Array.isArray(log.references)) {
                                            log.references.forEach((ref: any) => {
                                                if (ref && ref.storageKey) usedKeys.add(ref.storageKey);
                                            });
                                        }
                                    }
                                });
                            } catch (e) {
                                console.error("Error iterating image_generation_logs", e);
                            }

                            try {
                                const localforage = (await import("localforage")).default;
                                const videoLogStore = localforage.createInstance({ name: "infinite-canvas", storeName: "video_generation_logs" });
                                await videoLogStore.iterate((log: any) => {
                                    if (log) {
                                        if (log.video && log.video.storageKey) {
                                            usedKeys.add(log.video.storageKey);
                                        }
                                        if (Array.isArray(log.references)) {
                                            log.references.forEach((ref: any) => {
                                                if (ref && ref.storageKey) usedKeys.add(ref.storageKey);
                                            });
                                        }
                                    }
                                });
                            } catch (e) {
                                console.error("Error iterating video_generation_logs", e);
                            }

                            if (revision !== assetAccountRevision || useUserStore.getState().token !== ownerToken || useUserStore.getState().user?.id !== ownerAccountId) {
                                return;
                            }
                            if (!usedKeys.has(key)) {
                                if (key.startsWith("image:") || key.startsWith("server:")) {
                                    const { deleteStoredImages } = await import("@/services/image-storage");
                                    await deleteStoredImages([key], ownerToken);
                                }
                                if (key.startsWith("file:") || key.startsWith("video:") || key.startsWith("server:")) {
                                    const { deleteStoredMedia } = await import("@/services/file-storage");
                                    await deleteStoredMedia([key]);
                                }
                            }
                        }, 0);
                    }

                    window.setTimeout(() => scheduleAssetSync(get), 0);
                    return { assets };
                }),
            hydrateAccountAssets: async (token, syncEnabled = false) => {
                const userState = useUserStore.getState();
                const accountId = userState.user?.id || "";
                const revision = assetAccountRevision;
                if (!token || !accountId || userState.token !== token) return;

                if (hydratedLocalAccountId !== accountId) {
                    await useAssetStore.persist.rehydrate();
                    if (!isActiveAssetSession(revision, accountId, token)) return;
                }

                activeAssetAccountId = accountId;
                activeAssetSyncToken = token;
                accountAssetSyncEnabled = syncEnabled;
                isHydratingAccountAssets = true;
                try {
                    const remote = await fetchUserAssetData<AssetSnapshot>(token);
                    if (!isActiveAssetSession(revision, accountId, token)) return;

                    const remoteAssets = await Promise.all(
                        (Array.isArray(remote?.assets) ? remote.assets : []).map((asset) =>
                            asset.kind === "image" && asset.data.storageKey?.startsWith("image:") ? resolveStoredAsset(asset) : asset,
                        ),
                    );
                    if (!isActiveAssetSession(revision, accountId, token)) return;

                    if (syncEnabled) {
                        set({ assets: remoteAssets });
                    } else {
                        const localHasAssets = get().assets.length > 0;
                        if (!localHasAssets && remoteAssets.length) {
                            set({ assets: remoteAssets });
                        }
                    }
                } finally {
                    if (revision === assetAccountRevision) {
                        isHydratingAccountAssets = false;
                    }
                }
            },
            syncAccountAssets: async (token) => {
                const userState = useUserStore.getState();
                if (!token || !accountAssetSyncEnabled || userState.token !== token || !activeAssetAccountId || userState.user?.id !== activeAssetAccountId) return;
                await syncUserAssetData(token, { assets: get().assets });
            },
            stopAccountAssetSync: () => {
                activeAssetAccountId = "";
                activeAssetSyncToken = "";
                if (syncTimer) window.clearTimeout(syncTimer);
                syncTimer = null;
            },
            cleanupImages: (extra, storageKeys, ownerToken) => {
                window.setTimeout(async () => {
                    const { useCanvasStore } = await import("@/app/(user)/canvas/stores/use-canvas-store");
                    const otherAccountRecords = await readScopedStorageValues([CANVAS_SCOPED_PREFIX, ASSET_SCOPED_PREFIX]);
                    const logKeys: string[] = [];
                    try {
                        const localforage = (await import("localforage")).default;
                        const imageLogStore = localforage.createInstance({ name: "infinite-canvas", storeName: "image_generation_logs" });
                        await imageLogStore.iterate((log: any) => {
                            if (log) {
                                if (Array.isArray(log.images)) {
                                    log.images.forEach((img: any) => {
                                        if (img && img.storageKey) logKeys.push(img.storageKey);
                                    });
                                }
                                if (Array.isArray(log.references)) {
                                    log.references.forEach((ref: any) => {
                                        if (ref && ref.storageKey) logKeys.push(ref.storageKey);
                                    });
                                }
                            }
                        });
                        const videoLogStore = localforage.createInstance({ name: "infinite-canvas", storeName: "video_generation_logs" });
                        await videoLogStore.iterate((log: any) => {
                            if (log) {
                                if (log.video && log.video.storageKey) {
                                    logKeys.push(log.video.storageKey);
                                }
                                if (Array.isArray(log.references)) {
                                    log.references.forEach((ref: any) => {
                                        if (ref && ref.storageKey) logKeys.push(ref.storageKey);
                                    });
                                }
                            }
                        });
                    } catch (e) {
                        console.error("Error gathering log keys in cleanupImages", e);
                    }

                    const usedSnapshot = { assets: get().assets, projects: useCanvasStore.getState().projects, otherAccountRecords, extra, logKeys };
                    await cleanupUnusedImages(usedSnapshot, storageKeys, ownerToken);
                    await cleanupUnusedMedia(usedSnapshot);
                }, 0);
            },
        }),
        {
            name: ASSET_STORE_KEY,
            storage: assetStorage,
            partialize: (state) => ({ assets: state.assets }) as StorageValue<AssetStore>["state"],
        },
    ),
);

useUserStore.subscribe((state, prevState) => {
    const prevUserId = prevState.user?.id || "";
    const nextUserId = state.user?.id || "";
    const loggedOut = Boolean(prevState.token && !state.token);
    const switchedUser = prevUserId !== nextUserId;
    if (!loggedOut && !switchedUser) return;
    resetAssetAccountState();
    useAssetStore.setState({ assets: [] });
});

function scheduleAssetSync(get: () => AssetStore) {
    if (isHydratingAccountAssets || !activeAssetSyncToken || !activeAssetAccountId || !accountAssetSyncEnabled || typeof window === "undefined") return;
    const syncToken = activeAssetSyncToken;
    const syncAccountId = activeAssetAccountId;
    const revision = assetAccountRevision;
    if (syncTimer) window.clearTimeout(syncTimer);
    syncTimer = window.setTimeout(() => {
        syncTimer = null;
        if (!isActiveAssetSession(revision, syncAccountId, syncToken)) return;
        void get().syncAccountAssets(syncToken).catch(() => {});
    }, 600);
}

export function mergeAssets(remoteAssets: Asset[], localAssets: Asset[]) {
    const records = new Map<string, Asset>();
    [...localAssets, ...remoteAssets].forEach((asset) => {
        const previous = records.get(asset.id);
        if (!previous || Date.parse(asset.updatedAt || "") >= Date.parse(previous.updatedAt || "")) {
            records.set(asset.id, asset);
        }
    });
    return Array.from(records.values()).sort((a, b) => Date.parse(b.updatedAt || "") - Date.parse(a.updatedAt || ""));
}
