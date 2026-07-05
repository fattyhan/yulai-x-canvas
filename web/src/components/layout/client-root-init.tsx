"use client";

import type { ReactNode } from "react";
import { useEffect } from "react";

import { fetchGatewayChannelConfig } from "@/services/api/gateway";
import { useConfigStore } from "@/stores/use-config-store";

export function ClientRootInit({ children }: { children: ReactNode }) {
    const updateConfig = useConfigStore((state) => state.updateConfig);
    const applyGatewayChannelConfig = useConfigStore((state) => state.applyGatewayChannelConfig);
    const config = useConfigStore((state) => state.config);

    useEffect(() => {
        if (config.configSource !== "gateway" && process.env.NEXT_PUBLIC_GATEWAY_CONFIG_ENABLED !== "true") return;
        let cancelled = false;
        void fetchGatewayChannelConfig()
            .then((gatewayConfig) => {
                if (!cancelled) applyGatewayChannelConfig(gatewayConfig);
            })
            .catch(() => {
                if (!cancelled) updateConfig("gatewaySnapshotError", "");
            });
        return () => {
            cancelled = true;
        };
    }, [applyGatewayChannelConfig, config.configSource, updateConfig]);

    return <>{children}</>;
}
