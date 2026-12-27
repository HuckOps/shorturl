type Env = {
  Bindings: {
    DB: D1Database;
    ASSETS: Fetcher;
    /** Turnstile 前端站点密钥（公开），wrangler.jsonc vars 或 secret */
    TURNSTILE_SITE_KEY?: string;
    /** Turnstile 服务端密钥（保密） */
    TURNSTILE_SECRET?: string;
  };
};

export type { Env };
