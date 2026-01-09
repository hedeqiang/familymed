-- 004_create_family_members_table.sql
-- 家庭成员档案表

CREATE TABLE IF NOT EXISTS family_members (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    name            VARCHAR(64) NOT NULL COMMENT '成员姓名',
    relation        VARCHAR(32) DEFAULT NULL COMMENT '关系:爸爸/妈妈/孩子等',
    gender          TINYINT DEFAULT 0 COMMENT '性别:0未知,1男,2女',
    birthday        DATE DEFAULT NULL COMMENT '出生日期',
    height          DECIMAL(5,2) DEFAULT NULL COMMENT '身高cm',
    weight          DECIMAL(5,2) DEFAULT NULL COMMENT '体重kg',
    avatar          VARCHAR(255) DEFAULT NULL COMMENT '头像',
    allergies       JSON DEFAULT NULL COMMENT '过敏信息',
    medical_history JSON DEFAULT NULL COMMENT '病史',
    chronic_diseases JSON DEFAULT NULL COMMENT '慢性病',
    notes           TEXT DEFAULT NULL COMMENT '备注',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_family (family_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='家庭成员档案表';
