import { Hono } from "hono";
import { eq } from "drizzle-orm";
import { drizzle } from "drizzle-orm/d1";
import { shortUrls } from "./db/schema";
import { verifyTurnstile } from "./turnstile";
import { readSecret, type Env } from "./types";

const app = new Hono<{ Bindings: Env["Bindings"] }>();

const ALPHABET = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ";

/** base62 随机短码（62^7 ≈ 3.5 万亿，碰撞概率极低） */
function randomCode(len = 7): string {
  const bytes = new Uint8Array(len);
  crypto.getRandomValues(bytes);
  let out = "";
  for (const b of bytes) out += ALPHABET[b % ALPHABET.length];
  return out;
}

function isValidUrl(raw: string): boolean {
  try {
    const u = new URL(raw);
    return (u.protocol === "http:" || u.protocol === "https:") && !!u.hostname;
  } catch {
    return false;
  }
}

function shortUrlOf(requestUrl: string, code: string): string {
  const u = new URL(requestUrl);
  return `${u.protocol}//${u.host}/m/${code}`;
}

/** 前端配置：Turnstile 站点密钥（公开信息） */
app.get("/api/config", async (c) => c.json({ siteKey: await readSecret(c.env.TURNSTILE_SITE_KEY) }));

interface CreateBody { origin?: unknown; turnstileToken?: unknown }

/** 匿名创建短链：Turnstile 人机验证 + URL 校验 + 参数化写入 */
app.post("/api/shorten", async (c) => {
  const secret = await readSecret(c.env.TURNSTILE_SECRET);
  if (!secret) return c.json({ ok: false, error: "服务端未配置 TURNSTILE_SECRET" }, 503);

  let body: CreateBody;
  try {
    body = await c.req.json<CreateBody>();
  } catch {
    return c.json({ ok: false, error: "请求体不是合法 JSON" }, 400);
  }

  const origin = typeof body.origin === "string" ? body.origin.trim() : "";
  const token = typeof body.turnstileToken === "string" ? body.turnstileToken : "";

  if (!isValidUrl(origin)) {
    return c.json({ ok: false, error: "请输入合法的 http(s) 链接" }, 400);
  }

  const ip = c.req.header("CF-Connecting-IP") ?? "";
  if (!(await verifyTurnstile(token, ip, secret))) {
    return c.json({ ok: false, error: "人机验证未通过，请重试" }, 403);
  }

  const db = drizzle(c.env.DB);
  const now = Date.now();
  // 短码冲突重试（唯一约束兜底）
  for (let i = 0; i < 5; i++) {
    const code = randomCode();
    try {
      await db.insert(shortUrls).values({ code, origin, creatorIp: ip, createdAt: now });
      return c.json({ ok: true, code, shortUrl: shortUrlOf(c.req.url, code) });
    } catch (e) {
      const msg = String(e);
      if (!msg.includes("UNIQUE")) {
        return c.json({ ok: false, error: "写入失败，请稍后重试" }, 500);
      }
    }
  }
  return c.json({ ok: false, error: "生成失败，请重试" }, 500);
});

/** 跳转：/m/:code → 302 原始链接
 *  缓存层（Cache API，等效原版 Redis 热点缓存）：
 *  - 短码创建后永不修改，命中结果可长期缓存
 *  - 不存在的短码缓存 60s，防扫描打爆 D1（替代原版布隆过滤器）
 */
app.get("/m/:code", async (c) => {
  const code = c.req.param("code");
  if (!/^[0-9a-zA-Z]{4,16}$/.test(code)) return c.text("无效的短链", 400);

  const cacheKey = new Request(c.req.url);
  const cached = await caches.default.match(cacheKey);
  if (cached) return cached;

  const row = (
    await drizzle(c.env.DB)
      .select({ origin: shortUrls.origin })
      .from(shortUrls)
      .where(eq(shortUrls.code, code))
      .limit(1)
  )[0];

  let res: Response;
  if (row) {
    res = new Response(null, { status: 302, headers: { Location: row.origin, "Cache-Control": "public, max-age=86400" } });
  } else {
    res = new Response("短链不存在或已失效", { status: 404, headers: { "Cache-Control": "public, max-age=60" } });
  }
  c.executionCtx.waitUntil(caches.default.put(cacheKey, res.clone()));
  return res;
});

app.notFound(async (c) => {
  // 非 API 路径交回静态资源（如 404.html），否则返回简单提示
  const res = await c.env.ASSETS.fetch(c.req.raw);
  if (res.status !== 404) return res;
  return c.text("Not Found", 404);
});

export default app;
