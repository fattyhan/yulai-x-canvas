"use client";

import type { ReactNode } from "react";
import { usePathname } from "next/navigation";

import { AppTopNav } from "@/components/layout/app-top-nav";
import { AppFooter } from "@/components/layout/app-footer";
import { GatewayAuthGate } from "@/components/layout/gateway-auth-gate";

const protectedPrefixes = ["/canvas", "/director", "/image", "/video", "/assets"];

export default function UserLayout({ children }: { children: ReactNode }) {
    const pathname = usePathname();
    const needsLogin = protectedPrefixes.some((prefix) => pathname === prefix || pathname.startsWith(`${prefix}/`));
    const hideFooter = /^\/canvas\/[^/]+/.test(pathname) || pathname === "/director";
    const content = <div className="min-h-0 flex-1 overflow-hidden">{children}</div>;

    return (
        <div className="watercolor-app-shell flex h-dvh flex-col overflow-hidden text-foreground">
            <AppTopNav />
            {needsLogin ? <GatewayAuthGate>{content}</GatewayAuthGate> : content}
            {hideFooter ? null : <AppFooter />}
        </div>
    );
}
