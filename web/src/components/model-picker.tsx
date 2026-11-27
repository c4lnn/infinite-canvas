"use client";

import { useEffect, useId, useMemo, useState } from "react";
import { Cpu } from "lucide-react";

import { withBasePath } from "@/constant/env";
import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/ui/select";
import { useAutoDLWorkflowNames } from "@/hooks/use-autodl-workflow";
import { cn } from "@/lib/utils";
import { filterModelsByCapability, normalizeLocalChannels, type AiConfig, type ModelCapability } from "@/stores/use-config-store";

type ModelPickerProps = {
    config: AiConfig;
    value?: string;
    channelId?: string;
    capability?: ModelCapability;
    onChange: (model: string, channelId?: string) => void;
    className?: string;
    fullWidth?: boolean;
    placeholder?: string;
    onMissingConfig?: () => void;
};

type PickerOption = { key: string; channelId?: string; channelName: string; protocol?: string; baseUrl?: string; model: string };

export function ModelPicker({ config, value, channelId, capability, onChange, className, fullWidth = false, placeholder = "选择模型", onMissingConfig }: ModelPickerProps) {
    const pickerId = useId();
    const [open, setOpen] = useState(false);

    const channelOptions = useMemo<PickerOption[]>(() => {
        return normalizeLocalChannels(config).flatMap((channel) =>
            filterModelsByCapability(channel.models ?? [], capability, channel.protocol || "", channel.modelCapabilities).map((model) => ({
                key: `${channel.id}::${model}`,
                channelId: channel.id,
                channelName: channel.name || "API Key",
                protocol: channel.protocol,
                baseUrl: channel.baseUrl,
                model,
            })),
        );
    }, [capability, config]);

    const duplicateModelCounts = useMemo(() => {
        const counts = new Map<string, number>();
        for (const opt of channelOptions) {
            if (opt.model) {
                counts.set(opt.model, (counts.get(opt.model) || 0) + 1);
            }
        }
        return counts;
    }, [channelOptions]);

    const modelLabel = useAutoDLWorkflowNames(channelOptions);
    const currentOption = useMemo<PickerOption | undefined>(() => {
        if (!value) return undefined;
        if (channelId) {
            const exact = channelOptions.find((item) => item.model === value && item.channelId === channelId);
            if (exact) return exact;
        }
        return channelOptions.find((item) => item.model === value);
    }, [channelId, channelOptions, value]);

    const options = channelOptions;
    const current = value || "";
    const currentValue = current && currentOption ? currentOption.key : "";
    const triggerText = useMemo(() => {
        if (!current) return placeholder;
        const baseLabel = modelLabel(current, currentOption) || current;
        if (currentOption?.channelName && (duplicateModelCounts.get(current) || 0) > 1) {
            return `${baseLabel} (${currentOption.channelName})`;
        }
        return baseLabel;
    }, [current, currentOption, duplicateModelCounts, modelLabel, placeholder]);

    useEffect(() => {
        if (value && currentOption?.channelId && !channelId) {
            onChange(value, currentOption.channelId);
        }
    }, [channelId, currentOption, onChange, value]);

    useEffect(() => {
        const closeOtherPicker = (event: Event) => {
            if ((event as CustomEvent<string>).detail !== pickerId) setOpen(false);
        };
        window.addEventListener("model-picker-open", closeOtherPicker);
        return () => window.removeEventListener("model-picker-open", closeOtherPicker);
    }, [pickerId]);

    return (
        <Select
            open={open}
            value={current ? currentValue : ""}
            onOpenChange={(nextOpen) => {
                if (nextOpen && !options.length && onMissingConfig) {
                    onMissingConfig();
                    return;
                }
                if (nextOpen) window.dispatchEvent(new CustomEvent("model-picker-open", { detail: pickerId }));
                setOpen(nextOpen);
            }}
            onValueChange={(nextValue) => {
                const option = options.find((item) => item.key === nextValue);
                if (!option) return;
                onChange(option.model, option.channelId);
            }}
        >
            <SelectTrigger
                className={cn(
                    "canvas-composer-model-picker h-8 w-fit max-w-full gap-2 rounded-full border border-input bg-transparent px-3 text-sm font-normal shadow-sm transition-colors",
                    fullWidth ? "w-full min-w-0 justify-start" : "min-w-[9rem] justify-start",
                    "data-[state=open]:border-ring data-[state=open]:ring-2 data-[state=open]:ring-ring/20",
                    className,
                )}
                onMouseDown={(event) => event.stopPropagation()}
                onPointerDown={(event) => event.stopPropagation()}
                title={currentOption ? `${current} · ${currentOption.channelName}` : current || placeholder}
            >
                <ModelIcon model={current} />
                <span className="canvas-model-picker-text min-w-0 flex-1 truncate text-left">{triggerText}</span>
            </SelectTrigger>
            <SelectContent
                data-canvas-no-zoom
                className="z-[1200] w-96 max-w-[calc(100vw-24px)] rounded-xl border border-border/70 bg-popover p-1 shadow-xl"
                position="popper"
                align="start"
                side="bottom"
                sideOffset={6}
                onPointerDown={(event) => event.stopPropagation()}
                onMouseDown={(event) => event.stopPropagation()}
            >
                {options.length ? (
                    options.map((option) => (
                        <SelectItem key={option.key} value={option.key} textValue={`${modelLabel(option.model, option)} ${option.model} ${option.channelName}`}>
                            <ModelLabel model={option.model} label={modelLabel(option.model, option)} channelName={option.channelName} />
                        </SelectItem>
                    ))
                ) : (
                    <SelectItem value="__empty__" disabled>
                        请先在配置中启用 Sub2API Key 并拉取模型
                    </SelectItem>
                )}
            </SelectContent>
        </Select>
    );
}

function ModelLabel({ model, label, channelName }: { model: string; label?: string; channelName?: string }) {
    return (
        <span className="flex min-w-0 items-center gap-2">
            <ModelIcon model={model} />
            <span className="truncate" title={model}>{label || model}</span>
            {channelName ? <span className="ml-auto max-w-40 shrink-0 truncate text-xs opacity-60" title={channelName}>{channelName}</span> : null}
        </span>
    );
}

function ModelIcon({ model }: { model: string }) {
    const icon = resolveModelIcon(model);
    return icon ? <img src={icon} alt="" className="size-4 shrink-0 dark:invert" /> : <Cpu className="size-4 shrink-0 opacity-70" />;
}

function resolveModelIcon(model: string) {
    const name = model.toLowerCase();
    if (name.includes("claude") || name.includes("anthropic")) return withBasePath("/icons/claude.svg");
    if (name.includes("gemini") || name.includes("google")) return withBasePath("/icons/gemini.svg");
    if (name.includes("gpt") || name.includes("openai")) return withBasePath("/icons/openai.svg");
    if (name.includes("grok")) return withBasePath("/icons/grok.svg");
    if (name.includes("deepseek")) return withBasePath("/icons/deepseek.svg");
    if (name.includes("glm")) return withBasePath("/icons/glm.svg");
    return "";
}
