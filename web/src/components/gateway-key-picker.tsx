"use client";

import { KeyRound } from "lucide-react";

import { Select, SelectContent, SelectItem, SelectTrigger } from "@/components/ui/select";
import { cn } from "@/lib/utils";
import type { AiConfig } from "@/stores/use-config-store";

type GatewayKeyPickerProps = {
    config: AiConfig;
    value: number;
    onChange: (keyId: number) => void;
    className?: string;
    fullWidth?: boolean;
    placeholder?: string;
};

export function GatewayKeyPicker({ config, value, onChange, className, fullWidth = false, placeholder = "选择 Key" }: GatewayKeyPickerProps) {
    if (config.configSource !== "gateway") return null;

    const current = value ? String(value) : "";
    const currentKey = config.gatewayKeys.find((key) => key.id === value);

    return (
        <Select value={current} onValueChange={(nextValue) => onChange(Number(nextValue) || 0)}>
            <SelectTrigger
                className={cn(
                    "canvas-composer-model-picker h-8 max-w-full gap-2 rounded-full border border-input bg-transparent px-3 text-sm font-normal shadow-sm transition-colors",
                    fullWidth ? "w-full min-w-0 justify-start" : "w-fit min-w-[9rem] justify-start",
                    "data-[state=open]:border-ring data-[state=open]:ring-2 data-[state=open]:ring-ring/20",
                    className,
                )}
                onMouseDown={(event) => event.stopPropagation()}
                onPointerDown={(event) => event.stopPropagation()}
                title={currentKey ? gatewayKeyLabel(currentKey) : placeholder}
            >
                <KeyRound className="size-4 shrink-0 opacity-70" />
                <span className="min-w-0 flex-1 truncate text-left">{currentKey ? gatewayKeyLabel(currentKey) : placeholder}</span>
            </SelectTrigger>
            <SelectContent
                data-canvas-no-zoom
                className="z-[1200] w-72 max-w-[calc(100vw-24px)] rounded-xl border border-border/70 bg-popover p-1 shadow-xl"
                position="popper"
                align="start"
                side="bottom"
                sideOffset={6}
                onPointerDown={(event) => event.stopPropagation()}
                onMouseDown={(event) => event.stopPropagation()}
            >
                {config.gatewayKeys.length ? (
                    config.gatewayKeys.map((key) => (
                        <SelectItem key={key.id} value={String(key.id)} textValue={gatewayKeyLabel(key)}>
                            <span className="flex min-w-0 items-center gap-2">
                                <KeyRound className="size-4 shrink-0 opacity-70" />
                                <span className="truncate">{gatewayKeyLabel(key)}</span>
                            </span>
                        </SelectItem>
                    ))
                ) : (
                    <SelectItem value="__empty__" disabled>
                        请先登录并刷新当前账号配置
                    </SelectItem>
                )}
            </SelectContent>
        </Select>
    );
}

function gatewayKeyLabel(key: AiConfig["gatewayKeys"][number]) {
    return `${key.name || `Key #${key.id}`} ${key.key}`;
}
