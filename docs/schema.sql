-- FireLand 斗地主 MySQL schema
-- MySQL 8.0.12+, InnoDB, utf8mb4.
-- 本脚本为清空重建：会删除四张业务表中的现有数据。

SET NAMES utf8mb4;

DROP TABLE IF EXISTS `play_log`;
DROP TABLE IF EXISTS `room_record`;
DROP TABLE IF EXISTS `user_asset`;
DROP TABLE IF EXISTS `user`;

CREATE TABLE `user` (
  `id`            INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户ID',
  `account`       VARCHAR(64) NOT NULL DEFAULT '' COMMENT '登录账号（游客账号以 guest_ 开头）',
  `password_hash` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '密码哈希（bcrypt），禁止存储明文密码',
  `nickname`      VARCHAR(32) NOT NULL DEFAULT '' COMMENT '用户昵称',
  `avatar`        VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
  `gender`        TINYINT NOT NULL DEFAULT 0 COMMENT '性别：0未知，1男，2女',
  `status`        TINYINT NOT NULL DEFAULT 1 COMMENT '账号状态：0封禁，1正常',
  `is_deleted`    TINYINT(1) NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0未删除，1已删除',
  `created_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间（Unix 秒，0 表示未设置）',
  `updated_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间（Unix 秒，应用层维护，0 表示未设置）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_account_deleted` (`account`, `is_deleted`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家账号';

CREATE TABLE `user_asset` (
  `id`          INT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '资产记录ID',
  `user_id`     INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '用户ID',
  `coin`        BIGINT NOT NULL DEFAULT 10000 COMMENT '金币余额',
  `diamond`     INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '钻石余额',
  `is_deleted`  TINYINT(1) NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0未删除，1已删除',
  `created_at`  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间（Unix 秒，0 表示未设置）',
  `updated_at`  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间（Unix 秒，应用层维护，0 表示未设置）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_asset_user_deleted` (`user_id`, `is_deleted`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='玩家资产';

CREATE TABLE `room_record` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '对局记录ID',
  `room_id`       VARCHAR(32) NOT NULL DEFAULT '' COMMENT '房间号',
  `mode`          TINYINT NOT NULL DEFAULT 1 COMMENT '玩法：1经典斗地主',
  `player_cnt`    TINYINT NOT NULL DEFAULT 3 COMMENT '玩家数量',
  `landlord_uid`  INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '地主用户ID，0表示未设置',
  `winner_uid`    INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '赢家用户ID，0表示流局',
  `base_score`    INT NOT NULL DEFAULT 10 COMMENT '底分',
  `bomb_count`    TINYINT NOT NULL DEFAULT 0 COMMENT '炸弹和王炸次数',
  `mult`          INT NOT NULL DEFAULT 1 COMMENT '最终倍率',
  `settle_json`   VARCHAR(5000) NOT NULL DEFAULT '' COMMENT '结算明细 JSON 文本',
  `start_time`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '开局时间（Unix 秒，0 表示未设置）',
  `end_time`      BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '结束时间（Unix 秒，0 表示未设置）',
  `is_deleted`    TINYINT(1) NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0未删除，1已删除',
  `created_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间（Unix 秒，0 表示未设置）',
  `updated_at`    BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间（Unix 秒，应用层维护，0 表示未设置）',
  PRIMARY KEY (`id`),
  KEY `idx_room_record_room_deleted` (`room_id`, `is_deleted`),
  KEY `idx_room_record_start_deleted` (`start_time`, `is_deleted`),
  KEY `idx_room_record_winner_deleted` (`winner_uid`, `is_deleted`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对局记录';

CREATE TABLE `play_log` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '出牌流水ID',
  `record_id`   BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '对局记录ID',
  `round`       INT UNSIGNED NOT NULL DEFAULT 1 COMMENT '动作轮次',
  `seat`        TINYINT NOT NULL DEFAULT 0 COMMENT '出牌座位：0、1、2',
  `uid`         INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '操作用户ID',
  `action`      TINYINT NOT NULL DEFAULT 0 COMMENT '动作：1出牌，2不出，3叫地主',
  `cards`       VARCHAR(128) NOT NULL DEFAULT '' COMMENT '牌值或叫地主分数，逗号分隔',
  `is_deleted`  TINYINT(1) NOT NULL DEFAULT 0 COMMENT '逻辑删除标记：0未删除，1已删除',
  `created_at`  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '创建时间（Unix 秒，0 表示未设置）',
  `updated_at`  BIGINT UNSIGNED NOT NULL DEFAULT 0 COMMENT '更新时间（Unix 秒，应用层维护，0 表示未设置）',
  PRIMARY KEY (`id`),
  KEY `idx_play_log_record_round_deleted` (`record_id`, `round`, `is_deleted`)
) ENGINE=InnoDB DEFAULT CHARACTER SET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='对局出牌流水';
