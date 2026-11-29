import { create } from "zustand";
import { persist, type PersistStorage, type StorageValue } from "zustand/middleware";

import { nanoid } from "nanoid";
import { localForageStorage, scopedUserStorageKey, waitForUserStoreReady } from "@/lib/localforage-storage";
import { deleteImagePreviews } from "@/services/image-storage";
import { listCanvasProjects, saveCanvasProject, syncCanvasProjects } from "@/services/api/canvas-tasks";
import { fetchUserConfig } from "@/services/api/user-config";
import { useUserStore } from "@/stores/use-user-store";
import type { CanvasBackgroundMode } from "@/lib/canvas-theme";
import type { CanvasConnection, CanvasNodeData, ViewportTransform } from "../types";

export type CanvasSidePanelState = {
    open: boolean;
    width: number;
};

export const DEFAULT_CANVAS_SIDE_PANEL: CanvasSidePanelState = { open: true, width: 280 };

export type CanvasProject = {
    id: string;
    title: string;
    createdAt: string;
    updatedAt: string;
    nodes: CanvasNodeData[];
    connections: CanvasConnection[];
    backgroundMode: CanvasBackgroundMode;
    showImageInfo: boolean;
    viewport: ViewportTransform;
    sidePanel: CanvasSidePanelState;
};

type CanvasStore = {
    hydrated: boolean;
    projects: CanvasProject[];
    createProject: (title?: string) => string;
    importProject: (project: Partial<CanvasProject>) => string;
    openProject: (id: string) => CanvasProject | null;
    renameProject: (id: string, title: string) => void;
    deleteProjects: (ids: string[]) => void;
    updateProject: (id: string, patch: Partial<Pick<CanvasProject, "nodes" | "connections" | "backgroundMode" | "showImageInfo" | "viewport" | "sidePanel">>) => void;
    syncWithRemote: (token: string, syncEnabled: boolean) => Promise<void>;
    setSyncEnabled: (enabled: boolean) => void;
};

const initialViewport: ViewportTransform = { x: 0, y: 0, k: 1 };
export const CANVAS_STORE_KEY = "infinite-canvas:canvas_store";
type PersistedCanvasState = Pick<CanvasStore, "projects">;
type PendingProjectSave = { revision: number; accountId: string; token: string; project: CanvasProject };
let saveTimer: ReturnType<typeof setTimeout> | null = null;
let queuedPersistState: PersistedCanvasState | null = null;
let accountCanvasSyncEnabled = false;
let canvasAccountRevision = 0;
let lastHydratedRevision = -1;
let activeCanvasHydration: {
    revision: number;
    accountId: string;
    token: string;
    promise: Promise<StorageValue<CanvasStore> | null>;
} | null = null;
const projectSaveTimers = new Map<string, ReturnType<typeof setTimeout>>();
const pendingProjectSaves = new Map<string, PendingProjectSave>();
const savingProjects = new Set<string>();

export function sanitizeCanvasProject(
    source: Partial<CanvasProject>,
    options?: { newId?: boolean; fallbackTitle?: string; touchUpdatedAt?: boolean },
): CanvasProject {
    const now = new Date().toISOString();
    const createdAt = typeof source.createdAt === "string" && source.createdAt ? source.createdAt : now;
    const updatedAt = options?.touchUpdatedAt
        ? now
        : typeof source.updatedAt === "string" && source.updatedAt
            ? source.updatedAt
            : createdAt;
    const id = options?.newId
        ? nanoid()
        : typeof source.id === "string" && source.id
            ? source.id
            : nanoid();
    const backgroundMode: CanvasBackgroundMode =
        source.backgroundMode === "dots" || source.backgroundMode === "blank" || source.backgroundMode === "lines"
            ? source.backgroundMode
            : "lines";
    const viewport =
        source.viewport &&
        typeof source.viewport.x === "number" &&
        typeof source.viewport.y === "number" &&
        typeof source.viewport.k === "number"
            ? { x: source.viewport.x, y: source.viewport.y, k: source.viewport.k }
            : initialViewport;
    const sidePanel =
        source.sidePanel &&
        typeof source.sidePanel.open === "boolean" &&
        typeof source.sidePanel.width === "number"
            ? { open: source.sidePanel.open, width: source.sidePanel.width }
            : DEFAULT_CANVAS_SIDE_PANEL;

    return {
        id,
        title: typeof source.title === "string" && source.title ? source.title : options?.fallbackTitle || "未命名画布",
        createdAt,
        updatedAt,
        nodes: Array.isArray(source.nodes) ? source.nodes : [],
        connections: Array.isArray(source.connections) ? source.connections : [],
        backgroundMode,
        showImageInfo: Boolean(source.showImageInfo),
        viewport,
        sidePanel,
    };
}

function sanitizeCanvasProjectList(projects: unknown): CanvasProject[] {
    if (!Array.isArray(projects)) return [];
    return projects.map((project) => sanitizeCanvasProject((project || {}) as Partial<CanvasProject>));
}

function isActiveCanvasSession(revision: number, accountId: string, token: string) {
    const current = useUserStore.getState();
    return (
        revision === canvasAccountRevision &&
        Boolean(accountId) &&
        Boolean(token) &&
        current.user?.id === accountId &&
        current.token === token
    );
}

function resetCanvasAccountState() {
    canvasAccountRevision += 1;
    lastHydratedRevision = -1;
    activeCanvasHydration = null;
    accountCanvasSyncEnabled = false;
    queuedPersistState = null;
    if (saveTimer) {
        clearTimeout(saveTimer);
        saveTimer = null;
    }
    for (const timer of projectSaveTimers.values()) {
        clearTimeout(timer);
    }
    projectSaveTimers.clear();
    pendingProjectSaves.clear();
}

async function flushProjectSave(id: string) {
    if (savingProjects.has(id) || projectSaveTimers.has(id)) return;
    const pending = pendingProjectSaves.get(id);
    pendingProjectSaves.delete(id);
    if (!pending || !accountCanvasSyncEnabled || !isActiveCanvasSession(pending.revision, pending.accountId, pending.token)) {
        return;
    }

    savingProjects.add(id);
    await saveCanvasProject(pending.token, sanitizeCanvasProject(pending.project)).catch(() => undefined);
    savingProjects.delete(id);
    void flushProjectSave(id);
}

function queueProjectSave(project: CanvasProject) {
    const userState = useUserStore.getState();
    const token = userState.token;
    const accountId = userState.user?.id || "";
    const revision = canvasAccountRevision;
    const previous = projectSaveTimers.get(project.id);
    if (previous) clearTimeout(previous);
    projectSaveTimers.delete(project.id);
    if (!token || !accountId || !accountCanvasSyncEnabled) {
        pendingProjectSaves.delete(project.id);
        return;
    }
    pendingProjectSaves.set(project.id, { revision, accountId, token, project });
    projectSaveTimers.set(
        project.id,
        setTimeout(() => {
            projectSaveTimers.delete(project.id);
            void flushProjectSave(project.id);
        }, 400),
    );
}

function cancelProjectSaves(ids: string[]) {
    ids.forEach((id) => {
        pendingProjectSaves.delete(id);
        const timer = projectSaveTimers.get(id);
        if (!timer) return;
        clearTimeout(timer);
        projectSaveTimers.delete(id);
    });
}

async function reconcileCanvasProjects(
    token: string,
    accountId: string,
    revision: number,
    remoteProjects: CanvasProject[],
    localProjects: CanvasProject[],
) {
    const sanitizedRemote = sanitizeCanvasProjectList(remoteProjects);
    const sanitizedLocal = sanitizeCanvasProjectList(localProjects);
    const remoteById = new Map(
        sanitizedRemote.map((project) => [project.id, project]),
    );
    const missingProjects = sanitizedLocal.filter(
        (project) => !remoteById.has(project.id),
    );
    const existingLocalProjects = sanitizedLocal.filter((project) =>
        remoteById.has(project.id),
    );
    const projects = missingProjects.length
        ? await syncCanvasProjects(token, missingProjects)
            .then((syncedProjects) =>
                mergeCanvasProjects(
                    sanitizeCanvasProjectList(syncedProjects),
                    existingLocalProjects,
                ),
            )
            .catch(() =>
                mergeCanvasProjects(sanitizedRemote, sanitizedLocal),
            )
        : mergeCanvasProjects(sanitizedRemote, existingLocalProjects);

    if (!isActiveCanvasSession(revision, accountId, token)) {
        return null;
    }

    sanitizedLocal.forEach((project) => {
        const remote = remoteById.get(project.id);
        if (
            remote &&
            Date.parse(project.updatedAt || "") >
            Date.parse(remote.updatedAt || "")
        ) {
            queueProjectSave(project);
        }
    });

    return projects;
}

const canvasStorage: PersistStorage<CanvasStore> = {
    getItem: async () => {
        await waitForUserStoreReady();
        const userState = useUserStore.getState();
        const accountId = userState.user?.id || "";
        const token = userState.token;
        const revision = canvasAccountRevision;
        const storageKey = scopedUserStorageKey(CANVAS_STORE_KEY, accountId);
        if (!storageKey || !token) return null;

        if (
            activeCanvasHydration &&
            activeCanvasHydration.revision === revision &&
            activeCanvasHydration.accountId === accountId &&
            activeCanvasHydration.token === token
        ) {
            return activeCanvasHydration.promise;
        }

        const promise = (async (): Promise<StorageValue<CanvasStore> | null> => {
            const localValue = await localForageStorage.getItem(storageKey);
            if (!isActiveCanvasSession(revision, accountId, token)) return null;

            const localParsed = localValue
                ? (JSON.parse(localValue) as StorageValue<CanvasStore>)
                : null;
            const localProjects = sanitizeCanvasProjectList(
                (localParsed?.state as PersistedCanvasState | undefined)?.projects,
            );
            const localHasData = localProjects.length > 0;

            try {
                const [userConfig, rawRemoteProjects] = await Promise.all([
                    fetchUserConfig(token),
                    listCanvasProjects(token),
                ]);
                if (!isActiveCanvasSession(revision, accountId, token)) return null;

                const syncEnabled = userConfig.syncCapabilities?.userData === true;
                accountCanvasSyncEnabled = syncEnabled;
                const remoteProjects = sanitizeCanvasProjectList(rawRemoteProjects);

                if (syncEnabled && localHasData) {
                    const projects = await reconcileCanvasProjects(
                        token,
                        accountId,
                        revision,
                        remoteProjects,
                        localProjects,
                    );
                    if (!projects || !isActiveCanvasSession(revision, accountId, token)) return null;

                    const nextState = { projects };
                    const parsed = {
                        state: nextState,
                        version: 0,
                    } as StorageValue<CanvasStore>;
                    queuedPersistState = nextState;
                    lastHydratedRevision = revision;
                    await localForageStorage.setItem(
                        storageKey,
                        JSON.stringify(parsed),
                    );
                    return parsed;
                }

                if (
                    remoteProjects.length > 0 &&
                    (syncEnabled || !localHasData)
                ) {
                    const nextState = { projects: remoteProjects };
                    const parsed = {
                        state: nextState,
                        version: 0,
                    } as StorageValue<CanvasStore>;
                    queuedPersistState = nextState;
                    lastHydratedRevision = revision;
                    await localForageStorage.setItem(
                        storageKey,
                        JSON.stringify(parsed),
                    );
                    return parsed;
                }
            } catch (error) {
                console.error(
                    "Failed to hydrate canvas projects from remote",
                    error,
                );
                if (!isActiveCanvasSession(revision, accountId, token)) return null;
            }

            if (!isActiveCanvasSession(revision, accountId, token)) return null;
            const nextState = { projects: localProjects };
            const parsed = {
                state: nextState,
                version: 0,
            } as StorageValue<CanvasStore>;
            queuedPersistState = nextState;
            lastHydratedRevision = revision;
            if (localValue) {
                await localForageStorage.setItem(storageKey, JSON.stringify(parsed));
            }
            return parsed;
        })();

        activeCanvasHydration = { revision, accountId, token, promise };
        try {
            return await promise;
        } finally {
            if (activeCanvasHydration?.promise === promise) {
                activeCanvasHydration = null;
            }
        }
    },

    setItem: (_name, value) => {
        const userState = useUserStore.getState();
        const accountId = userState.user?.id || "";
        const token = userState.token;
        const revision = canvasAccountRevision;
        const storageKey = scopedUserStorageKey(CANVAS_STORE_KEY, accountId);
        if (!storageKey || !token || lastHydratedRevision !== revision) return;

        const nextState = {
            projects: sanitizeCanvasProjectList(
                (value.state as PersistedCanvasState).projects,
            ),
        };
        if (
            queuedPersistState &&
            queuedPersistState.projects === (value.state as PersistedCanvasState).projects
        ) {
            return;
        }
        queuedPersistState = nextState;
        if (saveTimer) clearTimeout(saveTimer);
        saveTimer = setTimeout(() => {
            saveTimer = null;
            if (!isActiveCanvasSession(revision, accountId, token)) return;
            void localForageStorage.setItem(
                storageKey,
                JSON.stringify({ state: nextState, version: value.version ?? 0 }),
            );
        }, 400);
    },
    removeItem: () => {
        const storageKey = scopedUserStorageKey(
            CANVAS_STORE_KEY,
            useUserStore.getState().user?.id,
        );
        return storageKey ? localForageStorage.removeItem(storageKey) : Promise.resolve();
    },
};

export const useCanvasStore = create<CanvasStore>()(
    persist(
        (set, get) => ({
            hydrated: false,
            projects: [],
            createProject: (title = "未命名画布") => {
                const now = new Date().toISOString();
                const id = nanoid();
                const project: CanvasProject = {
                    id,
                    title,
                    createdAt: now,
                    updatedAt: now,
                    nodes: [],
                    connections: [],
                    backgroundMode: "lines",
                    showImageInfo: false,
                    viewport: initialViewport,
                    sidePanel: DEFAULT_CANVAS_SIDE_PANEL,
                };
                set((state) => ({
                    projects: [project, ...state.projects],
                }));
                queueProjectSave(project);
                return id;
            },
            importProject: (source) => {
                const project = sanitizeCanvasProject(source, {
                    newId: true,
                    fallbackTitle: "导入画布",
                    touchUpdatedAt: true,
                });
                set((state) => ({
                    projects: [project, ...state.projects],
                }));
                queueProjectSave(project);
                return project.id;
            },
            openProject: (id) =>
                get().projects.find((item) => item.id === id) || null,
            renameProject: (id, title) => {
                const project = get().projects.find(
                    (item) => item.id === id,
                );
                if (!project) return;
                const nextProject = sanitizeCanvasProject({
                    ...project,
                    title: title.trim() || project.title,
                    updatedAt: new Date().toISOString(),
                });
                set((state) => ({
                    projects: state.projects.map((item) =>
                        item.id === id ? nextProject : item,
                    ),
                }));
                queueProjectSave(nextProject);
            },
            deleteProjects: (ids) => {
                cancelProjectSaves(ids);
                void deleteImagePreviews(
                    get().projects
                        .filter((project) => ids.includes(project.id))
                        .flatMap((project) => project.nodes.map((node) => `canvas-node:${project.id}:${node.id}`)),
                );
                set((state) => ({
                    projects: state.projects.filter(
                        (project) => !ids.includes(project.id),
                    ),
                }));
            },
            updateProject: (id, patch) => {
                const project = get().projects.find(
                    (item) => item.id === id,
                );
                if (!project) return;
                const nextProject = sanitizeCanvasProject({
                    ...project,
                    ...patch,
                    updatedAt: new Date().toISOString(),
                });
                set((state) => ({
                    projects: state.projects.map((item) =>
                        item.id === id ? nextProject : item,
                    ),
                }));
                queueProjectSave(nextProject);
            },
            syncWithRemote: async (token, syncEnabled) => {
                const userState = useUserStore.getState();
                const accountId = userState.user?.id || "";
                const revision = canvasAccountRevision;
                const storageKey = scopedUserStorageKey(CANVAS_STORE_KEY, accountId);
                if (!storageKey || !token || userState.token !== token) return;

                accountCanvasSyncEnabled = syncEnabled;
                if (!syncEnabled) return;
                const localProjects = sanitizeCanvasProjectList(get().projects);
                const rawRemoteProjects = await listCanvasProjects(token).catch(
                    () => null,
                );
                if (!rawRemoteProjects || !isActiveCanvasSession(revision, accountId, token)) return;

                const projects = await reconcileCanvasProjects(
                    token,
                    accountId,
                    revision,
                    rawRemoteProjects,
                    localProjects,
                );
                if (!projects || !isActiveCanvasSession(revision, accountId, token)) return;

                if (saveTimer) {
                    clearTimeout(saveTimer);
                    saveTimer = null;
                }
                const nextState = { projects };
                queuedPersistState = nextState;
                set(nextState);
                await localForageStorage.setItem(
                    storageKey,
                    JSON.stringify({ state: nextState, version: 0 }),
                );
            },
            setSyncEnabled: (enabled) => {
                accountCanvasSyncEnabled = enabled;
            },
        }),
        {
            name: CANVAS_STORE_KEY,
            storage: canvasStorage,
            partialize: (state) =>
                ({
                    projects: state.projects,
                }) as StorageValue<CanvasStore>["state"],
            onRehydrateStorage: () => () => {
                const userState = useUserStore.getState();
                if (lastHydratedRevision === canvasAccountRevision && userState.token && userState.user?.id) {
                    useCanvasStore.setState({ hydrated: true });
                }
            },
        },
    ),
);

useUserStore.subscribe((state, prevState) => {
    const prevUserId = prevState.user?.id || "";
    const nextUserId = state.user?.id || "";
    const loggedOut = Boolean(prevState.token && !state.token);
    const switchedUser = prevUserId !== nextUserId;
    if (!loggedOut && !switchedUser) return;
    resetCanvasAccountState();
    useCanvasStore.setState({ hydrated: false, projects: [] });
});

export function mergeCanvasProjects(
    remoteProjects: CanvasProject[],
    localProjects: CanvasProject[],
): CanvasProject[] {
    const projects = new Map<string, CanvasProject>();
    [...localProjects, ...remoteProjects].forEach((project) => {
        const previous = projects.get(project.id);
        if (
            !previous ||
            Date.parse(project.updatedAt || "") >=
            Date.parse(previous.updatedAt || "")
        ) {
            projects.set(project.id, sanitizeCanvasProject(project));
        }
    });
    return Array.from(projects.values()).sort(
        (a, b) =>
            Date.parse(b.updatedAt || "") -
            Date.parse(a.updatedAt || ""),
    );
}
