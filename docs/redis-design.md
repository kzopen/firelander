# FireLand Redis 设计（docs/redis-design.md）

> 版本：v0.1 ｜ 连接：本地 `127.0.0.1:6379`（`config.yaml: redis`）｜ 客户端：`redis/go-redis/v9`
> 配套：《开发文档.md》§4/§5、`docs/protocol.md`、`docs/schema.sql`

---

## 1. 职责边界（Redis vs MySQL）

| 数据 | 存放 | 说明 |
| --- | --- | --- |
| 会话 token、匹配队列、房间在线状态、排行榜缓存、分布式锁 | **Redis** | 高频、短生命周期、可重建 |
| 账号、资产、对局记录、出牌流水 | **MySQL（fireland）** | 持久、需事务与查询 |
| 对局内存态（手牌、回合、状态机） | **服务进程内存**（RoomManager + 每房间 Mutex） | 不落 Redis，Redis 只放"房间存在性"与跨服信息 |

一致性原则：**Redis 是缓存/加速层，MySQL 是真相源**。Redis 数据可丢（重建或降级），MySQL 不可丢。

---

## 2. Key 命名规范

统一格式：`<项目前缀>:<域>:<对象>[:<子对象>]`，本项目前缀 `fl`。

| Key 模式 | 类型 | 示例 | TTL | 说明 |
| --- | --- | --- | --- | --- |
| `fl:session:{token}` | string | `fl:session:a1b2c3` | 7d | 值=uid；登录时写，登出/过期删 |
| `fl:match:queue:{mode}` | zset | `fl:match:queue:1` | 无（程序清理） | 分数=elo/段位，用于撮合 |
| `fl:match:set:{mode}` | set | `fl:match:set:1` | 无 | 在队玩家集合，防重复入队 |
| `fl:room:{roomId}:members` | hash | `fl:room:R123:members` | 房间存续期 | 字段=uid，值=seat |
| `fl:room:{roomId}:meta` | string | `fl:room:R123:meta` | 房间存续期 | JSON：mode/baseScore/state |
| `fl:rank:win` | zset | `fl:rank:win` | 无 | 成员=uid，分数=胜场 |
| `fl:rank:coin` | zset | `fl:rank:coin` | 无 | 成员=uid，分数=金币 |
| `fl:lock:match:{uid}` | string | `fl:lock:match:1001` | 10s | SETNX 防重复匹配/重复操作 |
| `fl:lock:settle:{recordId}` | string | `fl:lock:settle:88` | 10s | 结算幂等锁 |
| `fl:sms:code:{phone}` | string | （预留） | 5min | 验证码，注册/改密 |
| `fl:user:{uid}:online` | string | `fl:user:1001:online` | 心跳刷新 | 值=1；在线状态 |

## 3. 各场景设计细节

### 3.1 会话（session）

- 登录成功后生成 `token`（`crypto/rand` 32 字节 hex），`SET fl:session:{token} {uid} EX 604800`。
- 每次请求由 Pitaya 组件入口校验：`GET fl:session:{token}` → uid；不存在返回 `CodeNotLoggedIn`（1002）。
- 登出/改密：`DEL` 对应 key。
- 滑动过期可选：命中即 `EXPIRE` 续期（联调时按需开启）。

### 3.2 匹配队列（防重复 + 撮合）

```
入队 room.match：
  1) SETNX fl:lock:match:{uid} 1 EX 10  → 失败返回 CodeAlreadyInMatch(3004)
  2) SADD fl:match:set:{mode} {uid}
  3) ZADD fl:match:queue:{mode} {elo} {uid}
  4) 撮合：ZRANGE fl:match:queue:{mode} 0 2 取 3 人（或按分数窗口）
  5) 成功：SREM/ZREM 出队 → 创建房间 → 广播 room.onMatchSuccess

取消 room.matchCancel / 超时（matchQueueTtlSec）：
  SREM + ZREM + DEL fl:lock:match:{uid}
```

> 撮合在单进程 MVP 中可直接在内存做（避免 Redis 竞态），Redis 队列为二期多服准备；实现时**优先内存撮合 + Redis 记录在队状态**。

### 3.3 房间在线

- 创建房间：`HSET fl:room:{roomId}:members {uid} {seat}` + `SET fl:room:{roomId}:meta {json}`。
- 玩家进出/逃跑：`HDEL` 更新 members；`meta` 同步 state。
- 房间销毁（对局结束 30s 后 / 全员离开）：`DEL fl:room:{roomId}:members fl:room:{roomId}:meta`，并清理内存 RoomManager 条目与定时器（规范 §2.4 防泄漏）。
- 断线重连：`room.reconnect` 从内存 RoomManager 取现场（Redis 只做兜底存在性校验）。

### 3.4 排行榜

- 胜场：对局结算后 `ZINCRBY fl:rank:win 1 {winnerUid}`；金币：`ZINCRBY fl:rank:coin {delta} {uid}`。
- `rank.list`：`ZREVRANGE fl:rank:win 0 {page*size-1} WITHSCORES`。
- 与 MySQL 一致性：**每日定时任务**（P6+）把 zset 全量刷回 `user` 统计列；启动时可从 MySQL 重建 zset（防丢）。

### 3.5 幂等与并发控制

- 所有"防重复"入口（重复匹配、重复结算、重复落子）用 **SETNX 锁 + 业务幂等键** 双重保证；锁必须带 TTL，防止持锁进程崩溃造成死锁。
- 锁内不得执行阻塞 IO（规范 §4.3：Redis 调用本身在锁外完成判断，或锁只保护内存态）。

## 4. 降级策略（呼应规范 §2.2 / §4.4）

- 启动时 Redis 连接失败：`rdb` 置 nil，**服务可启动**，涉及 Redis 的功能返回 `CodeRedisUnavailable`（5002），不 panic。
- Redis 抖动：session 校验失败按未登录处理；匹配/排行功能降级返回错误码；**对局核心（发牌/出牌/结算）不依赖 Redis**，结算写 MySQL。
- 冒烟测试（规范 §3）：本地 Redis 缺失时，登录/匹配降级路径要可验证。

## 5. 运维要点

- 本地 Redis 无需密码（仅开发）；生产必设密码 + 内网访问（配置走环境变量，见开发文档 §4.1）。
- 监控 key 数量与 TTL 命中：`fl:match:*` 与 `fl:room:*` 为易泄漏对象，房间销毁逻辑必须有兜底清理（启动时 `SCAN fl:room:*` 清理孤儿 key）。
