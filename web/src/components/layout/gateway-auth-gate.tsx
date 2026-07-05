"use client";

import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { App, Button } from "antd";
import { LoaderCircle, LogIn, RefreshCw } from "lucide-react";

import { fetchGatewayChannelConfig, gatewayLoginUrl, startGatewayLogin } from "@/services/api/gateway";
import { useConfigStore } from "@/stores/use-config-store";

type AuthState = "checking" | "ready" | "login";

export function GatewayAuthGate({ children, autoRedirect = true }: { children: ReactNode; autoRedirect?: boolean }) {
    const { message } = App.useApp();
    const applyGatewayChannelConfig = useConfigStore((state) => state.applyGatewayChannelConfig);
    const [authState, setAuthState] = useState<AuthState>("checking");
    const [loginUrl, setLoginUrl] = useState("");
    const [loading, setLoading] = useState(false);

    const redirectToLogin = () => {
        if (typeof window === "undefined") return;
        const nextLoginUrl = gatewayLoginUrl(window.location.href);
        setLoginUrl(nextLoginUrl);
        window.location.replace(nextLoginUrl);
    };

    const refresh = async () => {
        setLoading(true);
        try {
            const config = await fetchGatewayChannelConfig();
            applyGatewayChannelConfig(config);
            setAuthState("ready");
        } catch (error) {
            setAuthState("login");
            if (autoRedirect && typeof window !== "undefined") {
                redirectToLogin();
                return;
            }
            message.warning(error instanceof Error ? error.message : "请先登录网关账号");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        void refresh();
    }, []);

    if (authState === "ready") return <>{children}</>;
    if (autoRedirect) {
        return (
            <main className="grid h-full place-items-center bg-background px-4 text-foreground">
                <div className="flex flex-col items-center gap-4 text-sm text-stone-500">
                    <div className="flex items-center gap-2">
                        <LoaderCircle className="size-4 animate-spin" />
                        正在跳转网关登录
                    </div>
                    <div className="flex flex-wrap justify-center gap-2">
                        <Button size="small" type="primary" icon={<LogIn className="size-4" />} onClick={redirectToLogin} href={loginUrl || undefined}>
                            重新跳转
                        </Button>
                        <Button size="small" icon={loading ? <LoaderCircle className="size-4 animate-spin" /> : <RefreshCw className="size-4" />} loading={loading} onClick={() => void refresh()}>
                            刷新状态
                        </Button>
                    </div>
                </div>
            </main>
        );
    }

    return (
        <main className="grid h-full place-items-center bg-background px-4 text-foreground">
            <section className="w-full max-w-[420px] rounded-lg border border-stone-200 bg-card p-5 shadow-sm dark:border-stone-800">
                <div className="mb-5">
                    <div className="text-lg font-semibold">登录网关账号</div>
                    <div className="mt-1 text-sm text-stone-500">登录完成后将回到创作平台，并从共享库读取渠道和模型配置。</div>
                </div>
                <div className="space-y-3">
                    <Button type="primary" block icon={<LogIn className="size-4" />} onClick={() => startGatewayLogin(window.location.href)}>
                        跳转网关登录
                    </Button>
                    <Button block icon={loading ? <LoaderCircle className="size-4 animate-spin" /> : <RefreshCw className="size-4" />} loading={loading} onClick={() => void refresh()}>
                        我已登录，刷新状态
                    </Button>
                </div>
            </section>
        </main>
    );
}
