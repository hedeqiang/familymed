-- 003_create_family_users_table.sql
-- 家庭用户关联表

CREATE TABLE IF NOT EXISTS family_users (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    user_id         BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    role            TINYINT DEFAULT 0 COMMENT '角色:0普通,1管理员',
    nickname        VARCHAR(64) DEFAULT NULL COMMENT '家庭内昵称',
    joined_at       DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_family_user (family_id, user_id),
    INDEX idx_user (user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='家庭用户关联表';
