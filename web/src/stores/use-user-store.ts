"use client";

import { create } from "zustand";

import { AUTH_TOKEN_KEY, exchangeSub2APISession, fetchCurrentUser, readSub2APIAuthToken, type AuthUser } from "@/services/api/auth";

type UserStore = {
    token: string;
    sub2apiToken: string;
    user: AuthUser | null;
    authError: string;
    isReady: boolean;
    isLoading: boolean;
    setSession: (token: string, user: AuthUser, sub2apiToken?: string) => void;
    clearSession: (authError?: string) => void;
    syncSub2APISession: (force?: boolean) => Promise<void>;
    hydrateUser: () => Promise<void>;
};

let syncRevision = 0;

function cleanupLegacyAuthStorage() {
    if (typeof window === "undefined") return;
    try {
        window.localStorage.removeItem(AUTH_TOKEN_KEY);
    } catch {
        // ignore storage errors
    }
}

export const useUserStore = create<UserStore>()((set, get) => ({
    token: "",
    sub2apiToken: "",
    user: null,
    authError: "",
    isReady: false,
    isLoading: false,
    setSession: (token, user, sub2apiToken) =>
        set({
            token,
            sub2apiToken: sub2apiToken ?? readSub2APIAuthToken(),
            user,
            authError: "",
            isReady: true,
            isLoading: false,
        }),
    clearSession: (authError = "") => {
        syncRevision += 1;
        cleanupLegacyAuthStorage();
        set({ token: "", sub2apiToken: "", user: null, authError, isReady: true, isLoading: false });
    },
    syncSub2APISession: async (force = false) => {
        cleanupLegacyAuthStorage();
        const nextSubToken = readSub2APIAuthToken();
        if (!nextSubToken) {
            syncRevision += 1;
            set({ token: "", sub2apiToken: "", user: null, authError: "", isReady: true, isLoading: false });
            return;
        }
        const current = get();
        if (!force && current.isReady && current.token && current.user && current.sub2apiToken === nextSubToken) {
            return;
        }
        const revision = ++syncRevision;
        const tokenChanged = Boolean(current.sub2apiToken && current.sub2apiToken !== nextSubToken);
        if (tokenChanged || !current.token || !current.user) {
            set({
                token: "",
                sub2apiToken: "",
                user: null,
                authError: "",
                isReady: false,
                isLoading: true,
            });
        } else {
            set({ isLoading: true });
        }
        try {
            const session = await exchangeSub2APISession(nextSubToken);
            if (revision !== syncRevision || readSub2APIAuthToken() !== nextSubToken) return;
            set({
                token: session.token,
                sub2apiToken: nextSubToken,
                user: session.user,
                authError: "",
                isReady: true,
                isLoading: false,
            });
        } catch (error) {
            if (revision !== syncRevision) return;
            const message = error instanceof Error ? error.message : "";
            set({
                token: "",
                sub2apiToken: "",
                user: null,
                authError: message,
                isReady: true,
                isLoading: false,
            });
        }
    },
    hydrateUser: async () => {
        const subToken = readSub2APIAuthToken();
        if (!subToken) {
            get().clearSession();
            return;
        }
        const current = get();
        if (!current.token || current.sub2apiToken !== subToken) {
            await get().syncSub2APISession(true);
            return;
        }
        try {
            const user = await fetchCurrentUser(current.token);
            if (readSub2APIAuthToken() !== subToken) {
                await get().syncSub2APISession(true);
                return;
            }
            if (user.role === "guest") {
                await get().syncSub2APISession(true);
                return;
            }
            set({ user, isReady: true });
        } catch {
            await get().syncSub2APISession(true);
        }
    },
}));
