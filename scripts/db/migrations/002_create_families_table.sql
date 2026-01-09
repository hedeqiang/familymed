-- 002_create_families_table.sql
-- 家庭表

CREATE TABLE IF NOT EXISTS families (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    name            VARCHAR(64) NOT NULL COMMENT '家庭名称',
    creator_id      BIGINT UNSIGNED NOT NULL COMMENT '创建者ID',
    invite_code     VARCHAR(16) NOT NULL UNIQUE COMMENT '邀请码',
    avatar          VARCHAR(255) DEFAULT NULL COMMENT '家庭头像',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_creator (creator_id),
    INDEX idx_invite_code (invite_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='家庭表';
