import type { Metadata } from "next";
import Script from "next/script";
import { AntdRegistry } from "@ant-design/nextjs-registry";
import { AppProviders } from "@/components/layout/app-providers";
import "antd/dist/reset.css";
import "./globals.css";
import React from "react";

export const metadata: Metadata = {
    title: "语徕念灵",
    description: "语徕念灵创作工具",
};

export default function RootLayout({
    children,
}: Readonly<{
    children: React.ReactNode;
}>) {
    return (
        <html lang="zh-CN" suppressHydrationWarning className="font-sans">
            <body
                className="text-foreground antialiased"
                style={{
                    fontFamily: '"SF Pro Display","SF Pro Text","PingFang SC","Microsoft YaHei","Helvetica Neue",sans-serif',
                }}
            >
                <Script
                    id="theme-script"
                    strategy="beforeInteractive"
                    dangerouslySetInnerHTML={{
                        __html: `try{var s=JSON.parse(localStorage.getItem("infinite-canvas:theme_store")||"{}");var t=s.state&&s.state.theme==="light"?"light":"dark";document.documentElement.classList.toggle("dark",t==="dark");document.documentElement.style.colorScheme=t}catch(e){}`,
                    }}
                />
                <Script
                    id="hydration-extension-attribute-cleanup"
                    strategy="beforeInteractive"
                    dangerouslySetInnerHTML={{
                        __html: `try{(function(){var a="data-eusoft-scrollable-element";var s="["+a+"]";var c=function(n){if(!n||n.nodeType!==1)return;if(n.hasAttribute&&n.hasAttribute(a))n.removeAttribute(a);if(n.querySelectorAll)n.querySelectorAll(s).forEach(function(el){el.removeAttribute(a)})};var cleanup=function(){c(document.documentElement)};cleanup();var o=new MutationObserver(function(ms){ms.forEach(function(m){c(m.target);m.addedNodes&&m.addedNodes.forEach(c)})});o.observe(document.documentElement,{subtree:true,childList:true,attributes:true,attributeFilter:[a]});window.addEventListener("load",function(){setTimeout(function(){cleanup();o.disconnect()},3000)},{once:true})})()}catch(e){}`,
                    }}
                />
                <AntdRegistry>
                    <AppProviders>{children}</AppProviders>
                </AntdRegistry>
            </body>
        </html>
    );
}
