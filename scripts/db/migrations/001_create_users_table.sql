-- 001_create_users_table.sql
-- 用户表

CREATE TABLE IF NOT EXISTS users (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    openid          VARCHAR(64) NOT NULL UNIQUE COMMENT '微信openid',
    union_id        VARCHAR(64) DEFAULT NULL COMMENT '微信unionid',
    nickname        VARCHAR(64) DEFAULT NULL COMMENT '昵称',
    avatar          VARCHAR(255) DEFAULT NULL COMMENT '头像URL',
    phone           VARCHAR(20) DEFAULT NULL COMMENT '手机号',
    gender          TINYINT DEFAULT 0 COMMENT '性别:0未知,1男,2女',
    status          TINYINT DEFAULT 1 COMMENT '状态:1正常,0禁用',
    vip_level       TINYINT DEFAULT 0 COMMENT 'VIP等级',
    vip_expire_at   DATETIME DEFAULT NULL COMMENT 'VIP过期时间',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_openid (openid),
    INDEX idx_phone (phone)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';
