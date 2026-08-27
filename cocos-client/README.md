# FireLand Cocos Client

这是 FireLand 的 Cocos Creator 3.x 客户端，`web/` 目录保留为旧版备份。

## 打开方式

使用 Cocos Creator 3.8.x 或更新的 3.x 版本打开本目录，编辑器会自动导入 `assets/scenes/Main.scene`。

启动场景会动态创建登录页、匹配大厅和牌桌，不依赖外部图片资源。

## 服务端地址

默认连接 `ws://127.0.0.1:3250`。可在 Cocos Creator 中为 `FireLandGame.serverUrl` 设置地址，或在 `FireLandGame.ts` 的默认值中修改。

## 当前覆盖

- 账号登录、注册、游客登录、token 恢复
- 匹配、取消匹配、准备、离开房间
- 发牌、叫地主、选牌、出牌、过牌
- `room.onTurn`、`room.onPlay`、`room.onPass`、`room.onGameOver` 推送
- Pomelo/Pitaya WebSocket 握手、心跳、请求响应和推送分发
