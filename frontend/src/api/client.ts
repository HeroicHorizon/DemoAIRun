export const UNREACHABLE_MESSAGE = 'Unable to reach the server. Please try again later.';
export const DUPLICATE_EMAIL_MESSAGE = 'A user with this email already exists.';

export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
    public fields: Record<string, string> = {},
  ) {
    super(message);
  }
}

export const baseUrl = (import.meta.env.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${baseUrl}${path}`, {
      ...init,
      headers: { 'Content-Type': 'application/json', ...init.headers },
    });
  } catch {
    throw new ApiError(UNREACHABLE_MESSAGE, 0);
  }
  let body: any = null;
  try {
    body = await res.json();
  } catch {
    /* non-JSON body */
  }
  if (res.ok && body?.success) return body.data as T;
  if (res.status === 503 || res.status === 502 || res.status === 504) {
    throw new ApiError(UNREACHABLE_MESSAGE, res.status);
  }
  if (res.status === 409) throw new ApiError(DUPLICATE_EMAIL_MESSAGE, 409);
  throw new ApiError(body?.error?.message ?? 'Something went wrong.', res.status, body?.error?.fields ?? {});
}
