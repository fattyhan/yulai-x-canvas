"use client";

import Link from "next/link";

const links = [
    { href: "/terms/service", label: "服务条款" },
    { href: "/terms/privacy", label: "隐私条款" },
    { href: "/terms/product", label: "产品服务协议" },
];

export function AppFooter() {
    return (
        <footer className="shrink-0 border-t border-[#b7dce5]/60 bg-white/45 px-6 py-3 text-xs text-[#5d7284] backdrop-blur-xl dark:border-[#38546a]/75 dark:bg-[#14263a]/60 dark:text-[#b6cbd7]">
            <div className="mx-auto flex max-w-7xl flex-col items-center justify-between gap-2 sm:flex-row">
                <p>© 2026 语徕科技. 版权所有</p>
                <nav className="flex flex-wrap items-center justify-center gap-x-4 gap-y-1">
                    {links.map((link) => (
                        <Link key={link.href} href={link.href} className="transition hover:text-[#238aa5] dark:hover:text-[#9de8f2]">
                            {link.label}
                        </Link>
                    ))}
                </nav>
            </div>
        </footer>
    );
}
