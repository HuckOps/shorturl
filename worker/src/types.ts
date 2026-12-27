/** 兼容两类密钥绑定：普通 secret_text / .dev.vars 字符串，或 Secrets Store 绑定（需异步 .get()） */
type SecretBinding = string | { get(): Promise<string> };

type Env = {
  Bindings: {
    DB: D1Database;
    ASSETS: Fetcher;
    /** Turnstile 前端站点密钥（公开） */
    TURNSTILE_SITE_KEY?: SecretBinding;
    /** Turnstile 服务端密钥（保密） */
    TURNSTILE_SECRET?: SecretBinding;
  };
};

/** 读取绑定值：Secrets Store 绑定走 .get()，纯字符串直接返回 */
async function readSecret(v: SecretBinding | undefined): Promise<string> {
  if (!v) return "";
  return typeof v === "string" ? v : await v.get();
}

export { readSecret };
export type { Env, SecretBinding };
