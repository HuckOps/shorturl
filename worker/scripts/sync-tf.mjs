#!/usr/bin/env node
// 构建 Worker 产物并同步到 huckops_tf 仓库（生产 Worker 全链路由 Terraform 管理）。
// 用法: node scripts/sync-tf.mjs <huckops_tf 仓库路径>   （或设 TF_REPO 环境变量）
// 同步后: git -C <tf> add shorturl-worker && commit && push → TFC 自动 apply
import { execSync } from "node:child_process";
import { cpSync, mkdirSync, rmSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const tfRepo = process.argv[2] || process.env.TF_REPO;
if (!tfRepo) {
  console.error("用法: node scripts/sync-tf.mjs <huckops_tf 路径> （或设 TF_REPO 环境变量）");
  process.exit(1);
}

const dist = resolve(root, "dist");
rmSync(dist, { recursive: true, force: true });
execSync("npx wrangler deploy --dry-run --outdir dist", { cwd: root, stdio: "inherit" });

const out = resolve(tfRepo, "shorturl-worker");
mkdirSync(resolve(out, "public"), { recursive: true });
cpSync(resolve(dist, "index.js"), resolve(out, "index.js"));
cpSync(resolve(root, "public/index.html"), resolve(out, "public/index.html"));
console.log("已同步到", out);
