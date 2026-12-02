-- crypto 独立产品初始化脚本
-- 适用于全新数据库，包含单用户账号、虚拟货币资产/提醒、AI 模型配置和系统配置

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS chat_messages;
DROP TABLE IF EXISTS crypto_price_alert_logs;
DROP TABLE IF EXISTS crypto_price_alerts;
DROP TABLE IF EXISTS crypto_assets;
DROP TABLE IF EXISTS system_configs;
DROP TABLE IF EXISTS ai_model_configs;
DROP TABLE IF EXISTS users;

CREATE TABLE users (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username    VARCHAR(64)  NOT NULL UNIQUE COMMENT '用户名',
    password    VARCHAR(256) NOT NULL COMMENT 'bcrypt 哈希密码',
    is_admin    TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否管理员',
    created_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at  DATETIME     DEFAULT NULL,
    INDEX idx_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

CREATE TABLE ai_model_configs (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    name         VARCHAR(100) NOT NULL COMMENT '显示名，如 GPT-4o',
    base_url     VARCHAR(500) NOT NULL COMMENT 'API 地址',
    api_key      VARCHAR(500) NOT NULL COMMENT 'API 密钥',
    model        VARCHAR(100) NOT NULL COMMENT '模型标识，如 gpt-4o',
    is_default   TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否为当前使用中的模型',
    sort_order   INT          NOT NULL DEFAULT 0 COMMENT '排序',
    total_tokens BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '累计 token 消耗',
    created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_is_default (is_default),
    INDEX idx_sort_order (sort_order)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI 模型配置表';

CREATE TABLE crypto_assets (
    id             BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    symbol         VARCHAR(32) NOT NULL COMMENT '币种符号，例如 BTC、ETH、NEAR',
    base_currency  VARCHAR(16) NOT NULL DEFAULT 'USDT' COMMENT '计价币种，例如 USDT',
    exchange_name  VARCHAR(32) NOT NULL DEFAULT 'gate' COMMENT '交易所来源',
    display_name   VARCHAR(64) DEFAULT NULL COMMENT '可选展示名称',
    buy_price      DECIMAL(20,8) DEFAULT NULL COMMENT '买入价格',
    buy_time       DATETIME DEFAULT NULL COMMENT '买入时间',
    is_visible     TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否显示（1=显示，0=隐藏）',
    notify_enabled TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否发送飞书通知（1=发送，0=不发送）',
    sort_order     INT NOT NULL DEFAULT 0 COMMENT '排序（越小越靠前）',
    is_pinned      TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否置顶',
    poll_interval_seconds INT NOT NULL DEFAULT 60 COMMENT '轮询间隔（秒）',
    last_price     DECIMAL(20,8) DEFAULT NULL COMMENT '最近检测价格',
    last_checked_at DATETIME DEFAULT NULL COMMENT '最近检测时间',
    last_polled_at DATETIME DEFAULT NULL COMMENT '最近拉取行情时间',
    created_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at     DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at     DATETIME DEFAULT NULL COMMENT '软删除时间',
    UNIQUE KEY uk_crypto_assets_symbol_base_exchange (symbol, base_currency, exchange_name),
    INDEX idx_crypto_assets_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='虚拟货币资产表';

CREATE TABLE crypto_price_alerts (
    id                    BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id               BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    asset_id              BIGINT UNSIGNED NOT NULL COMMENT '关联资产 ID',
    alert_type            VARCHAR(16) NOT NULL DEFAULT 'threshold' COMMENT '提醒类型 threshold/movement/consecutive_up/consecutive_down/bounce/peak_drop/new_high/new_low/range',
    movement_percent      DECIMAL(6,2) DEFAULT NULL COMMENT '异动百分比阈值',
    movement_direction    VARCHAR(8) NOT NULL DEFAULT '' COMMENT '异动方向 up/down，空为双向',
    window_minutes        INT DEFAULT NULL COMMENT '异动时间窗口（分钟）',
    consecutive_periods   INT DEFAULT NULL COMMENT '连续周期数，用于连涨/连跌',
    reversal_periods      INT DEFAULT NULL COMMENT '反转周期数，用于触底反弹/冲高回落',
    window_hours          INT DEFAULT NULL COMMENT '新高/新低周期（小时），用于 new_high / new_low',
    trigger_threshold     DECIMAL(6,2) DEFAULT NULL COMMENT '触发阈值%，用于触底反弹/到顶下跌',
    condition_type        VARCHAR(32) NOT NULL COMMENT '触发条件 gte/lte/range',
    target_price          DECIMAL(20,8) NOT NULL COMMENT '目标价格',
    min_price             DECIMAL(20,8) DEFAULT NULL COMMENT '区间最低价',
    max_price             DECIMAL(20,8) DEFAULT NULL COMMENT '区间最高价',
    repeat_mode           VARCHAR(16) NOT NULL DEFAULT 'once' COMMENT '重复模式 once/repeat',
    cooldown_minutes      INT NOT NULL DEFAULT 10 COMMENT '冷却时间（分钟）',
    is_enabled            TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
    start_from_at         DATETIME DEFAULT NULL COMMENT '最早允许提醒时间',
    notification_channel  VARCHAR(32) NOT NULL DEFAULT 'feishu_app' COMMENT '通知渠道',
    notification_target   VARCHAR(128) DEFAULT NULL COMMENT '飞书接收标识',
    remark                VARCHAR(255) DEFAULT NULL COMMENT '备注',
    created_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at            DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at            DATETIME DEFAULT NULL COMMENT '软删除时间',
    INDEX idx_crypto_price_alerts_user_enabled (user_id, is_enabled),
    INDEX idx_crypto_price_alerts_asset_enabled (asset_id, is_enabled),
    INDEX idx_crypto_price_alerts_deleted_at (deleted_at),
    CONSTRAINT fk_crypto_price_alerts_user_id
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON UPDATE CASCADE
        ON DELETE CASCADE,
    CONSTRAINT fk_crypto_price_alerts_asset_id
        FOREIGN KEY (asset_id) REFERENCES crypto_assets(id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='虚拟货币价格提醒规则';

CREATE TABLE crypto_price_alert_logs (
    id                 BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    alert_id           BIGINT UNSIGNED NOT NULL COMMENT '关联提醒 ID',
    user_id            BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    symbol             VARCHAR(32) NOT NULL COMMENT '币种符号',
    base_currency      VARCHAR(16) NOT NULL DEFAULT 'USDT' COMMENT '计价币种',
    trigger_price      DECIMAL(20,8) NOT NULL COMMENT '触发时价格',
    target_price       DECIMAL(20,8) NOT NULL COMMENT '目标价格',
    condition_type     VARCHAR(32) NOT NULL COMMENT '触发条件 gte/lte',
    notify_status      VARCHAR(32) NOT NULL DEFAULT 'success' COMMENT '通知状态 success/failed/skipped',
    notify_error       VARCHAR(512) DEFAULT NULL COMMENT '通知失败原因',
    notification_body  TEXT DEFAULT NULL COMMENT '发送内容',
    triggered_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '触发时间',
    created_at         DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_crypto_price_alert_logs_alert (alert_id, triggered_at),
    INDEX idx_crypto_price_alert_logs_user (user_id, triggered_at),
    CONSTRAINT fk_crypto_price_alert_logs_alert_id
        FOREIGN KEY (alert_id) REFERENCES crypto_price_alerts(id)
        ON UPDATE CASCADE
        ON DELETE CASCADE,
    CONSTRAINT fk_crypto_price_alert_logs_user_id
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON UPDATE CASCADE
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='虚拟货币价格提醒日志';

CREATE TABLE chat_messages (
    id          BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT UNSIGNED NOT NULL COMMENT '所属用户',
    chat_type   VARCHAR(32)     NOT NULL COMMENT '对话类型 crypto_analysis',
    parent_id   BIGINT UNSIGNED NOT NULL COMMENT '关联父实体 ID（资产 ID）',
    role        VARCHAR(32)     NOT NULL COMMENT '消息角色 user / assistant',
    content     TEXT            NOT NULL COMMENT '消息正文',
    sequence    INT             NOT NULL COMMENT '会话内顺序号',
    token_usage INT             DEFAULT NULL COMMENT '可选，记录 token 用量',
    created_at  DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_chat_messages_parent (chat_type, parent_id),
    INDEX idx_chat_messages_user_id (user_id),
    UNIQUE KEY uk_chat_messages_parent_seq (chat_type, parent_id, sequence),
    CONSTRAINT fk_chat_messages_user_id
        FOREIGN KEY (user_id) REFERENCES users(id)
        ON UPDATE CASCADE
        ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='统一对话消息表';

CREATE TABLE system_configs (
    id            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    config_key    VARCHAR(64) NOT NULL COMMENT '配置键',
    config_value  VARCHAR(255) NOT NULL DEFAULT '' COMMENT '配置值',
    description   VARCHAR(255) DEFAULT NULL COMMENT '说明',
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_config_key (config_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统配置表';

INSERT INTO system_configs (config_key, config_value, description) VALUES
('crypto_feishu_notify', '1', '虚拟货币飞书通知全局开关'),
('crypto_default_poll_seconds', '60', '虚拟货币默认轮询间隔（秒）'),
('crypto_snapshot_window_minutes', '1440', '价格快照保留窗口（分钟）');

SET FOREIGN_KEY_CHECKS = 1;
