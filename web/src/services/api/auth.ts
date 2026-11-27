import { apiGet, apiPost } from "@/services/api/request";

export const AUTH_TOKEN_KEY = "infinite-canvas-auth-token-v1";
export const SUB2API_AUTH_TOKEN_STORAGE_KEY = "auth_token";

export type UserRole = "guest" | "user" | "admin";

export type AuthUser = {
    id: string;
    username: string;
    displayName: string;
    avatarUrl: string;
    role: UserRole;
    createdAt: string;
    updatedAt: string;
};

export type AuthSession = {
    token: string;
    user: AuthUser;
};

export function readSub2APIAuthToken() {
    if (typeof window === "undefined") return "";
    try {
        return (window.localStorage.getItem(SUB2API_AUTH_TOKEN_STORAGE_KEY) || "").trim();
    } catch {
        return "";
    }
}

export async function exchangeSub2APISession(sub2apiToken: string) {
    return apiPost<AuthSession>("/api/auth/sub2api", { token: sub2apiToken });
}

export async function fetchCurrentUser(token?: string) {
    return apiGet<AuthUser>("/api/auth/me", undefined, token);
}
