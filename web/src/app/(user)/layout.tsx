"use client";

import { useEffect, useRef, type ReactNode } from "react";

import { AppTopNav } from "@/components/layout/app-top-nav";
import { fetchUserConfig } from "@/services/api/user-config";
import { useUserStore } from "@/stores/use-user-store";

export default function UserLayout({ children }: { children: ReactNode }) {
    const user = useUserStore((state) => state.user);
    const isReady = useUserStore((state) => state.isReady);
    const wasLoggedOutRef = useRef(true);

    useEffect(() => {
        if (!isReady) return;
        if (!user) {
            wasLoggedOutRef.current = true;
            return;
        }
        const syncCanvasAfterLogin = wasLoggedOutRef.current;
        const token = useUserStore.getState().token;
        const userId = user.id;
        if (!token || !userId) return;
        wasLoggedOutRef.current = false;
        let canceled = false;
        void (async () => {
            const [{ useCanvasStore }, { useAssetStore }, config] = await Promise.all([
                import("@/app/(user)/canvas/stores/use-canvas-store"),
                import("@/stores/use-asset-store"),
                fetchUserConfig(token).catch(() => null),
            ]);
            if (canceled || useUserStore.getState().token !== token || useUserStore.getState().user?.id !== userId) return;
            const syncEnabled = config?.syncCapabilities?.userData === true;
            const canvasStore = useCanvasStore.getState();
            canvasStore.setSyncEnabled(syncEnabled);
            if (!canvasStore.hydrated) {
                await useCanvasStore.persist.rehydrate();
            } else if (syncCanvasAfterLogin && syncEnabled) {
                void canvasStore.syncWithRemote(token, true);
            }
            if (canceled || useUserStore.getState().token !== token || useUserStore.getState().user?.id !== userId) return;
            void useAssetStore.getState().hydrateAccountAssets(token, syncEnabled);
        })();
        return () => {
            canceled = true;
        };
    }, [isReady, user]);

    return (
        <div className="flex h-dvh flex-col overflow-hidden bg-background text-foreground">
            <AppTopNav />
            <div className="min-h-0 flex-1 overflow-hidden">{children}</div>
        </div>
    );
}
