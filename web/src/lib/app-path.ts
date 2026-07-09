const BASE_PATH = (process.env.NEXT_PUBLIC_BASE_PATH || "").replace(/\/+$/, "");

export function appPath(path: string) {
    if (!BASE_PATH) return path;
    if (!path.startsWith("/")) return `${BASE_PATH}/${path}`;
    if (path === "/") return BASE_PATH;
    return `${BASE_PATH}${path}`;
}
