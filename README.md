# Text Transform Service (Go + ConnectRPC, Next.js)

## 目录结构

- `proto/` Protobuf 协议
- `server/` Go 后端（ConnectRPC）
- `web/` Next.js 前端

## 快速开始

### 1) 启动后端

```bash
cd server
# 安装依赖（如必要）
go mod download

# 运行
go run ./cmd/textsvc
```

后端监听 `http://localhost:8080`。

### 2) 启动前端

```bash
cd web
npm i
npm run dev
```

前端在 `http://localhost:3000`，通过 JSON over Connect 访问后端：
`POST http://localhost:8080/text.v1.TextService/Transform`

请求示例：
```json
{"text":"Hello", "operation":1}
```
返回：
```json
{"text":"HELLO"}
```

## 说明
- CORS 已允许 `localhost:3000` 访问。
- 生产建议：使用 Buf/Connect 生成器产物，或引入 `@connectrpc/connect-web` 客户端进行类型化调用。

