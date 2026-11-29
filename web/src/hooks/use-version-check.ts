import { useState } from "react";
import { App } from "antd";
import { APP_VERSION } from "@/constant/env";
import { parseChangelog, type ReleaseInfo } from "@/lib/release";
import { readSub2APIAuthToken } from "@/services/api/auth";
import { checkAdminVersion } from "@/services/api/admin";
import { useUserStore } from "@/stores/use-user-store";

type Release = { version: string; releases: ReleaseInfo[] };
let releaseSession: { result?: Release } = {};

useUserStore.subscribe((state, previous) => {
    if (state.user?.id !== previous.user?.id || state.user?.role !== previous.user?.role || state.sub2apiToken !== previous.sub2apiToken) {
        releaseSession = {};
    }
});

function readLocalReleases(): ReleaseInfo[] {
    try {
        return JSON.parse(process.env.NEXT_PUBLIC_APP_RELEASES || "[]");
    } catch {
        return [];
    }
}

function toVersionParts(version: string) {
    const match = version.trim().match(/^v?(\d+)\.(\d+)\.(\d+)\.?(\d+)?/);
    return match ? match.slice(1).filter(Boolean).map(Number) : null;
}

function isNewerVersion(latestVersion: string, currentVersion: string) {
    const latest = toVersionParts(latestVersion);
    const current = toVersionParts(currentVersion);
    if (!latest || !current) return false;
    for (let index = 0; index < Math.max(latest.length, current.length); index++) {
        const difference = (latest[index] ?? 0) - (current[index] ?? 0);
        if (difference !== 0) return difference > 0;
    }
    return false;
}

export function useVersionCheck() {
    const { message } = App.useApp();
    const [result, setResult] = useState(() => releaseSession.result);
    const [localReleases] = useState(readLocalReleases);
    const [checking, setChecking] = useState(false);
    const [open, setOpen] = useState(false);
    const latestVersion = result?.version ?? APP_VERSION;
    const releases = result?.releases ?? localReleases;
    const hasNewVersion = isNewerVersion(latestVersion, APP_VERSION);

    async function checkLatestRelease() {
        const { user, token, sub2apiToken } = useUserStore.getState();
        const session = releaseSession;
        const isCurrent = () => session === releaseSession && readSub2APIAuthToken() === sub2apiToken;
        if (checking || !token || user?.role !== "admin" || !isCurrent()) return;
        setChecking(true);
        try {
            const { version, changelog } = await checkAdminVersion(token);
            if (!isCurrent()) return;
            const parsed = parseChangelog(changelog);
            if (!toVersionParts(version) || !parsed.length) throw new Error("版本信息不完整");
            const release = { version, releases: parsed };
            session.result = release;
            setResult(release);
            message.success("已获取最新版本信息");
        } catch {
            if (isCurrent()) message.error("获取最新版本信息失败");
        } finally {
            setChecking(false);
        }
    }

    return {
        open,
        setOpen,
        latestVersion,
        releases,
        checking,
        hasNewVersion,
        checkLatestRelease,
    };
}
