# FireLand 通信协议设计（docs/protocol.md）

> 版本：v0.1 ｜ 配套：`开发文档.md`、`docs/schema.sql`、`docs/redis-design.md`
> 说明：MVP 阶段采用 **Pitaya JSON 协议**（WebSocket 承载）。协议字段与路由名是**对外契约**，改动需走《Go功能通用设计规范》§7.4 的确认流程。

---

## 1. 传输与消息封装

- 传输：WebSocket，默认端口 `3250`（`config.yaml: server.port`）。
- 序列化：**JSON**（Pitaya `Serializer` 默认 JSON）。
- 消息体统一信封（所有响应/推送）：

```jsonc
// 请求（客户端 → 服务端），route 由 Pitaya 路由系统携带
{ "route": "room.play", "data": { "cards": [15, 14, 13] } }

// 响应（服务端 → 客户端）
{ "code": 0, "msg": "ok", "data": { ... } }

// 推送（服务端主动 → 客户端）
{ "route": "room.onDeal", "data": { ... } }
```

- `code == 0` 表示成功；非 0 为错误码（见 §4），`msg` 为人类可读信息。
- **客户端不可信原则**（规范 §2.1）：所有裁决以服务端为准，客户端只传"意图"，不传"结果"。

---

## 2. 路由表（对外契约）

路由命名遵循 Pitaya 惯例：`serverType.handler.method`；单进程 MVP 下 `serverType` 取组件名。

### 2.1 auth（账号）

| 路由 | 方向 | data 入参 | data 出参 | 说明 |
| --- | --- | --- | --- | --- |
| `auth.register` | req→resp | `{account, password, nickname?}` | `{uid, token, nickname}` | 注册即登录 |
| `auth.login` | req→resp | `{account, password}` | `{uid, token, nickname, avatar}` | 登录，签发 session token（写 Redis，TTL 7d） |
| `auth.guest` | req→resp | `{}` | `{uid, token, nickname}` | 游客登录（`user.account` 前缀 `guest_`） |
| `auth.resume` | req→resp | `{token}` | `{uid, token, nickname, avatar}` | 刷新或断线后用已有 session token 恢复当前连接 |
| `auth.logout` | req→resp | `{}` | `{}` | 注销，删 Redis session |

### 2.2 user（玩家）

| 路由 | 方向 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- |
| `user.info` | req→resp | `{}` | `{uid, nickname, avatar, coin, diamond, winCount, totalCount}` | 资料 + 资产 |
| `user.assets` | req→resp | `{}` | `{coin, diamond}` | 仅资产（对局内高频） |

### 2.3 room（匹配/房间/对局）

| 路由 | 方向 | 入参 | 出参 / 推送 | 说明 |
| --- | --- | --- | --- | --- |
| `room.match` | req→resp | `{mode: 1}` | `{ok}` | 进入匹配队列（Redis，防重复入队） |
| `room.matchCancel` | req→resp | `{}` | `{ok}` | 取消匹配 |
| `room.onMatchSuccess` | 推送 | — | `{roomId, seats:[{uid,nickname,seat,score}], mode}` | 匹配成功进房；积分初始为 10000 |
| `room.ready` | req→resp | `{}` | `{ok}` + 推送 `room.onReady` | 就绪（人满齐备后自动发牌） |
| `room.onDeal` | 推送 | — | `{landlordSeat, cards:[...], handCounts:[17,17,20]}` | 发牌（仅本人可见 17 张 + 3 张底牌公开） |
| `room.onHand` | 推送 | — | `{landlordSeat, cards:[...]}` | 地主确定后仅推送给本人，刷新加入底牌后的完整手牌 |
| `room.callLandlord` | req→resp | `{score: 0\|1\|2\|3}` | `{ok}` + 推送 `room.onCall`（`{seat,score,nextSeat,landlordSeat,phase}`） | 叫地主（3 为叫三分）；确定地主时广播 `landlordSeat` |
| `room.play` | req→resp | `{cards: [..]}` | `{ok}` + 推送 `room.onPlay` | 出牌（含"最后一手"判定） |
| `room.pass` | req→resp | `{}` | `{ok}` + 推送 `room.onPass` | 不出；`onPass` 返回 `{seat, cleared}`，连续两次不出后 `cleared=true` 表示新一轮开始 |
| `room.onTurn` | 推送 | — | `{seat, thinkTimeSec}` | 轮到谁出牌 |
| `room.onGameOver` | 推送 | — | `{winnerSeat, landlordSeat, cards:[...], bombCount, mult, scoreDelta:[...], scores:[...]}` | 结算广播；`scoreDelta` 为本局输赢，`scores` 为结算后总积分 |
| `room.reconnect` | req→resp | `{}` | `{roomId, state, seats, handCards, lastPlay, turnSeat, ...}` | 断线重连恢复现场 |
| `room.leave` | req→resp | `{}` | `{ok}` + 推送 `room.onLeave` | 离开房间（对局中离开视为逃跑，按规则扣分） |
| `room.onPlayerJoin/onPlayerLeave` | 推送 | — | `{uid, nickname, seat}` | 房间内人员变动 |

### 2.4 rank（排行榜，P6 实现）

| 路由 | 方向 | 入参 | 出参 | 说明 |
| --- | --- | --- | --- | --- |
| `rank.list` | req→resp | `{type: "win"\|"coin", page, size}` | `{list:[{uid,nickname,value}], total}` | Redis zset 读取 |

### 2.5 路由命名约定

- 请求：`<组件>.<动词>`（如 `room.play`）。
- 推送：`<组件>.on<事件>`（如 `room.onTurn`），服务端唯一发送方。
- 禁止客户端主动请求 `on*` 路由（入口校验直接拒绝）。

---

## 3. 核心状态机（房间）

```
        ┌────────┐   match(3人)   ┌───────────┐  齐备+ready  ┌───────────┐
        │ 匹配中  │ ────────────▶ │ 房间等待   │ ───────────▶ │ 叫地主阶段 │
        └────────┘                └───────────┘              └─────┬─────┘
                                                                    │ 地主产生
                                            ┌───────────────────────▼────────┐
                               onGameOver◀──│ 对局中（play/pass 回合流转）    │
                                            └───────────────────────▲────────┘
                                         结算落库(room_record)       │ 对局结束
```

| 状态 | 允许进入的动作 | 非法动作示例（返回 CodeRoomState） |
| --- | --- | --- |
| 匹配中 | `matchCancel` | `play`/`pass`/`callLandlord` |
| 房间等待 | `ready`、`leave` | `play`、`callLandlord` |
| 叫地主阶段 | `callLandlord`、`leave` | `play`、`pass` |
| 对局中 | `play`、`pass`、`reconnect`、`leave(逃跑)` | `ready`、`match` |
| 已结算 | `leave`、`reconnect`（查看结果） | `play`、`pass` |

状态迁移一律在 `service.RoomManager` 的**每房间一把 `sync.Mutex` 内**完成校验（规范 §2.4）。

---

## 4. 统一错误码（internal/common/errors.go）

数值段分配：`0` 成功；`1xxx` 通用；`2xxx` 账号；`3xxx` 房间/对局；`4xxx` 出牌；`5xxx` 存储。

| 码 | 常量名 | 含义 |
| --- | --- | --- |
| 0 | `CodeOK` | 成功 |
| 1001 | `CodeBadParam` | 参数错误 |
| 1002 | `CodeNotLoggedIn` | 未登录/token 失效 |
| 1003 | `CodeSystemError` | 系统内部错误 |
| 2001 | `CodeAccountExists` | 账号已存在 |
| 2002 | `CodeAccountOrPassWrong` | 账号或密码错误 |
| 3001 | `CodeRoomNotFound` | 房间不存在 |
| 3002 | `CodeRoomState` | 房间状态不允许该操作 |
| 3003 | `CodeNotYourTurn` | 非己方回合 |
| 3004 | `CodeAlreadyInMatch` | 已在匹配队列 |
| 3005 | `CodeNotInRoom` | 不在该房间 |
| 4001 | `CodeIllegalPlay` | 牌型不合法 |
| 4002 | `CodePlayNotBeatLast` | 压不过上家 |
| 4003 | `CodeCardsNotOwned` | 出的牌不属于自己手牌 |
| 5001 | `CodeDBUnavailable` | MySQL 不可用（降级） |
| 5002 | `CodeRedisUnavailable` | Redis 不可用（降级） |

> 规则：新增错误码先在此定义再使用；对外只暴露 `code`，不暴露内部错误细节（规范 §5）。

---

## 5. 关键流程时序

### 5.1 匹配 → 发牌

```
C1/C2/C3 ──room.match──▶ Room 组件：入 Redis 队列（set 防重）
        ◀──room.onMatchSuccess(roomId, seats)── 3 人齐
        ──room.ready ×3──▶ 服务端洗牌/发牌
        ◀──room.onDeal(本人手牌+底牌)── 每人
        ◀──room.onTurn(首个叫地主座位)──
```

### 5.2 叫地主

```
服务端按随机座位轮询：
  C_seat ──room.callLandlord(score)──▶ 校验：状态=叫地主阶段、当前叫座位
        ◀──room.onCall(seat, score, landlordSeat)── 广播；确定地主时通知全员
  （首叫 0 分 → 顺延；最后一轮仍 0 → 重新发牌并广播原因）
  地主确定 → 底牌并入地主手牌 → room.onTurn(地主出牌)
```

### 5.3 出牌 → 结算

```
  C ──room.play(cards)──▶ 校验：状态/回合/手牌拥有/牌型合法/压过上家（algorithm 封装层）
        ◀──room.onPlay(seat, cards, remain)── 广播；remain==0 → 结算
  或 C ──room.pass──▶ 校验：不是首家
        ◀──room.onPass(seat, cleared)── 广播；`cleared=true` 时进入新一轮
  结算：算炸弹数×倍率 → room.onGameOver → 写 MySQL(room_record + play_log) → 更新资产/排行
```

---

## 6. 客户端方案（Vue 3 Web 版：pomelo-jsclient-websocket）

### 6.1 客户端连接库（已锁定）

前端 **Vue 3 + Vite + TypeScript + Pinia**，Web 版先行。连接 pitaya 直接使用 **`pomelonode/pomelo-jsclient-websocket`**（pomelo 官方 JS 客户端，115★，MIT），理由：

1. pitaya 内置 pomelo packet codec（`pkg/conn/codec/pomelo_packet_decoder.go`，版权注明 "nano Author and TFG Co."，协议同源）；
2. **兼容性已被五子棋项目实测**：`D:\AI\game\gomoku` 即 `pitaya v2.11.24` 服务端 + 同源 pomelo 协议客户端（`web/lib/starx-wsclient.js`，starx 版 pomelo 客户端）跑通，FireLand 服务端同为 pitaya v2；
3. 无需自研协议层（不重复造轮子）。

引入方式参考五子棋 `web/lib/`：`protocol.js`（协议编解码）+ 客户端主体 js，两个文件原样引入、**勿改**（对应规范 §7.4 的"官方客户端文件"约定），业务侧在其上封装请求/推送。

### 6.2 协议要点（握手/消息类型）

以下为 pomelo 协议要点（pitaya 兼容），联调时与五子棋 `web/lib/` 及 pitaya 官方 `pkg/conn/` 源码核对：

| 环节 | 实现要点 |
| --- | --- |
| 连接 | `new WebSocket("ws://host:port")`，`binaryType = "arraybuffer"` |
| 握手 | 发送 `Package.Encode(TYPE_HANDSHAKE=1, UTF8(JSON{sys:{type,version,rsa:{}}, user:{}}))`；收握手响应 `JSON.data.code`：**`200` 才回 `TYPE_HANDSHAKE_ACK=2` 空包**（不回会被服务端断开），`501` 表示版本/参数不匹配 |
| 心跳 | 服务端下发 `TYPE_HEARTBEAT=3`，客户端按配置间隔回应（间隔以服务端为准） |
| 请求 | `TYPE_DATA=4` 包内 `Message.Encode(reqId自增, TYPE_REQUEST=0, 0, route, JSON)`，`callbacks[reqId]` 匹配响应 |
| 推送 | `TYPE_DATA` 内 `Message.TYPE_PUSH=2`，按 `route` 分发（`room.onXxx`） |
| 通知 | `Message.TYPE_NOTIFY=1`，无需响应 |
| 被踢 | `TYPE_KICK=5`，处理重登/回大厅 |

> 消息头常量（`PKG_HEAD_BYTES=4`、`MSG_FLAG_BYTES=1`、`MSG_ROUTE_LEN_BYTES=1`、`MSG_ID_MAX_BYTES=5` 等）为 pomelo 协议标准，五子棋 `web/lib/protocol.js` 即此实现，可直接复用。

### 6.3 联调验证清单

1. 起单进程 Pitaya（JSON serializer，端口 3250），注册 `auth.login`、`room.match` 等路由。
2. 用 `pomelo-jsclient-websocket`（`starx.init({host, port, log:true})` + `starx.request(route, data, cb)`）连接。
3. 逐项核对：
   - [ ] **握手**：`data.code==200` 后自动回 `HANDSHAKE_ACK`，`initCallback` 触发；
   - [ ] **心跳**：按服务端下发间隔正常收发；
   - [ ] **路由**：`request("room.play", ...)` 字符串路由被 Pitaya 接受；
   - [ ] **JSON 体**：`{code, msg, data}` 信封解析正常。
4. 结论登记到 §6.5。

### 6.4 前端封装建议（Vue 3）

连接库原样引入后，业务侧封装一个连接模块（src/net/）：

- **请求**：`request(route, data)` 包 Promise，默认 5s 超时 reject，避免回调 map 无限膨胀。
- **推送**：按 route 注册处理器，组件卸载时注销（防泄漏，呼应规范 §2.4）。
- **断线重连**：`onclose` 后指数退避重连（客户端自带 `reconnect` 参数可复用），成功后重放 `auth.login` 并 `room.reconnect` 恢复现场。
- **心跳定时器**：跟随连接生命周期启停，`disconnect` 时全部清理。

### 6.5 实测结论登记（联调时填写）

| 项 | pomelo-jsclient-websocket |
| --- | --- |
| 握手 | 待测（五子棋 pitaya v2 已用同源客户端跑通，预期通过） |
| 心跳 | 待测 |
| 路由/JSON | 待测 |
| 结论 | |

> ⚠️ 客户端两个 js 文件（protocol.js + wsclient.js）**原样引入勿改**；若服务端升级 pitaya 大版本，需重跑 §6.3 清单确认兼容性。

---

## 7. 协议变更纪律

- 路由名、字段名、字段类型、错误码：**对外契约**，改动前必须用户确认（规范 §7.4）。
- 协议变更必须同步更新本文档；禁止"代码改了文档没改"。
- MVP 用 JSON 便于联调；切换 Protobuf 时同步更新本文档 §1 并重新联调客户端。
