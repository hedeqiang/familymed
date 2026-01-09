-- 005_create_medicines_table.sql
-- 药品基础库表

CREATE TABLE IF NOT EXISTS medicines (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    name            VARCHAR(128) NOT NULL COMMENT '药品名称',
    common_name     VARCHAR(128) DEFAULT NULL COMMENT '通用名',
    pinyin          VARCHAR(128) DEFAULT NULL COMMENT '拼音',
    manufacturer    VARCHAR(128) DEFAULT NULL COMMENT '生产厂家',
    approval_number VARCHAR(64) DEFAULT NULL COMMENT '批准文号',
    barcode         VARCHAR(32) DEFAULT NULL COMMENT '条形码',
    category        VARCHAR(64) DEFAULT NULL COMMENT '分类',
    otc_type        TINYINT DEFAULT NULL COMMENT 'OTC类型:1甲类,2乙类,0处方药',
    spec            VARCHAR(64) DEFAULT NULL COMMENT '规格',
    dosage_form     VARCHAR(32) DEFAULT NULL COMMENT '剂型',
    usage_dosage    TEXT DEFAULT NULL COMMENT '用法用量',
    indications     TEXT DEFAULT NULL COMMENT '适应症',
    contraindications TEXT DEFAULT NULL COMMENT '禁忌',
    precautions     TEXT DEFAULT NULL COMMENT '注意事项',
    side_effects    TEXT DEFAULT NULL COMMENT '不良反应',
    interactions    TEXT DEFAULT NULL COMMENT '药物相互作用',
    storage         VARCHAR(128) DEFAULT NULL COMMENT '储存条件',
    images          JSON DEFAULT NULL COMMENT '图片列表',
    status          TINYINT DEFAULT 1 COMMENT '状态:1正常,0下架',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_name (name),
    INDEX idx_barcode (barcode),
    INDEX idx_approval (approval_number),
    FULLTEXT INDEX ft_search (name, common_name, pinyin)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='药品基础库表';
