# shorturl（Cloudflare 版）

原 Go + Gin + GORM + Redis + OIDC 版本已完整保留在仓库根目录（`handlers/`、`services/` 等仅作参考，不再使用）。
**`worker/` 是当前生效的 Cloudflare 全栈实现**：Hono + Drizzle + D1，前端静态页由同一 Worker 托管。

## 与原版的差异

| 变更 | 说明 |
|---|---|
| ✂️ 移除短链管理 | 删除管理页、分页列表、启停接口（`/api/shorturls` 相关全部下线） |
| ✂️ 移除登录 | 删除 OIDC（前后端），创建短链不再需要账号 |
| ✅ CF 适配 | Go 后端重写为 Workers TS：D1 替代 MySQL/PG，随机 base62 短码替代 Redis+布隆过滤器+雪花ID |
| ✅ CF 人机验证 | Turnstile：前端组件 + 服务端 siteverify 校验，防匿名滥用 |
| ✨ 前端重做 | 单文件现代 UI（渐变+玻璃拟态），无构建步骤 |

## 开发

```bash
cd worker
npm install
npm run db:apply:local
npm run dev          # http://127.0.0.1:8787（用 Turnstile 官方测试密钥，永远通过）
```

## 部署

```bash
cd worker
npx wrangler d1 create shorturl            # 把 database_id 填入 wrangler.jsonc
npm run db:apply:remote
npx wrangler secret put TURNSTILE_SECRET   # 真实 Turnstile 密钥（见下）
npm run deploy
```

## 接入真实 Turnstile

1. CF 控制台 → Turnstile → Add widget（域名填你的 workers.dev 域名或自定义域）
2. 拿到 **Site Key**（公开）：替换 `worker/wrangler.jsonc` 里 `TURNSTILE_SITE_KEY` 后重新 deploy
3. 拿到 **Secret Key**（保密）：`npx wrangler secret put TURNSTILE_SECRET`
4. 本地测试一直可用官方测试密钥（`1x000…AA`），生产务必换真实密钥

## 接口

| 路由 | 说明 |
|---|---|
| `GET /api/config` | 返回 Turnstile siteKey |
| `POST /api/shorten` | `{origin, turnstileToken}` → `{ok, code, shortUrl}`；Turnstile 校验 + URL 白名单(http/https) + 参数化写入 |
| `GET /m/:code` | 302 跳转（D1 参数化查询，防注入） |
| `GET /` | 静态首页（Worker 静态资源托管） |
