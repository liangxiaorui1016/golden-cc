/** HTTP 工具：文本/JSON 读取，对 429/5xx/网络错误做退避重试，全程响应 AbortSignal。 */

export interface FetchOptions {
  method?: string;
  headers?: Record<string, string>;
  body?: string;
  signal?: AbortSignal;
}

const RETRYABLE = new Set([429, 500, 502, 503, 504]);
const MAX_RETRIES = 2;

function wait(ms: number, signal?: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const timer = setTimeout(resolve, ms);
    signal?.addEventListener(
      "abort",
      () => {
        clearTimeout(timer);
        resolve();
      },
      { once: true },
    );
  });
}

function statusOf(message: string): number | null {
  const match = /^HTTP (\d{3})/.exec(message);
  return match ? Number(match[1]) : null;
}

export async function fetchText(url: string, options: FetchOptions = {}): Promise<string> {
  const { method = "GET", headers, body, signal } = options;
  let last = "";
  for (let attempt = 0; attempt <= MAX_RETRIES; attempt++) {
    if (signal?.aborted) throw new Error("请求已取消");
    try {
      const response = await fetch(url, {
        method,
        headers: { Accept: "*/*", ...(headers ?? {}) },
        body,
        signal,
      });
      if (!response.ok) throw new Error(`HTTP ${response.status}：${url}`);
      return await response.text();
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      if (signal?.aborted) throw error;
      last = message;
      const status = statusOf(message);
      const retryable = status === null || RETRYABLE.has(status);
      if (!retryable || attempt === MAX_RETRIES) throw new Error(message);
      await wait(600 * (attempt + 1), signal);
    }
  }
  throw new Error(last || `请求失败：${url}`);
}

export async function fetchJson<T>(url: string, options: FetchOptions = {}): Promise<T> {
  const text = await fetchText(url, {
    ...options,
    headers: { Accept: "application/json", ...(options.headers ?? {}) },
  });
  try {
    return JSON.parse(text) as T;
  } catch {
    throw new Error(`响应不是合法 JSON：${url}`);
  }
}
