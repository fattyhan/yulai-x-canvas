import { Home } from "lucide-react";
import Link from "next/link";

export default function NotFound() {
    return (
        <div className="watercolor-app-shell flex h-dvh flex-col overflow-hidden text-foreground">
            <main className="flex h-full min-h-0 items-center justify-center overflow-y-auto px-6 py-10 text-[#16394d] dark:text-[#edfaff]">
                <section className="w-full max-w-md text-center">
                    <div className="mx-auto mb-6 flex size-16 items-center justify-center rounded-lg border border-[#b7dce5]/70 bg-white/70 text-2xl font-semibold shadow-sm dark:border-[#38546a] dark:bg-[#182b3f]/80">404</div>
                    <h1 className="text-3xl font-semibold tracking-normal">页面不存在</h1>
                    <p className="mt-3 text-sm leading-6 text-[#5d7284] dark:text-[#b6cbd7]">这个地址没有对应的页面，可能已经移动或被合并到其他入口。</p>
                    <div className="mt-8 flex flex-wrap justify-center gap-3">
                        <Link href="/" className="inline-flex h-10 items-center gap-2 rounded-lg bg-[#238aa5] px-4 text-sm font-medium text-white transition hover:bg-[#16728a] dark:bg-[#8be7ee] dark:text-[#123143] dark:hover:bg-[#b9f5ed]">
                            <Home className="size-4" />
                            返回首页
                        </Link>
                    </div>
                </section>
            </main>
        </div>
    );
}
