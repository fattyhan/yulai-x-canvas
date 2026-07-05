import axios from "axios";
import { nanoid } from "nanoid";

import type { CanvasGatewayIdentity, CanvasGatewaySnapshot, CanvasGatewayTaskSnapshot, CanvasSnapshotEndpoint } from "@/stores/use-config-store";

axios.defaults.withCredentials = true;

type CanvasEnvelope<T> = {
    success: boolean;
    message?: string;
    data: T;
};

type CanvasBackendEnvelope<T> = {
    code: number;
    msg?: string;
    data: T;
};

export type CanvasGatewayChannelConfig = {
    user: CanvasGatewaySnapshot["user"] & { group_key?: string };
    groups: string[];
    keys: NonNullable<CanvasGatewaySnapshot["keys"]>;
    default_key_id: number;
    models: string[];
    image_models: string[];
    video_models: string[];
    text_models: string[];
    audio_models: string[];
    permissions: CanvasGatewaySnapshot["permissions"];
    relay_base_url: string;
    gateway_base_url: string;
    gateway_web_base_url?: string;
    gateway_api_base_url?: string;
    gateway_relay_target_base_url?: string;
    has_relay_token: boolean;
};

const API_BASE = process.env.NEXT_PUBLIC_API_BASE || "http://localhost:1800";

function canvasApiUrl(baseUrl: string, path: string) {
    const normalizedBaseUrl = baseUrl.trim().replace(/\/+$/, "");
    return `${normalizedBaseUrl}/api/canvas/v1${path}`;
}

function canvasHeaders(accessToken?: string) {
    return {
        "X-Request-Id": `canvas-${nanoid()}`,
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
    };
}

function unwrapCanvasResponse<T>(payload: CanvasEnvelope<T>) {
    if (!payload?.success) throw new Error(payload?.message || "网关请求失败");
    return payload.data;
}

function unwrapBackendResponse<T>(payload: CanvasBackendEnvelope<T>) {
    if (payload?.code !== 0) throw new Error(payload?.msg || "请求失败");
    return payload.data;
}

function backendApiUrl(path: string) {
    return `${API_BASE}/api/v1${path}`;
}

export function startGatewayLogin(returnTo = typeof window !== "undefined" ? window.location.href : "/") {
    window.location.replace(gatewayLoginUrl(returnTo));
}

export function gatewayLoginUrl(returnTo = typeof window !== "undefined" ? window.location.href : "/") {
    return backendApiUrl(`/auth/gateway/start?returnTo=${encodeURIComponent(returnTo)}`);
}

export async function fetchGatewayMe() {
    const response = await axios.get<CanvasBackendEnvelope<unknown>>(backendApiUrl("/auth/me"));
    return unwrapBackendResponse(response.data);
}

export async function logoutGatewaySession() {
    const response = await axios.post<CanvasBackendEnvelope<null>>(backendApiUrl("/auth/logout"));
    return unwrapBackendResponse(response.data);
}

export async function fetchGatewayChannelConfig() {
    const response = await axios.get<CanvasBackendEnvelope<CanvasGatewayChannelConfig>>(backendApiUrl("/config/channels"));
    return unwrapBackendResponse(response.data);
}

export async function canvasIntrospect(baseUrl: string, accessToken: string) {
    const response = await axios.get<CanvasEnvelope<CanvasGatewayIdentity>>(canvasApiUrl(baseUrl, "/auth/introspect"), { headers: canvasHeaders(accessToken) });
    return unwrapCanvasResponse(response.data);
}

export async function fetchCanvasSnapshot(baseUrl: string, accessToken: string, endpoint?: CanvasSnapshotEndpoint) {
    const response = await axios.get<CanvasEnvelope<CanvasGatewaySnapshot>>(canvasApiUrl(baseUrl, `/users/me/snapshot${endpoint ? `?endpoint=${endpoint}` : ""}`), { headers: canvasHeaders(accessToken) });
    return unwrapCanvasResponse(response.data);
}

export async function fetchCanvasTask(baseUrl: string, accessToken: string, taskId: string) {
    const response = await axios.get<CanvasEnvelope<CanvasGatewayTaskSnapshot>>(canvasApiUrl(baseUrl, `/tasks/${encodeURIComponent(taskId)}`), { headers: canvasHeaders(accessToken) });
    return unwrapCanvasResponse(response.data);
}
