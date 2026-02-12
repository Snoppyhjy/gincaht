# GinChat 前端

本目录为独立前端静态工程，前后端分离后通过 `/api` 与后端通信。

## 结构
- `public/`：静态站点根目录（`index.html` / `register.html` / `chat.html` / `asset/`）
- `public/app-config.js`：前端 API 基础地址配置

## 运行方式
1. 启动后端服务（默认监听 `http://localhost:8080` 或你的实际地址）。
2. 使用任意静态服务器指向 `frontend/public`。
3. 打开 `index.html` 登录页面，可在页面内设置 API 地址（会保存到 `localStorage`）。

## 注意事项
- 若前端与后端不同源，需要后端开启 CORS。
- WebSocket 连接地址为 `/api/user/sendMsg`（自动根据 API 基础地址切换 ws/wss）。
