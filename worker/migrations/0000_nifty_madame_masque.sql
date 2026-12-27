CREATE TABLE `short_urls` (
	`id` integer PRIMARY KEY AUTOINCREMENT NOT NULL,
	`code` text NOT NULL,
	`origin` text NOT NULL,
	`creator_ip` text DEFAULT '' NOT NULL,
	`created_at` integer NOT NULL
);
--> statement-breakpoint
CREATE UNIQUE INDEX `short_urls_code_unique` ON `short_urls` (`code`);