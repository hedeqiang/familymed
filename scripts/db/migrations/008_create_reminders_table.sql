-- 008_create_reminders_table.sql
-- 提醒表

CREATE TABLE IF NOT EXISTS reminders (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    user_medicine_id BIGINT UNSIGNED DEFAULT NULL COMMENT '药品ID',
    member_id       BIGINT UNSIGNED NOT NULL COMMENT '成员ID',
    creator_id      BIGINT UNSIGNED NOT NULL COMMENT '创建者用户ID',
    type            TINYINT DEFAULT 1 COMMENT '类型:1服药,2过期,3补货',
    title           VARCHAR(128) NOT NULL COMMENT '提醒标题',
    content         TEXT DEFAULT NULL COMMENT '提醒内容',
    remind_time     TIME DEFAULT NULL COMMENT '提醒时间',
    frequency       VARCHAR(32) DEFAULT 'daily' COMMENT '频率:daily/weekly/custom',
    frequency_config JSON DEFAULT NULL COMMENT '频率配置',
    dosage          VARCHAR(64) DEFAULT NULL COMMENT '用量',
    dosage_unit     VARCHAR(16) DEFAULT NULL COMMENT '用量单位',
    intake_method   VARCHAR(32) DEFAULT NULL COMMENT '服用方式',
    start_date      DATE DEFAULT NULL COMMENT '开始日期',
    end_date        DATE DEFAULT NULL COMMENT '结束日期',
    notify_members  JSON DEFAULT NULL COMMENT '通知的其他成员',
    status          TINYINT DEFAULT 1 COMMENT '状态:1启用,0禁用',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_family (family_id),
    INDEX idx_member (member_id),
    INDEX idx_medicine (user_medicine_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='提醒表';
