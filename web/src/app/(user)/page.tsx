"use client";

import { ArrowRight } from "lucide-react";
import { useEffect, useState } from "react";
import { App, Button, Image, Tag } from "antd";

import { fetchPrompts, type Prompt } from "@/services/api/prompts";
import { navigationTools } from "@/constant/navigation-tools";
import { appPath } from "@/lib/app-path";
import { cn } from "@/lib/utils";

const promptTraceText = "让每一次灵动都有迹可循，让每一次开始都更进一步。";

export default function IndexPage() {
    const { message } = App.useApp();
    const [primaryTool] = navigationTools;
    const [promptShowcase, setPromptShowcase] = useState<Prompt[]>([]);
    const [previewIndex, setPreviewIndex] = useState(0);
    const [previewOpen, setPreviewOpen] = useState(false);
    const [typedTrace, setTypedTrace] = useState("");

    useEffect(() => {
        void fetchPrompts({ pageSize: 12 })
            .then((data) => setPromptShowcase(data.items))
            .catch((error) => message.error(error instanceof Error ? error.message : "获取提示词失败"));
    }, [message]);

    useEffect(() => {
        let index = 0;
        let timer: ReturnType<typeof setTimeout>;
        const typeNext = () => {
            setTypedTrace(promptTraceText.slice(0, index));
            if (index < promptTraceText.length) {
                index += 1;
                timer = setTimeout(typeNext, 95);
                return;
            }
            timer = setTimeout(() => {
                index = 0;
                setTypedTrace("");
                timer = setTimeout(typeNext, 240);
            }, 3000);
        };
        typeNext();
        return () => clearTimeout(timer);
    }, []);

    return (
        <main className="watercolor-app-shell relative h-full overflow-y-auto text-[#16394d] dark:text-[#edfaff]">
            <section className="relative mx-auto min-h-[calc(100vh-4rem)] max-w-7xl overflow-hidden px-6">
                <div className="pointer-events-none absolute left-[15%] top-24 size-24">
                    <div className="absolute inset-1 animate-pulse rounded-full bg-[radial-gradient(circle,#b9f0e7_0%,rgba(185,240,231,0.38)_42%,transparent_72%)] blur-xl" />
                    <div className="relative flex size-20 animate-bounce items-center justify-center rounded-[1.75rem] border border-white/70 bg-white/65 shadow-[0_18px_45px_rgba(69,152,172,0.22)] backdrop-blur-md [animation-duration:2.8s] dark:border-white/10 dark:bg-[#17304a]/70 dark:shadow-[0_18px_45px_rgba(6,17,31,0.36)]">
                        <img src={appPath("/logo.svg")} alt="" className="size-14 drop-shadow-[0_10px_18px_rgba(55,116,138,0.24)]" />
                    </div>
                </div>
                <div className="pointer-events-none absolute right-[23%] top-[48%] size-20 rounded-full border border-dashed border-[#efb7c8]/70 dark:border-[#5f4968]" />

                <div className="relative flex min-h-[620px] flex-col items-center justify-center pt-10 text-center">
                    <h1 className="ai-title-aurora max-w-5xl text-balance text-5xl font-semibold tracking-normal sm:text-7xl lg:text-8xl">语徕念灵</h1>
                    <p className="mt-8 max-w-3xl text-balance bg-[linear-gradient(90deg,#f38cb8_0%,#f7d774_22%,#75ddac_43%,#70d8f1_62%,#9f8df0_82%,#f38cb8_100%)] bg-clip-text text-lg font-medium leading-8 text-transparent drop-shadow-[0_10px_26px_rgba(71,139,164,0.14)]">
                        织语成思，款款徂徕，AI无限一念生灵
                    </p>
                    <div className="mt-10 flex flex-wrap items-center justify-center gap-3">
                        <Button type="primary" size="large" href={appPath(`/${primaryTool.slug}`)} icon={<ArrowRight className="size-4" />} iconPlacement="end">
                            开始使用
                        </Button>
                        <Button size="large" href={appPath("/canvas")}>
                            打开画布
                        </Button>
                    </div>
                </div>

                <section className="relative mx-auto mb-20 max-w-6xl border-t border-[#b7dce5]/70 pt-12 dark:border-[#38546a]">
                    <div className="mb-8 grid gap-4 md:grid-cols-[1fr_auto_1fr] md:items-start">
                        <div />
                        <div className="max-w-2xl text-center">
                            <h2 className="text-3xl font-semibold text-[#16394d] dark:text-[#edfaff]">留住每一个念头</h2>
                            <p className="mt-3 min-h-7 text-base leading-7 text-[#5d7284] dark:text-[#b6cbd7]" aria-label={promptTraceText}>
                                <span aria-hidden="true">{typedTrace}</span>
                                <span className="typewriter-cursor" aria-hidden="true" />
                            </p>
                        </div>
                        <Button type="link" href={appPath("/prompts")} className="justify-self-center md:justify-self-end" icon={<ArrowRight className="size-4" />} iconPlacement="end">
                            查看提示词库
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
                                    "group relative cursor-pointer overflow-hidden border border-[#c6e6e3] bg-white/70 text-left shadow-[0_18px_50px_rgba(70,139,164,0.10)] dark:border-[#38546a] dark:bg-[#182b3f]/80",
                                    index === 0 && "md:col-span-2 md:row-span-2",
                                    index === 3 && "md:col-span-2",
                                )}
                            >
                                <img src={item.coverUrl} alt={item.title} className="h-full w-full object-cover transition duration-500 group-hover:scale-[1.03]" />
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
                preview={{
                    open: previewOpen,
                    current: previewIndex,
                    onOpenChange: setPreviewOpen,
                    onChange: setPreviewIndex,
                }}
            >
                <div className="hidden">
                    {promptShowcase.map((item) => (
                        <Image key={item.id} src={item.coverUrl} alt={item.title} />
                    ))}
                </div>
            </Image.PreviewGroup>
        </main>
    );
}
