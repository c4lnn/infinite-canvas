"use client";

import { ArrowRight, Plus } from "lucide-react";
import { useEffect, useState } from "react";
import { App, Button, Image, Tag } from "antd";
import { useRouter } from "next/navigation";

import { withBasePath } from "@/constant/env";
import { fetchPrompts, type Prompt } from "@/services/api/prompts";
import { cn } from "@/lib/utils";
import { useCanvasStore } from "./canvas/stores/use-canvas-store";

const promptCoverPlaceholder = withBasePath("/logo.svg");

function getHomePromptCover(coverUrl: string) {
    if (!coverUrl?.trim()) return promptCoverPlaceholder;
    try {
        const url = new URL(coverUrl, window.location.href);
        if (url.origin === window.location.origin && url.protocol === window.location.protocol) return url.href;
    } catch {
        return promptCoverPlaceholder;
    }
    return promptCoverPlaceholder;
}

export default function IndexPage() {
    const { message } = App.useApp();
    const router = useRouter();
    const createProject = useCanvasStore((state) => state.createProject);
    const hydrated = useCanvasStore((state) => state.hydrated);
    const [promptShowcase, setPromptShowcase] = useState<Prompt[]>([]);
    const [previewIndex, setPreviewIndex] = useState(0);
    const [previewOpen, setPreviewOpen] = useState(false);

    useEffect(() => {
        void fetchPrompts({ pageSize: 12 })
            .then(({ items }) => setPromptShowcase(items.map((item) => ({ ...item, coverUrl: getHomePromptCover(item.coverUrl) }))))
            .catch((error) => message.error(error instanceof Error ? error.message : "获取提示词失败"));
    }, [message]);

    const createAndEnter = () => {
        if (!hydrated) {
            message.info("画布数据正在加载，请稍后再试");
            return;
        }
        const titles = new Set(useCanvasStore.getState().projects.map(({ title }) => title));
        let title = "无限画布";
        for (let i = 1; titles.has(title); i++) title = `无限画布 ${i}`;
        router.push(`/canvas/${createProject(title)}`);
    };

    return (
        <main className="relative h-full overflow-x-hidden overflow-y-auto bg-background bg-[radial-gradient(#e5e7eb_1px,transparent_1px)] [background-size:16px_16px] text-stone-950 dark:bg-[radial-gradient(rgba(245,245,244,.18)_1px,transparent_1px)] dark:text-stone-100">
            <section className="relative mx-auto min-h-[calc(100vh-4rem)] max-w-7xl px-6">
                <section className="relative flex min-h-[620px] flex-col items-center justify-center py-10 text-center sm:py-14">
                    <h1 className="text-4xl font-semibold tracking-tight text-stone-950 sm:text-5xl dark:text-stone-100">无限画布</h1>
                    <p className="mt-4 max-w-xl text-base leading-7 text-stone-500 dark:text-stone-400">
                        用节点生成和编辑图片，所有提示词、参考和结果保存在同一张画布。
                    </p>
                    <Button type="primary" size="large" className="mt-8" icon={<Plus className="size-4" />} disabled={!hydrated} onClick={createAndEnter}>
                        新建画布
                    </Button>
                </section>

                <section className="relative mx-auto mb-20 max-w-6xl border-t border-stone-200 pt-12 dark:border-stone-800">
                    <div className="mb-8 grid gap-4 md:grid-cols-[1fr_auto] md:items-start">
                        <div className="max-w-2xl">
                            <h2 className="text-3xl font-semibold text-stone-950 dark:text-stone-100">沉淀每一次好结果</h2>
                            <p className="mt-3 text-base leading-7 text-stone-500 dark:text-stone-400">收藏稳定出图的提示词、参考风格和结果图片，让下一次创作从已有经验开始。</p>
                        </div>
                        <Button type="link" href={withBasePath("/prompts")} className="justify-self-center md:justify-self-end" icon={<ArrowRight className="size-4" />} iconPlacement="end">
                            提示词库
                        </Button>
                    </div>

                    <div className="grid auto-rows-[210px] gap-4 md:grid-cols-4">
                        {promptShowcase.map((item, index) => (
                            <button
                                key={item.id}
                                type="button"
                                onClick={() => {
                                    setPreviewIndex(index);
                                    setPreviewOpen(true);
                                }}
                                className={cn(
                                    "group relative cursor-pointer overflow-hidden border border-stone-200 bg-stone-100 text-left dark:border-stone-800 dark:bg-stone-900",
                                    index === 0 && "md:col-span-2 md:row-span-2",
                                    index === 3 && "md:col-span-2",
                                )}
                            >
                                <img
                                    src={item.coverUrl}
                                    alt={item.title}
                                    className={cn(
                                        "h-full w-full transition duration-500 group-hover:scale-[1.03]",
                                        item.coverUrl === promptCoverPlaceholder ? "object-contain p-12 opacity-60 dark:invert" : "object-cover",
                                    )}
                                />
                                <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/70 via-black/35 to-transparent p-4 text-white">
                                    <div className="mb-2 flex flex-wrap gap-1.5">
                                        {item.tags.slice(0, 2).map((tag) => (
                                            <Tag key={tag} variant="filled" className="m-0 bg-white/15 text-[11px] text-white backdrop-blur">
                                                {tag}
                                            </Tag>
                                        ))}
                                    </div>
                                    <h3 className="text-sm font-medium">{item.title}</h3>
                                    <p className="mt-1 line-clamp-2 text-xs leading-5 text-white/75">{item.prompt}</p>
                                </div>
                            </button>
                        ))}
                    </div>
                </section>
            </section>
            <Image.PreviewGroup
                items={promptShowcase.map((item) => ({
                    src: item.coverUrl,
                    alt: item.title,
                }))}
                preview={{
                    open: previewOpen,
                    current: previewIndex,
                    onOpenChange: setPreviewOpen,
                    onChange: setPreviewIndex,
                }}
            />
        </main>
    );
}
