# shorturl（Cloudflare 版）

Cloudflare 全栈短链服务：Hono + Drizzle + D1 + Workers Assets，单 Worker 同时提供 API、短链跳转与前端页面。

## 功能

- 匿名创建短链：Turnstile 人机验证 + URL 白名单（http/https）+ 参数化写入
- `/m/:code` 302 跳转：D1 参数化查询（防注入）+ Cache API 边缘缓存
- 无管理、无登录：短链创建后不可变
- 深色渐变玻璃拟态前端（单文件，无构建步骤）

## 开发

```bash
cd worker
npm install
npm run db:apply:local
npm run dev          # http://127.0.0.1:8787（用 Turnstile 官方测试密钥，永远通过）
```

## 部署（Cloudflare Workers Builds + Terraform）

生产环境 **slnk.cc.cd** 的 Worker 脚本与前端由 **Cloudflare Workers Builds 直连本仓库**：push `master` 自动构建并 `npx wrangler deploy`。
基础设施（D1 数据库、Turnstile widget、自定义域名、限流规则）由 `huckops_tf` 仓库的 `shorturl.tf` 管理，Terraform Cloud 在 push 后自动 apply：

- Workers Builds 配置：仓库 `HuckOps/shorturl`、分支 `master`、Root directory `worker`、Build command `npm ci`、Deploy command `npx wrangler deploy`
- 日常发版：直接 `git push` 到 `master`，无需手动同步产物或操作 Terraform
- D1 表结构迁移（首次建库后执行一次）：

```bash
cd worker
npx wrangler d1 migrations apply shorturl --remote
```

## Turnstile

生产 Turnstile 真实密钥保存在 Worker 的 `secret_text` 绑定中（`TURNSTILE_SITE_KEY` / `TURNSTILE_SECRET`，`wrangler deploy` 默认保留，不会随 Builds 发版丢失）；
widget 本身由 `huckops_tf` 的 `cloudflare_turnstile_widget.shorturl` 管理。
本地开发用 `.dev.vars` 里的官方测试密钥（永远通过）；生产为真实密钥。

## 接口

| 路由 | 说明 |
|---|---|
| `GET /api/config` | 返回 Turnstile siteKey |
| `POST /api/shorten` | `{origin, turnstileToken}` → `{ok, code, shortUrl}`；Turnstile 校验 + URL 白名单(http/https) + 参数化写入 |
| `GET /m/:code` | 302 跳转（D1 参数化查询，防注入） |
| `GET /` | 静态首页（Worker 静态资源托管） |

## 目录结构

```
worker/
  src/           Hono API · Drizzle schema · Turnstile 校验
  public/        前端单页 index.html
  migrations/    D1 迁移
  scripts/       sync-tf.mjs（构建 bundle 并同步到 huckops_tf 仓库）
```
