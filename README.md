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

## 部署（全链路 Terraform 管理）

生产环境 **slnk.cc.cd** 的全部资源由 `huckops_tf` 仓库的 `shorturl.tf` 管理，Terraform Cloud 在 push 后自动 apply：
D1 数据库、Turnstile widget、Worker 脚本（bundle + 静态前端 + 绑定 + Turnstile 密钥）、自定义域名、限流规则。
**不使用 `wrangler deploy` 部署生产**（`wrangler.jsonc` 仅供本地开发与 D1 迁移）。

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

## 目录结构

```
worker/
  src/           Hono API · Drizzle schema · Turnstile 校验
  public/        前端单页 index.html
  migrations/    D1 迁移
  scripts/       sync-tf.mjs（构建 bundle 并同步到 huckops_tf 仓库）
```
