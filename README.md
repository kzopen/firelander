# FireLand 斗地主

基于 **Go + Pitaya v2** 的在线斗地主游戏，包含服务端、Web 客户端（Vue 3）与 Cocos Creator 客户端。

## 技术栈

| 层 | 选型 |
| --- | --- |
| 服务端 | Go + [topfreegames/pitaya](https://github.com/topfreegames/pitaya) v2（WebSocket） |
| Web 客户端 | Vue 3 + Vite + TypeScript + Pinia + pomelo-jsclient-websocket |
| Cocos 客户端 | Cocos Creator |
| 数据库 | MySQL（用户/结算，可用内存存储降级） |
| 缓存 | Redis（会话/跨实例共享，可用内存降级） |
| 日志 | logrus |

## 目录结构

```
├── cmd/server/          # 服务端入口
├── internal/
│   ├── algorithm/       # 斗地主牌型算法
│   ├── app/auth/        # auth 组件（登录/鉴权）
│   ├── app/room/        # room 组件（房间/对局）
│   ├── auth/            # 用户与会话存储
│   ├── config/          # 配置加载
│   ├── db/              # MySQL / Redis 连接
│   └── room/            # 房间管理与对局逻辑
├── config/              # 配置文件（config.example.yaml 为模板）
├── web/                 # Vue 3 Web 客户端
├── cocos-client/        # Cocos Creator 客户端
├── docs/                # 设计文档（协议、建表脚本、Redis 设计等）
└── 开发文档.md           # 立项与技术选型文档
```

## 快速开始

### 1. 准备依赖

- Go 1.26+
- Node.js 18+（Web 客户端）
- MySQL（可选，缺省时使用内存存储）
- Redis（可选，缺省时会话存内存）

### 2. 配置

```powershell
# 复制配置模板并按需修改
Copy-Item config/config.example.yaml config/config.yaml
```

配置项说明见 `config/config.example.yaml`（服务端口、MySQL DSN、Redis 地址、游戏基础分等）。

### 3. 启动服务端

```powershell
go run ./cmd/server -c config/config.yaml
```

默认监听 `:3250`（WebSocket）。

### 4. 启动 Web 客户端

```powershell
cd web
npm install
npm run dev
```

### 5. Cocos 客户端

用 Cocos Creator 打开 `cocos-client/` 目录即可。

## 文档

- [开发文档.md](开发文档.md) — 立项调研与技术选型
- [docs/功能设计规范.md](docs/功能设计规范.md) — 功能设计
- [docs/protocol.md](docs/protocol.md) — 通信协议
- [docs/schema.sql](docs/schema.sql) — MySQL 建表脚本
- [docs/redis-design.md](docs/redis-design.md) — Redis 设计

## License

内部项目，未指定开源许可。
