-- 009_create_medication_records_table.sql
-- 用药记录表

CREATE TABLE IF NOT EXISTS medication_records (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    user_medicine_id BIGINT UNSIGNED NOT NULL COMMENT '药品ID',
    member_id       BIGINT UNSIGNED NOT NULL COMMENT '成员ID',
    reminder_id     BIGINT UNSIGNED DEFAULT NULL COMMENT '关联提醒ID',
    taken_at        DATETIME NOT NULL COMMENT '服药时间',
    quantity        DECIMAL(10,2) DEFAULT NULL COMMENT '服用数量',
    unit            VARCHAR(16) DEFAULT NULL COMMENT '单位',
    status          TINYINT DEFAULT 1 COMMENT '状态:1已服用,2跳过,3补录',
    symptoms        TEXT DEFAULT NULL COMMENT '服药时症状',
    side_effects    TEXT DEFAULT NULL COMMENT '不良反应',
    notes           TEXT DEFAULT NULL COMMENT '备注',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_family (family_id),
    INDEX idx_member (member_id),
    INDEX idx_medicine (user_medicine_id),
    INDEX idx_taken_at (taken_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用药记录表';
