import { sqliteTable, integer, text } from "drizzle-orm/sqlite-core";

/** 短链表：匿名创建（Turnstile 人机验证防滥用），无用户体系 */
export const shortUrls = sqliteTable("short_urls", {
  id: integer("id").primaryKey({ autoIncrement: true }),
  /** 短码，base62，7 位 */
  code: text("code").notNull().unique(),
  /** 原始链接 */
  origin: text("origin").notNull(),
  /** 创建者 IP（仅用于滥用追溯，不对外展示） */
  creatorIp: text("creator_ip").notNull().default(""),
  createdAt: integer("created_at").notNull(),
});
