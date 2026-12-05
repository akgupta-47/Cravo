// One place for service URLs. All three are browser-facing, so they are
// NEXT_PUBLIC_* and point at the ports compose publishes on localhost.
export const AUTH_URL = process.env.NEXT_PUBLIC_AUTH_URL ?? 'http://localhost:5001';
export const CATALOG_URL = process.env.NEXT_PUBLIC_CATALOG_URL ?? 'http://localhost:8000';
export const ORDERS_URL = process.env.NEXT_PUBLIC_ORDERS_URL ?? 'http://localhost:8080';

export const ordersSocketURL = (path: string) =>
  ORDERS_URL.replace(/^http/, 'ws') + path;

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

// The services answer errors in two shapes:
//   Go:      { "error": "message" }
//   FastAPI: { "error": { "message": "...", "component": "..." } } or { "detail": ... }
function errorMessage(body: unknown, fallback: string): string {
  if (body && typeof body === 'object') {
    const b = body as Record<string, unknown>;
    if (typeof b.error === 'string') return b.error;
    if (b.error && typeof b.error === 'object') {
      const m = (b.error as Record<string, unknown>).message;
      if (typeof m === 'string') return m;
    }
    if (typeof b.detail === 'string') return b.detail;
    if (Array.isArray(b.detail) && b.detail[0]?.msg) return String(b.detail[0].msg);
  }
  return fallback;
}

/** fetch + JSON, always sending the `auth` cookie. */
export async function api<T>(base: string, path: string, init: RequestInit & { json?: unknown } = {}): Promise<T> {
  const { json, headers, ...rest } = init;
  const res = await fetch(base + path, {
    credentials: 'include',
    ...rest,
    headers: {
      ...(json !== undefined ? { 'Content-Type': 'application/json' } : {}),
      ...headers,
    },
    body: json !== undefined ? JSON.stringify(json) : rest.body,
  });

  const text = await res.text();
  let body: unknown = null;
  try {
    body = text ? JSON.parse(text) : null;
  } catch {
    body = text;
  }
  if (!res.ok) throw new ApiError(res.status, errorMessage(body, `Request failed (${res.status})`));
  return body as T;
}

export const auth = <T>(path: string, init?: RequestInit & { json?: unknown }) => api<T>(AUTH_URL, path, init);
export const catalog = <T>(path: string, init?: RequestInit & { json?: unknown }) => api<T>(CATALOG_URL, path, init);
export const orders = <T>(path: string, init?: RequestInit & { json?: unknown }) => api<T>(ORDERS_URL, path, init);

export const rupees = (n: number | undefined | null) => {
  const v = Math.round((n ?? 0) * 100) / 100;
  const paise = Number.isInteger(v) ? 0 : 2; // ₹56, but ₹198.80 not ₹198.8
  return `₹${v.toLocaleString('en-IN', { minimumFractionDigits: paise, maximumFractionDigits: paise })}`;
};
