"use client";

import type { ReactNode } from "react";
import { useEffect, useLayoutEffect, useRef } from "react";
import { usePathname } from "next/navigation";
import { App } from "antd";

import { withBasePath } from "@/constant/env";
import { SUB2API_AUTH_TOKEN_STORAGE_KEY } from "@/services/api/auth";
import { fetchSub2APIState } from "@/services/api/sub2api";
import { fetchUserConfig } from "@/services/api/user-config";
import { STORAGE_SYNC_FAILED_EVENT, defaultUserStorageProvider, defaultUserWebDAVStorageProvider, saveUserStorageProvider, saveUserWebDAVStorageProvider } from "@/services/image-storage";
import { defaultConfig, useConfigStore, type AiConfig } from "@/stores/use-config-store";
import { useUserStore } from "@/stores/use-user-store";
import { useChannelTranslationStore } from "@/stores/use-channel-translation-store";

export function ClientRootInit({ children }: { children: ReactNode }) {
    const { message } = App.useApp();
    const pathname = usePathname();
    const token = useUserStore((state) => state.token);
    const user = useUserStore((state) => state.user);
    const authError = useUserStore((state) => state.authError);
    const isReady = useUserStore((state) => state.isReady);
    const syncSub2APISession = useUserStore((state) => state.syncSub2APISession);
    const loadPublicSettings = useConfigStore((state) => state.loadPublicSettings);
    const applySub2APIPayload = useConfigStore((state) => state.applySub2APIPayload);
    const updateConfig = useConfigStore((state) => state.updateConfig);
    const accountSessionRef = useRef({ token, userId: user?.id || "" });

    useEffect(() => {
        const onSyncFailed = (event: Event) => {
            const detail = (event as CustomEvent<string>).detail;
            message.warning({ key: STORAGE_SYNC_FAILED_EVENT, content: `云端同步失败，已保留原始素材${detail ? `：${detail}` : ""}` });
        };
        window.addEventListener(STORAGE_SYNC_FAILED_EVENT, onSyncFailed);
        return () => window.removeEventListener(STORAGE_SYNC_FAILED_EVENT, onSyncFailed);
    }, [message]);

    useEffect(() => {
        void syncSub2APISession(true);
        const onStorage = (event: StorageEvent) => {
            if (event.key === null || event.key === SUB2API_AUTH_TOKEN_STORAGE_KEY) {
                void syncSub2APISession(true);
            }
        };
        const onVisibility = () => {
            if (document.visibilityState === "visible") {
                void syncSub2APISession(true);
            }
        };
        const onFocus = () => {
            void syncSub2APISession(true);
        };
        window.addEventListener("storage", onStorage);
        document.addEventListener("visibilitychange", onVisibility);
        window.addEventListener("focus", onFocus);
        return () => {
            window.removeEventListener("storage", onStorage);
            document.removeEventListener("visibilitychange", onVisibility);
            window.removeEventListener("focus", onFocus);
        };
    }, [syncSub2APISession]);

    useEffect(() => {
        if (!isReady || !token || pathname.startsWith("/admin")) {
            void syncSub2APISession(pathname.startsWith("/admin"));
        }
    }, [isReady, pathname, syncSub2APISession, token]);

    useEffect(() => {
        if (!token || !user?.id) return;
        void loadPublicSettings();
    }, [loadPublicSettings, token, user?.id]);

    useLayoutEffect(() => {
        const previous = accountSessionRef.current;
        const userId = user?.id || "";
        if ((previous.token && !token) || (previous.userId && userId && previous.userId !== userId)) {
            useConfigStore.setState({ config: defaultConfig, sub2apiState: null });
        }
        accountSessionRef.current = { token, userId };
    }, [token, user?.id]);

    useEffect(() => {
        if (!token || !user?.id) return;
        const accountToken = token;
        const accountId = user.id;
        const translationRevision = useChannelTranslationStore.getState().revisions[accountId] || 0;
        let canceled = false;
        void Promise.all([fetchUserConfig(accountToken), fetchSub2APIState(accountToken).catch(() => null)])
            .then(async ([payload, sub2apiPayload]) => {
                if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
                const syncS3 = payload.modelConfig?.syncStorageConfig === true;
                const syncWebDAV = payload.modelConfig?.syncWebDAVStorageConfig === true;
                if (payload.modelConfig) {
                    const {
                        channelTranslations,
                        workflowChannels: _ignoredWorkflowChannels,
                        localChannels: _ignoredChannels,
                        models: _ignoredModels,
                        imageModels: _ignoredImg,
                        videoModels: _ignoredVid,
                        textModels: _ignoredTxt,
                        audioModels: _ignoredAud,
                        imageModel: _ignoredImgDef,
                        videoModel: _ignoredVidDef,
                        textModel: _ignoredTxtDef,
                        audioModel: _ignoredAudDef,
                        imageChannelId: _ignoredImgCh,
                        videoChannelId: _ignoredVidCh,
                        textChannelId: _ignoredTxtCh,
                        audioChannelId: _ignoredAudCh,
                        activeChannelId: _ignoredActCh,
                        baseUrl: _ignoredBase,
                        apiKey: _ignoredKey,
                        channelMode: _ignoredMode,
                        ...preferenceConfig
                    } = payload.modelConfig as Record<string, unknown>;
                    await useChannelTranslationStore.getState().replace(accountId, (channelTranslations as never) || [], translationRevision);
                    if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
                    Object.entries(preferenceConfig).forEach(([key, value]) => updateConfig(key as keyof AiConfig, value as never));
                }
                if (sub2apiPayload) {
                    applySub2APIPayload(sub2apiPayload);
                }
                updateConfig("syncStorageConfig", syncS3);
                updateConfig("syncWebDAVStorageConfig", syncWebDAV);
                if (syncS3 && payload.storageProvider?.s3) {
                    saveUserStorageProvider({
                        ...defaultUserStorageProvider(),
                        ...payload.storageProvider.s3,
                        type: "s3",
                    });
                }
                if (syncWebDAV && payload.storageProvider?.webdav) {
                    saveUserWebDAVStorageProvider({
                        ...defaultUserWebDAVStorageProvider(),
                        ...payload.storageProvider.webdav,
                        type: "webdav",
                    });
                }
            })
            .catch(() => {});
        return () => {
            canceled = true;
        };
    }, [applySub2APIPayload, token, updateConfig, user?.id]);

    const logoUrl = withBasePath("/logo.svg");

    if (!isReady) {
        return (
            <div className="flex min-h-dvh items-center justify-center bg-background px-6 text-foreground">
                <div className="flex flex-col items-center gap-3 text-center">
                    <span
                        aria-hidden
                        className="size-8 animate-pulse bg-current opacity-70"
                        style={{
                            mask: `url(${logoUrl}) center / contain no-repeat`,
                            WebkitMask: `url(${logoUrl}) center / contain no-repeat`,
                        }}
                    />
                    <p className="text-sm opacity-65">正在同步 Sub2API 登录状态…</p>
                </div>
            </div>
        );
    }

    if (!token || !user) {
        return (
            <div className="flex min-h-dvh items-center justify-center bg-background px-6 py-12 text-foreground">
                <section className="w-full max-w-md rounded-2xl border border-[var(--ant-color-border-secondary)] bg-[var(--ant-color-bg-container)] p-8 text-center shadow-sm">
                    <div className="mx-auto mb-5 flex size-12 items-center justify-center rounded-xl bg-[var(--ant-color-fill-tertiary)]">
                        <span
                            aria-hidden
                            className="size-6 bg-current"
                            style={{
                                mask: `url(${logoUrl}) center / contain no-repeat`,
                                WebkitMask: `url(${logoUrl}) center / contain no-repeat`,
                            }}
                        />
                    </div>
                    <h1 className="text-lg font-semibold tracking-tight">请先在 Sub2API 登录后打开无限画布</h1>
                    <p className="mt-2.5 text-sm leading-6 text-[var(--ant-color-text-secondary)]">
                        无限画布仅复用当前浏览器同源的 Sub2API 登录会话。请先在 Sub2API 完成登录，随后返回或刷新当前页面即可自动进入。
                    </p>
                    {authError && authError !== "请先在 Sub2API 登录后打开无限画布" ? (
                        <p className="mt-3 rounded-lg bg-[var(--ant-color-fill-quaternary)] px-3 py-2 text-xs text-[var(--ant-color-text-secondary)]">
                            {authError}
                        </p>
                    ) : null}
                </section>
            </div>
        );
    }

    return <>{children}</>;
}
