# Text Transform Service (Go + ConnectRPC, Next.js)

## 项目简介
这是一个文本转换服务，使用 Go + ConnectRPC 作为后端，Next.js 作为前端，支持多种文本转换操作。

## 目录结构

```
├── .gitignore            # 根目录忽略规则
├── README.md             # 项目说明文档
├── server/               # Go 后端代码
│   ├── .gitignore        # 后端忽略规则
│   ├── Makefile          # 构建脚本
│   ├── cmd/
│   │   └── textsvc/      # 后端服务入口
│   ├── go.mod            # Go 模块定义
│   ├── go.sum            # 依赖版本锁定
│   ├── internal/
│   │   └── connect/      # Connect 处理器实现
│   └── proto/
│       ├── gen/          # 生成的代码
│       └── text/
│           └── v1/       # Protobuf 定义
└── web/                  # Next.js 前端代码
    ├── .gitignore        # 前端忽略规则
    ├── app/              # Next.js 应用目录
    │   ├── layout.tsx    # 布局组件
    │   └── page.tsx      # 主页面
    ├── next-env.d.ts     # Next.js 类型定义
    ├── next.config.js    # Next.js 配置
    ├── package.json      # 前端依赖定义
    ├── pnpm-lock.yaml    # 依赖版本锁定
    └── tsconfig.json     # TypeScript 配置
```

## 支持的文本转换操作

- **大写转换** (operation = 1)：将文本转换为全大写
- **小写转换** (operation = 2)：将文本转换为全小写
- **反转文本** (operation = 3)：将文本字符顺序反转
- **首字母大写** (operation = 4)：将文本中每个单词的首字母大写

## 快速开始

### 1) 启动后端

```bash
cd server
# 安装依赖
go mod download

# 运行服务
go run ./cmd/textsvc
```

后端服务将在 `http://localhost:8080` 启动。

### 2) 启动前端

```bash
cd web
# 安装依赖
npm i

# 启动开发服务器
npm run dev
```

前端应用将在 `http://localhost:3000` 启动。

## API 接口

### 文本转换接口

**请求地址**：`POST http://localhost:8080/text.v1.TextService/Transform`

**请求体**：
```json
{
  "text": "需要转换的文本",
  "operation": 转换操作类型
}
```

**响应体**：
```json
{
  "text": "转换后的文本"
}
```

**请求示例**：
```json
{"text":"hello world", "operation":1}
```

**响应示例**：
```json
{"text":"HELLO WORLD"}
```

## 运行测试

后端包含了对所有转换操作的单元测试：

```bash
cd server/cmd/textsvc
go test -v
```

## 技术栈

- **后端**：Go 1.23, ConnectRPC
- **前端**：Next.js 13+, React, TypeScript
- **通信协议**：Protocol Buffers, JSON over Connect

## 说明

- CORS 配置已允许 `localhost:3000` 访问后端 API
- 生产环境建议：使用 Buf/Connect 生成器产物，或在前端引入 `@connectrpc/connect-web` 客户端进行类型化调用
- 所有临时文件、依赖、构建输出已通过 .gitignore 配置排除在版本控制之外

