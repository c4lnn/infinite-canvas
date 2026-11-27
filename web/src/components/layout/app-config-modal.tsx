"use client";

import { Alert, App, Button, Checkbox, Form, Input, Modal, Radio, Select, Switch, Tag } from "antd";
import { ExternalLink, RefreshCw } from "lucide-react";
import { useCallback, useEffect, useMemo, useState } from "react";

import { GrokTtsVoiceSelect } from "@/components/grok-tts-voice-select";
import { MiniMaxTtsVoiceSelect } from "@/components/minimax-tts-voice-select";
import { audioFormatOptions, audioVoiceOptions, glmTtsFormatOptions, glmTtsVoiceOptions, isGlmTtsModel, normalizeAudioSpeedValue, normalizeGlmTtsFormat, normalizeGlmTtsSpeed, normalizeGlmTtsVoice } from "@/lib/audio-generation";
import { grokTtsFormatOptions, grokTtsLanguageOptions, isGrok2APITtsConfig, normalizeGrokTtsFormat, normalizeGrokTtsLanguage, normalizeGrokTtsSpeed } from "@/lib/grok-tts";
import { isGeminiConfig, isGeminiTtsModel } from "@/lib/gemini";
import { geminiTtsVoiceOptions, normalizeGeminiTtsVoice } from "@/lib/gemini-tts";
import { isMiniMaxTtsConfig, miniMaxTtsFormatOptions, normalizeMiniMaxTtsFormat, normalizeMiniMaxTtsSpeed, normalizeMiniMaxTtsVoice } from "@/lib/minimax-tts";
import { miniMaxTtsVoiceOptions } from "@/lib/minimax-tts-voices";
import { isMimoPresetTtsModel, isMimoTtsModel, isMimoVoiceCloneModel, isMimoVoiceDesignModel, mimoTtsFormatOptions, mimoTtsVoiceOptions } from "@/lib/mimo-tts";
import { enableSub2APIKeys, fetchSub2APIKeys, formatSub2APIChannelId, refreshSub2APIKeyModels, saveSub2APIDefaults, sub2APIKeyDisplayLabel, type Sub2APIDefaultItem, type Sub2APIDefaults, type Sub2APIKeyView, type Sub2APIKeysPayload } from "@/services/api/sub2api";
import { fetchUserConfig, measureUserStorageProvider, syncUserModelConfig, syncUserStorageProvider } from "@/services/api/user-config";
import { clearStorageConfigCache as clearFileStorageCache } from "@/services/file-storage";
import { clearStorageConfigCache as clearImageStorageCache, defaultUserStorageProvider, defaultUserWebDAVStorageProvider, loadStorageConfig, loadUserS3StorageProvider, loadUserWebDAVStorageProvider, saveUserStorageProvider, saveUserWebDAVStorageProvider, type UserStorageProvider } from "@/services/image-storage";
import { channelProtocolForConfig, filterModelsByCapability, useConfigStore, type AiConfig, type ModelCapability } from "@/stores/use-config-store";
import { useUserStore } from "@/stores/use-user-store";

type CapabilityFieldKey = keyof Sub2APIDefaults;

const capabilityRows: Array<{ key: CapabilityFieldKey; capability: ModelCapability; label: string; description: string }> = [
    { key: "image", capability: "image", label: "默认生图", description: "画布生图与生图工作台默认使用" },
    { key: "video", capability: "video", label: "默认视频", description: "画布视频节点与视频创作台默认使用" },
    { key: "text", capability: "text", label: "默认文本", description: "提示词规划默认使用" },
    { key: "audio", capability: "audio", label: "默认音频", description: "仅展示包含可用音频模型的 Key" },
];

const emptyDefaults: Sub2APIDefaults = {
    image: { keyId: 0, model: "" },
    video: { keyId: 0, model: "" },
    text: { keyId: 0, model: "" },
    audio: { keyId: 0, model: "" },
};

function upstreamStatusLabel(status: string) {
    switch (status) {
        case "active":
            return { text: "可用", color: "success" as const };
        case "expired":
            return { text: "已过期", color: "warning" as const };
        case "quota_exhausted":
            return { text: "额度耗尽", color: "warning" as const };
        case "group_disabled":
            return { text: "分组停用", color: "default" as const };
        default:
            return { text: "已禁用", color: "error" as const };
    }
}

function modelsForKeyCapability(key: Sub2APIKeyView, capability: ModelCapability) {
    if (!key.enabled || !key.available) return [];
    if (capability === "audio") return key.audioModels || [];
    return filterModelsByCapability(key.models || [], capability, key.protocol || "openai");
}

export function AppConfigModal() {
    const { message } = App.useApp();
    const [loadingKeys, setLoadingKeys] = useState(false);
    const [confirmingKeys, setConfirmingKeys] = useState(false);
    const [refreshingModels, setRefreshingModels] = useState(false);
    const [savingConfig, setSavingConfig] = useState(false);
    const [keys, setKeys] = useState<Sub2APIKeyView[]>([]);
    const [listSyncError, setListSyncError] = useState("");
    const [checkedKeyIds, setCheckedKeyIds] = useState<number[]>([]);
    const [draftDefaults, setDraftDefaults] = useState<Sub2APIDefaults>(emptyDefaults);

    const [remoteStorageSyncEnabled, setRemoteStorageSyncEnabled] = useState(false);
    const [remoteWebDAVStorageSyncEnabled, setRemoteWebDAVStorageSyncEnabled] = useState(false);
    const [allowUserStorageProvider, setAllowUserStorageProvider] = useState(false);
    const [userStorage, setUserStorage] = useState(() => defaultUserStorageProvider());
    const [userWebDAVStorage, setUserWebDAVStorage] = useState(() => defaultUserWebDAVStorageProvider());
    const [measuringStorageType, setMeasuringStorageType] = useState<"s3" | "webdav" | null>(null);
    const [storageUsageText, setStorageUsageText] = useState("");
    const [webDAVStorageUsageText, setWebDAVStorageUsageText] = useState("");

    const config = useConfigStore((state) => state.config);
    const sub2apiState = useConfigStore((state) => state.sub2apiState);
    const updateConfig = useConfigStore((state) => state.updateConfig);
    const applySub2APIPayload = useConfigStore((state) => state.applySub2APIPayload);
    const isConfigOpen = useConfigStore((state) => state.isConfigOpen);
    const shouldPromptContinue = useConfigStore((state) => state.shouldPromptContinue);
    const setConfigDialogOpen = useConfigStore((state) => state.setConfigDialogOpen);
    const clearPromptContinue = useConfigStore((state) => state.clearPromptContinue);
    const token = useUserStore((state) => state.token);
    const user = useUserStore((state) => state.user);

    const hydrateFromPayload = useCallback(
        (payload: Sub2APIKeysPayload) => {
            applySub2APIPayload(payload);
            setKeys(payload.keys || []);
            setListSyncError(payload.listSyncError || "");
            setCheckedKeyIds((payload.keys || []).filter((k) => k.enabled && k.available).map((k) => k.id));
            setDraftDefaults(payload.defaults || emptyDefaults);
        },
        [applySub2APIPayload],
    );

    const reloadSub2APIKeys = useCallback(async () => {
        if (!token) return;
        setLoadingKeys(true);
        try {
            const payload = await fetchSub2APIKeys(token);
            hydrateFromPayload(payload);
            if (payload.listSyncError) {
                message.warning(payload.listSyncError);
            }
        } catch (error) {
            const errMsg = error instanceof Error ? error.message : "读取 Sub2API Key 清单失败";
            setListSyncError(errMsg);
            if (sub2apiState) {
                setKeys(sub2apiState.keys || []);
                setCheckedKeyIds((sub2apiState.keys || []).filter((k) => k.enabled && k.available).map((k) => k.id));
                setDraftDefaults(sub2apiState.defaults || emptyDefaults);
            }
        } finally {
            setLoadingKeys(false);
        }
    }, [hydrateFromPayload, message, sub2apiState, token]);

    useEffect(() => {
        if (!isConfigOpen || !token || !user?.id) return;
        if (sub2apiState) {
            setKeys(sub2apiState.keys || []);
            setCheckedKeyIds((sub2apiState.keys || []).filter((k) => k.enabled && k.available).map((k) => k.id));
            setDraftDefaults(sub2apiState.defaults || emptyDefaults);
        }
        void reloadSub2APIKeys();
    }, [isConfigOpen, token, user?.id]); // eslint-disable-line react-hooks/exhaustive-deps

    useEffect(() => {
        setUserStorage(loadUserS3StorageProvider() || defaultUserStorageProvider());
        setUserWebDAVStorage(loadUserWebDAVStorageProvider() || defaultUserWebDAVStorageProvider());
        if (!isConfigOpen || !token || !user?.id) return;
        const accountToken = token;
        const accountId = user.id;
        let canceled = false;
        void fetchUserConfig(accountToken)
            .then((payload) => {
                if (canceled || useUserStore.getState().token !== accountToken || useUserStore.getState().user?.id !== accountId) return;
                const remoteConfig = payload.modelConfig;
                const syncS3 = remoteConfig?.syncStorageConfig === true;
                const syncWebDAV = remoteConfig?.syncWebDAVStorageConfig === true;
                setRemoteStorageSyncEnabled(syncS3);
                setRemoteWebDAVStorageSyncEnabled(syncWebDAV);
                updateConfig("syncStorageConfig", syncS3);
                updateConfig("syncWebDAVStorageConfig", syncWebDAV);
                if (syncS3 && payload.storageProvider?.s3) {
                    const next = { ...defaultUserStorageProvider(), ...payload.storageProvider.s3, type: "s3" as const };
                    setUserStorage(next);
                    saveUserStorageProvider(next);
                }
                if (syncWebDAV && payload.storageProvider?.webdav) {
                    const next = { ...defaultUserWebDAVStorageProvider(), ...payload.storageProvider.webdav, type: "webdav" as const };
                    setUserWebDAVStorage(next);
                    saveUserWebDAVStorageProvider(next);
                }
            })
            .catch(() => {});
        return () => {
            canceled = true;
        };
    }, [isConfigOpen, token, updateConfig, user?.id]);

    useEffect(() => {
        if (!isConfigOpen) return;
        let canceled = false;
        void loadStorageConfig()
            .then((storage) => {
                if (!canceled) setAllowUserStorageProvider(storage.allowUserProvider === true);
            })
            .catch(() => {
                if (!canceled) setAllowUserStorageProvider(false);
            });
        return () => {
            canceled = true;
        };
    }, [isConfigOpen]);

    const enabledKeys = useMemo(() => keys.filter((k) => k.enabled && k.available), [keys]);
    const availableKeys = useMemo(() => keys.filter((k) => k.available), [keys]);

    const hasUnconfirmedKeyChanges = useMemo(() => {
        const currentEnabled = new Set(enabledKeys.map((k) => k.id));
        if (currentEnabled.size !== checkedKeyIds.length) return true;
        return checkedKeyIds.some((id) => !currentEnabled.has(id));
    }, [checkedKeyIds, enabledKeys]);

    const handleConfirmEnabled = async () => {
        if (!token) return;
        setConfirmingKeys(true);
        try {
            const payload = await enableSub2APIKeys(token, checkedKeyIds);
            hydrateFromPayload(payload);
            const failedCount = (payload.keys || []).filter((k) => k.enabled && Boolean(k.syncError)).length;
            if (failedCount > 0) {
                message.warning(`已更新启用集合，其中 ${failedCount} 把 Key 拉取模型失败`);
            } else {
                message.success(checkedKeyIds.length ? "已确认启用并同步模型列表" : "已清空启用的 API Key");
            }
        } catch (error) {
            message.error(error instanceof Error ? error.message : "确认启用 API Key 失败");
        } finally {
            setConfirmingKeys(false);
        }
    };

    const handleRefreshModels = async () => {
        if (!token) return;
        setRefreshingModels(true);
        try {
            const payload = await refreshSub2APIKeyModels(token);
            hydrateFromPayload(payload);
            const failedCount = (payload.keys || []).filter((k) => k.enabled && Boolean(k.syncError)).length;
            if (failedCount > 0) {
                message.warning(`${failedCount} 把 Key 拉取模型失败，已保留历史成功模型并单独标记`);
            } else {
                message.success("已刷新全部启用 Key 的模型列表");
            }
        } catch (error) {
            message.error(error instanceof Error ? error.message : "拉取模型失败");
        } finally {
            setRefreshingModels(false);
        }
    };

    const changeCapabilityKey = (field: CapabilityFieldKey, nextKeyId?: number) => {
        const normalizedId = nextKeyId && nextKeyId > 0 ? nextKeyId : 0;
        setDraftDefaults((prev) => ({
            ...prev,
            [field]: {
                keyId: normalizedId,
                model: "",
                reselectRequired: false,
                invalidReason: "",
            },
        }));
    };

    const changeCapabilityModel = (field: CapabilityFieldKey, nextModel?: string) => {
        setDraftDefaults((prev) => ({
            ...prev,
            [field]: {
                ...prev[field],
                model: (nextModel || "").trim(),
                reselectRequired: false,
                invalidReason: "",
            },
        }));
    };

    const selectedAudioModel = draftDefaults.audio.model || config.audioModel;
    const selectedAudioChannelId = formatSub2APIChannelId(draftDefaults.audio.keyId) || config.audioChannelId;
    const audioConfig: AiConfig = {
        ...config,
        model: selectedAudioModel,
        audioModel: selectedAudioModel,
        audioChannelId: selectedAudioChannelId,
        activeChannelId: selectedAudioChannelId,
    };
    const glmTts = isGlmTtsModel(selectedAudioModel);
    const grokTts = isGrok2APITtsConfig(audioConfig, selectedAudioModel);
    const geminiTts = isGeminiTtsModel(selectedAudioModel) && isGeminiConfig(audioConfig, selectedAudioModel);
    const miniMaxTts = isMiniMaxTtsConfig(audioConfig, selectedAudioModel);
    const officialMiniMaxTts = miniMaxTts && channelProtocolForConfig(audioConfig) === "minimax";

    const measureStorage = async (provider: UserStorageProvider) => {
        if (!token) return;
        setMeasuringStorageType(provider.type);
        try {
            const result = await measureUserStorageProvider(token, provider);
            const usageText = formatBytes(result.bytes) + " / " + formatBytes(result.limitBytes) + (result.overLimit ? "，已达到上限" : "");
            if (provider.type === "webdav") {
                setWebDAVStorageUsageText(usageText);
                if (result.overLimit) {
                    const next = { ...userWebDAVStorage, enabled: false };
                    setUserWebDAVStorage(next);
                    saveUserWebDAVStorageProvider(next);
                }
            } else {
                setStorageUsageText(usageText);
                if (result.overLimit) {
                    const next = { ...userStorage, enabled: false };
                    setUserStorage(next);
                    saveUserStorageProvider(next);
                }
            }
            message.success("容量统计完成");
        } catch (error) {
            message.error(error instanceof Error ? error.message : "容量统计失败");
        } finally {
            setMeasuringStorageType(null);
        }
    };

    const finishConfig = async () => {
        if (!token) return;
        if (hasUnconfirmedKeyChanges) {
            message.warning("API Key 勾选变更尚未确认，请先点击「确认启用」");
            return;
        }
        for (const row of capabilityRows) {
            const item: Sub2APIDefaultItem = draftDefaults[row.key];
            if (item.keyId > 0 && !item.model.trim()) {
                message.warning(`请为「${row.label}」选择模型，或清空所选 API Key`);
                return;
            }
        }
        if (userStorage.enabled && userWebDAVStorage.enabled) {
            message.error("S3/R2 与 WebDAV 不能同时启用");
            return;
        }
        if (allowUserStorageProvider) {
            saveUserStorageProvider(userStorage);
            saveUserWebDAVStorageProvider(userWebDAVStorage);
        }
        setSavingConfig(true);
        try {
            const savedDefaultsPayload = await saveSub2APIDefaults(token, draftDefaults);
            hydrateFromPayload(savedDefaultsPayload);

            const latestConfig = useConfigStore.getState().config;
            await syncUserModelConfig(token, { ...latestConfig, localChannels: [], apiKey: "", baseUrl: "" });

            const providers = {
                ...(latestConfig.syncStorageConfig || remoteStorageSyncEnabled ? { s3: latestConfig.syncStorageConfig ? userStorage : { ...userStorage, enabled: false, endpoint: "", bucket: "", accessKeyId: "", secretAccessKey: "" } } : {}),
                ...(latestConfig.syncWebDAVStorageConfig || remoteWebDAVStorageSyncEnabled ? { webdav: latestConfig.syncWebDAVStorageConfig ? userWebDAVStorage : { ...userWebDAVStorage, enabled: false, endpoint: "", username: "", password: "" } } : {}),
            };
            if (allowUserStorageProvider && Object.keys(providers).length) {
                await syncUserStorageProvider(token, providers);
                setRemoteStorageSyncEnabled(latestConfig.syncStorageConfig);
                setRemoteWebDAVStorageSyncEnabled(latestConfig.syncWebDAVStorageConfig);
            }

            clearImageStorageCache();
            clearFileStorageCache();
            setConfigDialogOpen(false);
            const missingCore = !savedDefaultsPayload.defaults.image.model || !savedDefaultsPayload.defaults.video.model || !savedDefaultsPayload.defaults.text.model;
            if (missingCore) {
                message.warning("部分默认模型尚未设置，配置已保存");
            } else {
                message.success(shouldPromptContinue ? "配置已保存，请继续刚才的请求" : "配置已保存");
            }
            clearPromptContinue();
        } catch (error) {
            message.error(error instanceof Error ? error.message : "保存配置失败");
        } finally {
            setSavingConfig(false);
        }
    };

    const busy = loadingKeys || confirmingKeys || refreshingModels || savingConfig;

    return (
        <Modal
            title={
                <div>
                    <div className="text-lg font-semibold">配置与用户偏好</div>
                    <div className="mt-1 text-xs font-normal text-[var(--ant-color-text-secondary)]">管理同源 Sub2API API Key 启用集合、默认模型与画布创作偏好</div>
                </div>
            }
            open={isConfigOpen}
            width={920}
            centered
            onCancel={() => setConfigDialogOpen(false)}
            styles={{ body: { maxHeight: "74vh", overflowY: "auto", paddingRight: 16 } }}
            footer={
                <div className="flex flex-wrap items-center justify-end gap-2">
                    <Button onClick={() => setConfigDialogOpen(false)}>取消</Button>
                    <Button type="primary" loading={savingConfig} onClick={() => void finishConfig()}>
                        保存配置
                    </Button>
                </div>
            }
        >
            <div className="space-y-5 pt-1">
                {/* 第一阶段：Sub2API API Key 勾选与模型同步 */}
                <section className="space-y-3 rounded-xl border border-[var(--ant-color-border-secondary)] bg-[var(--ant-color-fill-quaternary)] p-4">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <div className="text-sm font-semibold">1. 选择要启用的 Sub2API API Key</div>
                            <div className="mt-0.5 text-xs text-[var(--ant-color-text-secondary)]">勾选并确认启用后，系统会逐把向固定网关拉取可用模型，浏览器不保存 Key 明文。</div>
                        </div>
                        <Button size="small" icon={<RefreshCw className="size-3.5" />} loading={loadingKeys} disabled={confirmingKeys || refreshingModels} onClick={() => void reloadSub2APIKeys()}>
                            刷新清单
                        </Button>
                    </div>

                    {listSyncError ? <Alert type="warning" showIcon message="Key 清单同步失败，已保留此前已核验的启用集合与默认模型" description={listSyncError} /> : null}

                    {!loadingKeys && keys.length === 0 && !listSyncError ? (
                        <div className="rounded-lg border border-dashed border-[var(--ant-color-border)] bg-[var(--ant-color-bg-container)] px-4 py-6 text-center">
                            <div className="text-sm font-medium">请前往 Sub2API 创建 API Key</div>
                            <div className="mt-1 text-xs text-[var(--ant-color-text-secondary)]">当前 Sub2API 账号下尚无 API Key，创建完成后返回此处点击刷新即可启用。</div>
                            <div className="mt-4 flex flex-col justify-center gap-2 sm:flex-row">
                                <Button type="primary" href="/keys" target="_blank" rel="noreferrer" icon={<ExternalLink className="size-3.5" />}>
                                    前往 Sub2API 创建 Key
                                </Button>
                                <Button loading={loadingKeys} onClick={() => void reloadSub2APIKeys()}>
                                    创建完成，刷新列表
                                </Button>
                            </div>
                        </div>
                    ) : keys.length > 0 ? (
                        <>
                            {availableKeys.length > 0 && enabledKeys.length === 0 ? (
                                <Alert type="info" showIcon message="请先勾选下方要使用的 API Key，并点击「确认启用」自动拉取模型。" />
                            ) : null}

                            <div className="max-h-60 space-y-2 overflow-y-auto pr-1">
                                {keys.map((item) => {
                                    const checked = checkedKeyIds.includes(item.id);
                                    const statusBadge = upstreamStatusLabel(item.upstreamStatus);
                                    return (
                                        <label
                                            key={item.id}
                                            className={`flex cursor-pointer flex-col gap-2 rounded-lg border bg-[var(--ant-color-bg-container)] px-3 py-2.5 transition sm:flex-row sm:items-center sm:justify-between ${checked ? "border-[var(--ant-color-primary)]" : "border-[var(--ant-color-border-secondary)]"} ${!item.available ? "cursor-not-allowed opacity-60" : ""}`}
                                        >
                                            <div className="flex min-w-0 items-start gap-2.5">
                                                <Checkbox
                                                    checked={checked}
                                                    disabled={!item.available || confirmingKeys || refreshingModels}
                                                    onChange={(event) => {
                                                        const nextChecked = event.target.checked;
                                                        setCheckedKeyIds((prev) => (nextChecked ? Array.from(new Set([...prev, item.id])) : prev.filter((id) => id !== item.id)));
                                                    }}
                                                />
                                                <div className="min-w-0">
                                                    <div className="flex flex-wrap items-center gap-1.5">
                                                        <span className="truncate text-sm font-medium">{item.name}</span>
                                                        {item.groupName ? <Tag className="!m-0">{item.groupName}</Tag> : null}
                                                        {item.platform ? <Tag color="blue" className="!m-0">{item.platform}</Tag> : null}
                                                        <Tag color={statusBadge.color} className="!m-0">{statusBadge.text}</Tag>
                                                    </div>
                                                    {item.enabled ? (
                                                        <div className="mt-1 text-xs text-[var(--ant-color-text-secondary)]">
                                                            {item.syncStale ? (
                                                                <span className="text-[var(--ant-color-warning)]">刷新失败（保留上次 {item.models.length} 个模型，尚未刷新）：{item.syncError}</span>
                                                            ) : item.syncError ? (
                                                                <span className="text-[var(--ant-color-error)]">模型同步失败：{item.syncError}</span>
                                                            ) : item.lastSyncedAt ? (
                                                                <span>已同步 {item.models.length} 个模型</span>
                                                            ) : (
                                                                <span>等待拉取模型</span>
                                                            )}
                                                        </div>
                                                    ) : null}
                                                </div>
                                            </div>
                                            {item.enabled ? <Tag color="processing" className="!m-0 self-start sm:self-center">已启用</Tag> : null}
                                        </label>
                                    );
                                })}
                            </div>

                            <div className="flex flex-col gap-2 pt-1 sm:flex-row sm:items-center sm:justify-between">
                                <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                                    <Button type={hasUnconfirmedKeyChanges ? "primary" : "default"} loading={confirmingKeys} disabled={busy && !confirmingKeys} onClick={() => void handleConfirmEnabled()} className="w-full sm:w-auto">
                                        确认启用
                                    </Button>
                                    <Button loading={refreshingModels} disabled={enabledKeys.length === 0 || (busy && !refreshingModels)} onClick={() => void handleRefreshModels()} className="w-full sm:w-auto">
                                        拉取模型
                                    </Button>
                                </div>
                                <div className="text-xs text-[var(--ant-color-text-secondary)]">
                                    已启用 {enabledKeys.length} / {keys.length} 把 Key
                                    {hasUnconfirmedKeyChanges ? <span className="ml-2 text-[var(--ant-color-warning)]">（勾选已变更，请点击确认启用）</span> : null}
                                </div>
                            </div>
                        </>
                    ) : null}
                </section>

                {/* 第二阶段：四类能力默认 { keyId, model } 级联选择（宽屏双列对齐，窄屏单列堆叠） */}
                <section className="space-y-3 rounded-xl border border-[var(--ant-color-border-secondary)] p-4">
                    <div>
                        <div className="text-sm font-semibold">2. 默认模型选择（先选 Key，再选模型）</div>
                        <div className="mt-0.5 text-xs text-[var(--ant-color-text-secondary)]">每种能力独立绑定一把已启用 Key 及该 Key 下的可用模型；切换 Key 时自动清空旧模型。</div>
                    </div>

                    <div className="space-y-3">
                        {capabilityRows.map((row) => {
                            const currentItem = draftDefaults[row.key] || { keyId: 0, model: "" };
                            const keyCandidates = row.capability === "audio" ? enabledKeys.filter((k) => (k.audioModels || []).length > 0) : enabledKeys;
                            const selectedKey = keyCandidates.find((k) => k.id === currentItem.keyId);
                            const modelCandidates = selectedKey ? modelsForKeyCapability(selectedKey, row.capability) : [];
                            return (
                                <div key={row.key} className="rounded-lg border border-[var(--ant-color-border-secondary)] bg-[var(--ant-color-fill-quaternary)] p-3">
                                    <div className="grid grid-cols-1 gap-2.5 md:grid-cols-[120px_minmax(0,1fr)_minmax(0,1fr)] md:items-center">
                                        <div>
                                            <div className="text-sm font-medium">{row.label}</div>
                                            <div className="text-xs text-[var(--ant-color-text-secondary)]">{row.description}</div>
                                        </div>
                                        <Select
                                            allowClear
                                            showSearch
                                            optionFilterProp="label"
                                            value={selectedKey ? currentItem.keyId : undefined}
                                            disabled={keyCandidates.length === 0}
                                            placeholder={row.capability === "audio" && enabledKeys.length > 0 && keyCandidates.length === 0 ? "已启用 Key 均无可用音频模型" : enabledKeys.length === 0 ? "请先在上方确认启用 Key" : "选择 API Key"}
                                            options={keyCandidates.map((k) => ({
                                                value: k.id,
                                                label: `${sub2APIKeyDisplayLabel(k)} (${modelsForKeyCapability(k, row.capability).length})`,
                                            }))}
                                            onChange={(value) => changeCapabilityKey(row.key, value)}
                                        />
                                        <Select
                                            allowClear
                                            showSearch
                                            optionFilterProp="label"
                                            value={currentItem.model || undefined}
                                            disabled={!selectedKey || modelCandidates.length === 0}
                                            placeholder={!selectedKey ? "请先选择左侧 API Key" : modelCandidates.length === 0 ? "该 Key 暂无此类可用模型" : "选择默认模型"}
                                            options={modelCandidates.map((m) => ({
                                                value: m,
                                                label: m,
                                            }))}
                                            onChange={(value) => changeCapabilityModel(row.key, value)}
                                        />
                                    </div>
                                    {currentItem.reselectRequired ? (
                                        <div className="mt-2 text-xs text-[var(--ant-color-warning)]">
                                            {currentItem.invalidReason || "原默认配置已失效，请重新选择有效的 API Key 与模型"}
                                        </div>
                                    ) : null}
                                </div>
                            );
                        })}
                    </div>
                </section>

                {/* 画布与音频偏好 */}
                <Form layout="vertical" requiredMark={false}>
                    <div className="grid gap-4 md:grid-cols-4">
                        <Form.Item label="画布默认生图张数" extra="新建画布生图和配置节点默认使用，单个节点仍可单独覆盖。" className="mb-4">
                            <Input
                                type="number"
                                min={1}
                                max={15}
                                value={config.canvasImageCount}
                                onChange={(event) => updateConfig("canvasImageCount", event.target.value)}
                                onBlur={(event) => updateConfig("canvasImageCount", normalizeImageCount(event.target.value))}
                            />
                        </Form.Item>
                        {geminiTts ? (
                            <Form.Item label="默认 Gemini 音色" className="mb-4">
                                <Select showSearch optionFilterProp="label" value={normalizeGeminiTtsVoice(config.geminiTtsVoice)} options={geminiTtsVoiceOptions} onChange={(value) => updateConfig("geminiTtsVoice", value)} />
                            </Form.Item>
                        ) : isMimoPresetTtsModel(selectedAudioModel) ? (
                            <Form.Item label="默认 MiMo 音色" className="mb-4">
                                <Select value={config.mimoTtsVoice} options={[...mimoTtsVoiceOptions]} onChange={(value) => updateConfig("mimoTtsVoice", value)} />
                            </Form.Item>
                        ) : isMimoVoiceDesignModel(selectedAudioModel) ? (
                            <Form.Item label="默认音色描述" className="mb-4">
                                <Input value={config.mimoVoiceDesignPrompt} placeholder="例如：年轻女性，声音清亮自然，有亲和力。" onChange={(event) => updateConfig("mimoVoiceDesignPrompt", event.target.value)} />
                            </Form.Item>
                        ) : isMimoTtsModel(selectedAudioModel) ? null : (
                            <Form.Item label="默认音频声音" className="mb-4">
                                {grokTts ? (
                                    <GrokTtsVoiceSelect config={audioConfig} model={selectedAudioModel} value={config.grokTtsVoice} enabled={isConfigOpen && Boolean(selectedAudioModel)} onChange={(value) => updateConfig("grokTtsVoice", value)} />
                                ) : officialMiniMaxTts ? (
                                    <MiniMaxTtsVoiceSelect config={audioConfig} model={selectedAudioModel} value={normalizeMiniMaxTtsVoice(config.miniMaxTtsVoice)} enabled={isConfigOpen && Boolean(selectedAudioModel)} onChange={(value) => updateConfig("miniMaxTtsVoice", value)} />
                                ) : (
                                    <Select
                                        showSearch={miniMaxTts}
                                        optionFilterProp="label"
                                        value={glmTts ? normalizeGlmTtsVoice(config.glmTtsVoice) : miniMaxTts ? normalizeMiniMaxTtsVoice(config.miniMaxTtsVoice) : config.audioVoice}
                                        options={glmTts ? glmTtsVoiceOptions : miniMaxTts ? miniMaxTtsVoiceOptions : audioVoiceOptions}
                                        onChange={(value) => updateConfig(glmTts ? "glmTtsVoice" : miniMaxTts ? "miniMaxTtsVoice" : "audioVoice", value)}
                                    />
                                )}
                            </Form.Item>
                        )}
                        {grokTts ? (
                            <Form.Item label="默认音频语言" className="mb-4">
                                <Select value={normalizeGrokTtsLanguage(config.grokTtsLanguage)} options={grokTtsLanguageOptions} showSearch optionFilterProp="label" onChange={(value) => updateConfig("grokTtsLanguage", value)} />
                            </Form.Item>
                        ) : null}
                        {!geminiTts ? (
                            <Form.Item label="默认音频格式" className="mb-4">
                                <Select
                                    value={isMimoTtsModel(selectedAudioModel) ? config.mimoTtsFormat : glmTts ? normalizeGlmTtsFormat(config.glmTtsFormat) : miniMaxTts ? normalizeMiniMaxTtsFormat(config.miniMaxTtsFormat) : grokTts ? normalizeGrokTtsFormat(config.grokTtsFormat) : config.audioFormat}
                                    options={isMimoTtsModel(selectedAudioModel) ? [...mimoTtsFormatOptions] : glmTts ? glmTtsFormatOptions : miniMaxTts ? miniMaxTtsFormatOptions : grokTts ? grokTtsFormatOptions : audioFormatOptions}
                                    onChange={(value) => (isMimoTtsModel(selectedAudioModel) ? updateConfig("mimoTtsFormat", value) : updateConfig(glmTts ? "glmTtsFormat" : miniMaxTts ? "miniMaxTtsFormat" : grokTts ? "grokTtsFormat" : "audioFormat", value))}
                                />
                            </Form.Item>
                        ) : null}
                        {!geminiTts && !isMimoTtsModel(selectedAudioModel) ? (
                            <Form.Item label="默认音频语速" className="mb-4">
                                <Input
                                    type="number"
                                    min={glmTts || miniMaxTts ? 0.5 : grokTts ? 0.7 : 0.25}
                                    max={glmTts || miniMaxTts ? 2 : grokTts ? 1.5 : 4}
                                    step={0.05}
                                    value={glmTts ? config.glmTtsSpeed : miniMaxTts ? config.miniMaxTtsSpeed : grokTts ? config.grokTtsSpeed : config.audioSpeed}
                                    onChange={(event) => updateConfig(glmTts ? "glmTtsSpeed" : miniMaxTts ? "miniMaxTtsSpeed" : grokTts ? "grokTtsSpeed" : "audioSpeed", event.target.value)}
                                    onBlur={(event) =>
                                        updateConfig(
                                            glmTts ? "glmTtsSpeed" : miniMaxTts ? "miniMaxTtsSpeed" : grokTts ? "grokTtsSpeed" : "audioSpeed",
                                            glmTts ? normalizeGlmTtsSpeed(event.target.value) : miniMaxTts ? normalizeMiniMaxTtsSpeed(event.target.value) : grokTts ? normalizeGrokTtsSpeed(event.target.value) : normalizeAudioSpeedValue(event.target.value),
                                        )
                                    }
                                />
                            </Form.Item>
                        ) : null}
                    </div>

                    <Form.Item label="已有内容的节点再次生成时" className="mb-4">
                        <Radio.Group value={config.nodeRegenerateBehavior} onChange={(event) => updateConfig("nodeRegenerateBehavior", event.target.value)} className="!grid grid-cols-1 gap-2 sm:grid-cols-2">
                            <Radio value="overwrite">
                                <span className="block text-sm font-medium">覆盖当前节点</span>
                                <span className="mt-0.5 block text-xs opacity-60">直接替换该节点的内容和参数</span>
                            </Radio>
                            <Radio value="new-node">
                                <span className="block text-sm font-medium">新建衍生节点</span>
                                <span className="mt-0.5 block text-xs opacity-60">保留当前节点，新建节点承接生成结果</span>
                            </Radio>
                        </Radio.Group>
                    </Form.Item>

                    <div className="mb-4 grid gap-3 sm:grid-cols-2 md:grid-cols-4">
                        <FeatureSwitch title="流式传输" description="开启后请求追加 stream，支持读取中间输出。" checked={Boolean(config.streamImages)} onChange={(checked) => updateConfig("streamImages", checked ? "1" : "")} />
                        <FeatureSwitch title="返回 Base64 图片" description="开启后 Image API 请求追加 response_format: b64_json。" checked={Boolean(config.responseFormatB64Json)} onChange={(checked) => updateConfig("responseFormatB64Json", checked ? "1" : "")} />
                        <FeatureSwitch title="Codex CLI 兼容模式" description="开启后减少不兼容参数并追加防提示词改写前缀。" checked={Boolean(config.codexCli)} onChange={(checked) => updateConfig("codexCli", checked ? "1" : "")} />
                        <FeatureSwitch title="视频音频生成" description="视频默认生成同步音频。" checked={config.videoGenerateAudio === "true"} onChange={(checked) => updateConfig("videoGenerateAudio", String(checked))} />
                    </div>

                    {allowUserStorageProvider ? (
                        <>
                            <section className="mb-4 rounded-xl border border-[var(--ant-color-border-secondary)] bg-[var(--ant-color-fill-quaternary)] p-3">
                                <div className="flex flex-wrap items-center justify-between gap-3">
                                    <div>
                                        <div className="text-sm font-medium">用户 S3/R2 存储</div>
                                        <div className="mt-1 text-xs text-[var(--ant-color-text-secondary)]">
                                            开启后，新生成图片和媒体文件优先保存到你的 S3 兼容对象存储。
                                            {storageUsageText ? <>当前容量：{storageUsageText}</> : null}
                                        </div>
                                    </div>
                                    <div className="flex shrink-0 flex-wrap items-center justify-end gap-2">
                                        <Button size="small" loading={measuringStorageType === "s3"} onClick={() => void measureStorage(userStorage)}>
                                            统计容量
                                        </Button>
                                        <span className="text-xs text-[var(--ant-color-text-secondary)]">路径 / 子域名</span>
                                        <Switch size="small" checked={userStorage.bucketInHost} onChange={(bucketInHost) => setUserStorage((value) => ({ ...value, bucketInHost }))} />
                                        <span className="text-xs text-[var(--ant-color-text-secondary)]">自动同步</span>
                                        <Switch size="small" checked={config.syncStorageConfig} onChange={(checked) => updateConfig("syncStorageConfig", checked)} />
                                        <Switch checked={userStorage.enabled} disabled={userWebDAVStorage.enabled} onChange={(enabled) => setUserStorage((value) => ({ ...value, enabled }))} />
                                    </div>
                                </div>
                                {userStorage.enabled ? (
                                    <div className="mt-3 grid gap-3 md:grid-cols-2">
                                        <Input value={userStorage.name} placeholder="配置名称" onChange={(event) => setUserStorage((value) => ({ ...value, name: event.target.value }))} />
                                        <Input value={userStorage.endpoint} placeholder="Endpoint，例如 https://<account>.r2.cloudflarestorage.com" onChange={(event) => setUserStorage((value) => ({ ...value, endpoint: event.target.value }))} />
                                        <Input value={userStorage.region} placeholder="Region，R2 通常为 auto" onChange={(event) => setUserStorage((value) => ({ ...value, region: event.target.value }))} />
                                        <Input value={userStorage.bucket} placeholder="Bucket 名称" onChange={(event) => setUserStorage((value) => ({ ...value, bucket: event.target.value }))} />
                                        <Input value={userStorage.accessKeyId} placeholder="Access Key ID" onChange={(event) => setUserStorage((value) => ({ ...value, accessKeyId: event.target.value }))} />
                                        <Input.Password value={userStorage.secretAccessKey} placeholder="Secret Access Key" onChange={(event) => setUserStorage((value) => ({ ...value, secretAccessKey: event.target.value }))} />
                                        <Input value={userStorage.publicBaseUrl} placeholder="公开访问地址，例如 https://pub-xxx.r2.dev" onChange={(event) => setUserStorage((value) => ({ ...value, publicBaseUrl: event.target.value }))} />
                                        <Input value={userStorage.pathPrefix} placeholder="保存路径前缀，例如 images" onChange={(event) => setUserStorage((value) => ({ ...value, pathPrefix: event.target.value }))} />
                                    </div>
                                ) : null}
                            </section>
                            <section className="mb-4 rounded-xl border border-[var(--ant-color-border-secondary)] bg-[var(--ant-color-fill-quaternary)] p-3">
                                <div className="flex flex-wrap items-center justify-between gap-3">
                                    <div>
                                        <div className="text-sm font-medium">WebDAV 存储</div>
                                        <div className="mt-1 text-xs text-[var(--ant-color-text-secondary)]">
                                            开启后，新生成图片和媒体文件优先保存到你的 WebDAV。
                                            {webDAVStorageUsageText ? <>当前容量：{webDAVStorageUsageText}</> : null}
                                        </div>
                                    </div>
                                    <div className="flex shrink-0 flex-wrap items-center justify-end gap-2">
                                        <Button size="small" loading={measuringStorageType === "webdav"} onClick={() => void measureStorage(userWebDAVStorage)}>
                                            统计容量
                                        </Button>
                                        <span className="text-xs text-[var(--ant-color-text-secondary)]">自动同步</span>
                                        <Switch size="small" checked={config.syncWebDAVStorageConfig} onChange={(checked) => updateConfig("syncWebDAVStorageConfig", checked)} />
                                        <Switch checked={userWebDAVStorage.enabled} disabled={userStorage.enabled} onChange={(enabled) => setUserWebDAVStorage((value) => ({ ...value, enabled }))} />
                                    </div>
                                </div>
                                {userWebDAVStorage.enabled ? (
                                    <div className="mt-3 grid gap-3 md:grid-cols-2">
                                        <Input value={userWebDAVStorage.name} placeholder="配置名称" onChange={(event) => setUserWebDAVStorage((value) => ({ ...value, name: event.target.value }))} />
                                        <Input value={userWebDAVStorage.endpoint} placeholder="WebDAV 地址" onChange={(event) => setUserWebDAVStorage((value) => ({ ...value, endpoint: event.target.value }))} />
                                        <Input value={userWebDAVStorage.pathPrefix} placeholder="远程目录" onChange={(event) => setUserWebDAVStorage((value) => ({ ...value, pathPrefix: event.target.value }))} />
                                        <Input value={userWebDAVStorage.username} placeholder="用户名" onChange={(event) => setUserWebDAVStorage((value) => ({ ...value, username: event.target.value }))} />
                                        <Input.Password value={userWebDAVStorage.password} placeholder="密码 / 应用密码" onChange={(event) => setUserWebDAVStorage((value) => ({ ...value, password: event.target.value }))} />
                                    </div>
                                ) : null}
                            </section>
                        </>
                    ) : null}

                    {(!isMimoTtsModel(selectedAudioModel) || isMimoPresetTtsModel(selectedAudioModel) || isMimoVoiceCloneModel(selectedAudioModel)) && !glmTts && !grokTts && !miniMaxTts ? (
                        <Form.Item label="默认音频指令" className="mb-4">
                            <Input.TextArea rows={2} value={config.audioInstructions} placeholder="例如：自然、温暖、适合旁白。" onChange={(event) => updateConfig("audioInstructions", event.target.value)} />
                        </Form.Item>
                    ) : null}

                    <Form.Item label="系统提示词" className="mb-0">
                        <Input.TextArea rows={3} value={config.systemPrompt} placeholder="例如：你是一位擅长电影感写实摄影的视觉导演。" onChange={(event) => updateConfig("systemPrompt", event.target.value)} />
                    </Form.Item>
                </Form>
            </div>
        </Modal>
    );
}

function FeatureSwitch({ title, description, checked, onChange }: { title: string; description: string; checked: boolean; onChange: (checked: boolean) => void }) {
    return (
        <div className="rounded-lg border border-[var(--ant-color-border-secondary)] px-3 py-2">
            <div className="flex items-center justify-between gap-3">
                <div className="text-sm font-medium">{title}</div>
                <Switch checked={checked} onChange={onChange} />
            </div>
            <div className="mt-1 text-xs leading-5 text-[var(--ant-color-text-secondary)]">{description}</div>
        </div>
    );
}

function normalizeImageCount(value: string) {
    return String(Math.max(1, Math.min(15, Math.floor(Math.abs(Number(value)) || 3))));
}

function formatBytes(bytes: number) {
    if (bytes < 1024) return `${bytes}B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)}KB`;
    return `${(bytes / 1024 / 1024).toFixed(1)}MB`;
}
