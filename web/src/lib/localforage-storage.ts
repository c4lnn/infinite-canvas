import localforage from "localforage";
import type { StateStorage } from "zustand/middleware";

import { useUserStore } from "@/stores/use-user-store";

localforage.config({
    name: "infinite-canvas",
    storeName: "app_state",
});

export function scopedUserStorageKey(baseKey: string, userId?: string | null) {
    const trimmed = (userId || "").trim();
    return trimmed ? `${baseKey}:${encodeURIComponent(trimmed)}` : "";
}

export function waitForUserStoreReady() {
    if (useUserStore.getState().isReady) return Promise.resolve();

    return new Promise<void>((resolve) => {
        let unsubscribe = () => {};
        unsubscribe = useUserStore.subscribe((state) => {
            if (!state.isReady) return;
            unsubscribe();
            resolve();
        });
        if (useUserStore.getState().isReady) {
            unsubscribe();
            resolve();
        }
    });
}

export async function readScopedStorageValues(prefixes: string[]) {
    if (typeof window === "undefined") return [];
    const results: unknown[] = [];
    const matchedKeys = new Set<string>();
    try {
        const keys = await localforage.keys();
        for (const key of keys) {
            if (!prefixes.some((prefix) => key.startsWith(prefix))) continue;
            matchedKeys.add(key);
            const raw = await localforage.getItem<string>(key);
            if (!raw) continue;
            try {
                results.push(JSON.parse(raw));
            } catch {
                // ignore corrupted storage entry
            }
        }
    } catch {
        // ignore IndexedDB errors and inspect localStorage fallback
    }
    try {
        for (let i = 0; i < window.localStorage.length; i += 1) {
            const key = window.localStorage.key(i);
            if (!key || matchedKeys.has(key) || !prefixes.some((prefix) => key.startsWith(prefix))) continue;
            const raw = window.localStorage.getItem(key);
            if (!raw) continue;
            try {
                results.push(JSON.parse(raw));
            } catch {
                // ignore corrupted storage entry
            }
        }
    } catch {
        // ignore localStorage access errors
    }
    return results;
}

export const localForageStorage: StateStorage = {
    getItem: async (name) => {
        if (typeof window === "undefined") return null;
        try {
            return (await localforage.getItem<string>(name)) || null;
        } catch {
            return window.localStorage.getItem(name);
        }
    },
    setItem: async (name, value) => {
        if (typeof window === "undefined") return;
        try {
            await localforage.setItem(name, value);
        } catch {
            window.localStorage.setItem(name, value);
        }
    },
    removeItem: async (name) => {
        if (typeof window === "undefined") return;
        try {
            await localforage.removeItem(name);
        } catch {
            window.localStorage.removeItem(name);
        }
    },
};
