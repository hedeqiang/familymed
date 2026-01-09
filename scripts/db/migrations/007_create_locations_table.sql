-- 007_create_locations_table.sql
-- 位置表

CREATE TABLE IF NOT EXISTS locations (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    parent_id       BIGINT UNSIGNED DEFAULT NULL COMMENT '父位置ID',
    name            VARCHAR(64) NOT NULL COMMENT '位置名称',
    icon            VARCHAR(32) DEFAULT NULL COMMENT '图标',
    level           TINYINT DEFAULT 1 COMMENT '层级',
    sort_order      INT DEFAULT 0 COMMENT '排序',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_family (family_id),
    INDEX idx_parent (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='位置表';
