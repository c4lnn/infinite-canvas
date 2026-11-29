export const APP_VERSION = process.env.NEXT_PUBLIC_APP_VERSION || "dev";

const configuredBasePath = (process.env.NEXT_PUBLIC_BASE_PATH || "/studio").trim();
const rawBasePath = configuredBasePath.replace(/\/+$/, "");
export const BASE_PATH = configuredBasePath === "/" ? "" : rawBasePath ? (rawBasePath.startsWith("/") ? rawBasePath : `/${rawBasePath}`) : "/studio";

export function withBasePath(path: string) {
    if (!BASE_PATH || !path || !path.startsWith("/") || path.startsWith("//")) return path;
    if (path === BASE_PATH || path.startsWith(`${BASE_PATH}/`) || path.startsWith(`${BASE_PATH}?`)) return path;
    return `${BASE_PATH}${path}`;
}

export function stripBasePath(pathname: string) {
    if (!BASE_PATH) return pathname;
    if (pathname === BASE_PATH) return "/";
    if (pathname.startsWith(`${BASE_PATH}/`)) return pathname.slice(BASE_PATH.length);
    return pathname;
}
