-- 创建用户表
CREATE TABLE `users` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `username` varchar(150) COLLATE utf8mb4_unicode_ci NOT NULL,
    `password` varchar(128) COLLATE utf8mb4_unicode_ci NOT NULL,
    `is_active` boolean NOT NULL DEFAULT TRUE,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_users_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建用户信息表
CREATE TABLE `user_infos` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `head_img` varchar(200) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `nick_name` varchar(200) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `user_id` bigint unsigned NOT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_user_infos_user_id` (`user_id`),
    KEY `fk_user_infos_user` (`user_id`),
    CONSTRAINT `fk_user_infos_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建栏目表
CREATE TABLE `categories` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `name` varchar(80) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `parent_id` bigint unsigned DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_categories_parent` (`parent_id`),
    CONSTRAINT `fk_categories_parent` FOREIGN KEY (`parent_id`) REFERENCES `categories` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建文章表
CREATE TABLE `articles` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `title` varchar(80) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `cover` varchar(300) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `description` varchar(200) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `content` text COLLATE utf8mb4_unicode_ci,
    `view_count` bigint DEFAULT 0,
    `is_deleted` boolean NOT NULL DEFAULT FALSE,
    `user_id` bigint unsigned NOT NULL,
    `category_id` bigint unsigned DEFAULT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `deleted_at` datetime(3) DEFAULT NULL,
    `deleted_by` bigint unsigned DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_articles_user` (`user_id`),
    KEY `fk_articles_category` (`category_id`),
    KEY `fk_articles_deleted_user` (`deleted_by`),
    CONSTRAINT `fk_articles_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
    CONSTRAINT `fk_articles_category` FOREIGN KEY (`category_id`) REFERENCES `categories` (`id`),
    CONSTRAINT `fk_articles_deleted_user` FOREIGN KEY (`deleted_by`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建评论表
CREATE TABLE `comments` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `text` varchar(120) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `user_id` bigint unsigned NOT NULL,
    `article_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_comments_user` (`user_id`),
    KEY `fk_comments_article` (`article_id`),
    CONSTRAINT `fk_comments_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
    CONSTRAINT `fk_comments_article` FOREIGN KEY (`article_id`) REFERENCES `articles` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建收藏表
CREATE TABLE `favorites` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `user_id` bigint unsigned NOT NULL,
    `article_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_favorites_user` (`user_id`),
    KEY `fk_favorites_article` (`article_id`),
    CONSTRAINT `fk_favorites_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
    CONSTRAINT `fk_favorites_article` FOREIGN KEY (`article_id`) REFERENCES `articles` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建点赞表
CREATE TABLE `likes` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `user_id` bigint unsigned NOT NULL,
    `article_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_likes_user` (`user_id`),
    KEY `fk_likes_article` (`article_id`),
    CONSTRAINT `fk_likes_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
    CONSTRAINT `fk_likes_article` FOREIGN KEY (`article_id`) REFERENCES `articles` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建打赏订单表
CREATE TABLE `pay_orders` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `order_id` varchar(80) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `price` varchar(80) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `status` boolean NOT NULL DEFAULT FALSE,
    `user_id` bigint unsigned NOT NULL,
    `article_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_pay_orders_user` (`user_id`),
    KEY `fk_pay_orders_article` (`article_id`),
    CONSTRAINT `fk_pay_orders_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`),
    CONSTRAINT `fk_pay_orders_article` FOREIGN KEY (`article_id`) REFERENCES `articles` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建任务管理表
CREATE TABLE `job_manages` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `content` varchar(80) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
    `is_complete` boolean NOT NULL DEFAULT FALSE,
    `user_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    `updated_at` datetime(3) DEFAULT NULL,
    `finished_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `fk_job_manages_user` (`user_id`),
    CONSTRAINT `fk_job_manages_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 创建Token表
CREATE TABLE `tokens` (
    `id` bigint unsigned NOT NULL AUTO_INCREMENT,
    `key` varchar(40) COLLATE utf8mb4_unicode_ci NOT NULL,
    `user_id` bigint unsigned NOT NULL,
    `created_at` datetime(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `idx_tokens_key` (`key`),
    UNIQUE KEY `idx_tokens_user_id` (`user_id`),
    KEY `fk_tokens_user` (`user_id`),
    CONSTRAINT `fk_tokens_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;