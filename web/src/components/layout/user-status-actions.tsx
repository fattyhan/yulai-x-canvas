"use client";

import type { CSSProperties } from "react";
import { useState } from "react";
import { App } from "antd";
import { Keyboard, LogOut, Settings2 } from "lucide-react";

import { AnimatedThemeToggler } from "@/components/ui/animated-theme-toggler";
import { logoutGatewaySession } from "@/services/api/gateway";
import { appPath } from "@/lib/app-path";
import { canvasThemes } from "@/lib/canvas-theme";
import { useConfigStore } from "@/stores/use-config-store";
import { useThemeStore } from "@/stores/use-theme-store";

type UserStatusActionsProps = {
    showConfig?: boolean;
    variant?: "default" | "canvas";
    onOpenShortcuts?: () => void;
};

export function UserStatusActions({ showConfig = true, variant = "default", onOpenShortcuts }: UserStatusActionsProps) {
    const { message } = App.useApp();
    const [loggingOut, setLoggingOut] = useState(false);
    const theme = useThemeStore((state) => state.theme);
    const setTheme = useThemeStore((state) => state.setTheme);
    const config = useConfigStore((state) => state.config);
    const updateConfig = useConfigStore((state) => state.updateConfig);
    const openConfigDialog = useConfigStore((state) => state.openConfigDialog);
    const canvasTheme = canvasThemes[theme];
    const naturalIconClass = "inline-flex size-7 shrink-0 items-center justify-center text-stone-600 transition hover:text-stone-950 dark:text-stone-300 dark:hover:text-white [&_svg]:size-4";
    const iconStyle: CSSProperties | undefined = variant === "canvas" ? { color: canvasTheme.node.text } : undefined;
    const canLogout = Boolean(config.gatewayUser || config.gatewayAccessToken || config.gatewaySelectedKeyId);

    const logout = async () => {
        setLoggingOut(true);
        try {
            await logoutGatewaySession();
            message.success("已退出登录");
        } catch (error) {
            message.warning(error instanceof Error ? error.message : "退出登录失败，已清理本地登录态");
        } finally {
            updateConfig("gatewayAccessToken", "");
            updateConfig("gatewayUser", null);
            updateConfig("gatewayKeys", []);
            updateConfig("gatewayGroups", []);
            updateConfig("gatewayModels", []);
            updateConfig("gatewayImageModels", []);
            updateConfig("gatewayVideoModels", []);
            updateConfig("gatewayTextModels", []);
            updateConfig("gatewaySelectedKeyId", 0);
            setLoggingOut(false);
            window.location.href = appPath("/");
        }
    };

    return (
        <div className="inline-flex shrink-0 items-center gap-1">
            {showConfig ? (
                <button type="button" className={naturalIconClass} style={iconStyle} onClick={() => openConfigDialog(false)} aria-label="配置" title="配置">
                    <Settings2 className="size-4" />
                </button>
            ) : null}
            <AnimatedThemeToggler theme={theme} onThemeChange={setTheme} className={naturalIconClass} style={iconStyle} aria-label="切换主题" title={theme === "dark" ? "切换到浅色主题" : "切换到深色主题"} />
            {canLogout ? (
                <button type="button" className={`${naturalIconClass} ${loggingOut ? "pointer-events-none opacity-60" : ""}`} style={iconStyle} onClick={() => void logout()} aria-label="退出登录" title="退出登录" disabled={loggingOut}>
                    <LogOut className="size-4" />
                </button>
            ) : null}
            {onOpenShortcuts ? (
                <button type="button" className={naturalIconClass} style={iconStyle} onClick={onOpenShortcuts} aria-label="快捷键" title="快捷键">
                    <Keyboard className="size-4" />
                </button>
            ) : null}
        </div>
    );
}
