-- 011_create_ai_conversations_table.sql
-- AI对话记录表

CREATE TABLE IF NOT EXISTS ai_conversations (
    id              BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    user_id         BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    session_id      VARCHAR(64) NOT NULL COMMENT '会话ID',
    role            VARCHAR(16) NOT NULL COMMENT '角色:user/assistant',
    content         TEXT NOT NULL COMMENT '内容',
    tokens          INT DEFAULT 0 COMMENT 'Token数',
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user (user_id),
    INDEX idx_session (session_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI对话记录表';
