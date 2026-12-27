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

## 部署（全链路 Terraform 管理）

生产环境（**slnk.cc.cd**）全部资源由 `huckops_tf` 仓库的 `shorturl.tf` 管理，Terraform Cloud 在 push 后自动 apply：
D1 数据库、Worker 脚本（bundle + 静态前端 + 绑定 + Turnstile 密钥）、Turnstile widget、自定义域名、限流规则。
**不再使用 `wrangler deploy` 部署生产**（`wrangler.jsonc` 仅供本地开发与 D1 迁移）。

```bash
cd worker
npm run sync:tf -- C:\Users\Admin\Desktop\huckops_tf   # 构建 bundle → 同步到 TF 仓库 shorturl-worker/
# 然后提交 & 推送 huckops_tf，TFC 自动 apply
```

**首次建库后迁移一次**（TF 新建的 D1 是空库）：

```bash
npx wrangler d1 migrations apply shorturl --remote
```

## Turnstile

由 TF 自动接线：`cloudflare_turnstile_widget.shorturl` 的 sitekey/secret 经 `secret_text` 绑定直接注入 Worker，零人工。
本地开发用 `.dev.vars` 里的官方测试密钥（永远通过）；生产为真实密钥。

## 接口

| 路由 | 说明 |
|---|---|
| `GET /api/config` | 返回 Turnstile siteKey |
| `POST /api/shorten` | `{origin, turnstileToken}` → `{ok, code, shortUrl}`；Turnstile 校验 + URL 白名单(http/https) + 参数化写入 |
| `GET /m/:code` | 302 跳转（D1 参数化查询，防注入） |
| `GET /` | 静态首页（Worker 静态资源托管） |
