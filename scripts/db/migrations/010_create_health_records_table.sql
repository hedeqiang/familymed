-- 010_create_health_records_table.sql
-- 健康数据表

CREATE TABLE IF NOT EXISTS health_records (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    member_id       BIGINT UNSIGNED NOT NULL COMMENT '成员ID',
    type            VARCHAR(32) NOT NULL COMMENT '类型:blood_pressure/blood_sugar/weight/temperature',
    value           JSON NOT NULL COMMENT '数值(JSON格式)',
    measured_at     DATETIME NOT NULL COMMENT '测量时间',
    notes           TEXT DEFAULT NULL COMMENT '备注',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_family_member (family_id, member_id),
    INDEX idx_type (type),
    INDEX idx_measured_at (measured_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='健康数据表';
