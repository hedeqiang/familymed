-- 006_create_user_medicines_table.sql
-- 用户药品表

CREATE TABLE IF NOT EXISTS user_medicines (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    family_id       BIGINT UNSIGNED NOT NULL COMMENT '家庭ID',
    medicine_id     BIGINT UNSIGNED DEFAULT NULL COMMENT '药品库ID(可为空)',
    member_id       BIGINT UNSIGNED DEFAULT NULL COMMENT '归属成员ID',
    location_id     BIGINT UNSIGNED DEFAULT NULL COMMENT '位置ID',
    name            VARCHAR(128) NOT NULL COMMENT '药品名称',
    manufacturer    VARCHAR(128) DEFAULT NULL COMMENT '生产厂家',
    spec            VARCHAR(64) DEFAULT NULL COMMENT '规格',
    batch_number    VARCHAR(64) DEFAULT NULL COMMENT '批号',
    barcode         VARCHAR(32) DEFAULT NULL COMMENT '条形码',
    production_date DATE DEFAULT NULL COMMENT '生产日期',
    expire_date     DATE NOT NULL COMMENT '有效期',
    quantity        INT DEFAULT 1 COMMENT '数量',
    unit            VARCHAR(16) DEFAULT '盒' COMMENT '单位',
    safe_stock      INT DEFAULT 0 COMMENT '安全库存',
    purchase_date   DATE DEFAULT NULL COMMENT '购买日期',
    purchase_price  DECIMAL(10,2) DEFAULT NULL COMMENT '购买价格',
    images          JSON DEFAULT NULL COMMENT '图片列表',
    notes           TEXT DEFAULT NULL COMMENT '备注',
    status          TINYINT DEFAULT 1 COMMENT '状态:1正常,2即将过期,3已过期,0已删除',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_family (family_id),
    INDEX idx_expire (expire_date),
    INDEX idx_member (member_id),
    INDEX idx_location (location_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户药品表';
