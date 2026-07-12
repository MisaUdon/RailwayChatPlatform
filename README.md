# RailwayChatPlat

阿达穆斯高铁事故多模态智能分析与高铁信息化科普平台。

以 2026 年 1 月 18 日西班牙 Adamuz 高铁脱轨相撞事故为案例，围绕轨道结构、检测维护、监测告警、应急协同四大方向，结合 BIM 数字孪生、PHM、V&V 和多模态智能体等技术，开展高速铁路信息化技术科普与智能问答交互。

> **注意**：事故专题内置内容用于课程设计和 IT 解决方案演示，不替代官方通报、调查报告或真实应急指挥依据。

## 技术栈

| 层级 | 技术 |
|------|------|
| 前端 | Vue 3 + TypeScript + Vite 7 + Element Plus + Pinia + Vue Router |
| 后端 | Go 1.24 + Gin + GORM + SQLite (CGO) |
| 构建 | Make + go:embed（单可执行文件交付） |
| AI | 阿里云千问（DashScope）OpenAI 兼容接口，支持流式输出 |

## 项目结构

```
RailwayChatPlat/
├── frontend/                # Vue 3 前端
│   └── src/
│       ├── api/             # HTTP 请求层（axios）
│       ├── components/      # 公共组件（浮动 AI 挂件）
│       ├── data/            # 事故专题固定内容
│       ├── layouts/         # 页面布局
│       ├── router/          # Vue Router 路由配置
│       ├── styles/          # 全局样式
│       ├── utils/           # Markdown 渲染、页面上下文捕获
│       └── views/           # 页面视图
│           ├── HomeView.vue         # 首页
│           ├── EventView.vue        # 事故专题页
│           ├── CauseDetailView.vue  # 原因方案详情页
│           └── ChatView.vue         # 多模态智能问答页
├── backend/                 # Go 后端
│   ├── cmd/server/          # 程序入口
│   └── internal/
│       ├── app/             # 应用组装 + go:embed 前端产物
│       ├── config/          # 环境变量与 .env 配置加载
│       ├── database/        # SQLite 连接 + 版本化迁移
│       ├── dto/             # 统一响应格式
│       ├── handler/         # HTTP 处理器
│       ├── middleware/       # CORS、RequestID 中间件
│       ├── model/           # 数据模型（会话、消息、附件）
│       ├── router/          # 路由注册 + SPA 回退
│       └── service/         # 聊天业务逻辑 + 千问 API 适配
├── data/                    # 运行时数据（SQLite、上传附件）
├── Makefile                 # 构建与开发命令
├── .env.example             # 环境变量模板
└── README.md
```

## 页面与路由

| 路径 | 页面 | 说明 |
|------|------|------|
| `/` | 首页 | 平台介绍，快速进入事故专题或智能问答 |
| `/event` | 事故专题 | 事故概览、关键事实、信息化复盘时间线、四类原因方案 |
| `/event/causes/:slug` | 原因方案详情 | BIM 数字孪生、PHM、V&V 告警、应急联动等可视化流程 |
| `/chat` | 智能问答 | 文本输入、附件上传、浏览器录音、千问多模态对话 |

所有页面均可通过右下角**浮动 AI 挂件**唤起智能问答，支持"结合当前页面"上下文对话。

## 环境要求

- Go 1.24+
- Node.js 20+
- npm 10+
- macOS/Linux 上需有可用的 C 编译器（SQLite 驱动依赖 CGO）

## 快速开始

### 1. 配置环境变量

```bash
cp .env.example .env
```

编辑 `.env`，填入千问 API Key：

```env
DEFAULT_PROVIDER=qwen
QWEN_API_KEY=你的千问APIKey
QWEN_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
QWEN_CHAT_MODEL=qwen-plus
QWEN_VISION_MODEL=qwen-vl-plus
MAX_UPLOAD_MB=10
```

### 2. 安装依赖

```bash
make install
```

### 3. 启动开发环境

分别打开两个终端：

```bash
make dev-backend   # Go 后端 → http://localhost:8080
```

```bash
make dev-frontend  # Vite 前端 → http://localhost:5173
```

访问 `http://localhost:5173`，Vite 会将 `/api` 请求代理转发到后端。

### 4. 本地构建

```bash
make build
./railway-chat-platform
```

访问 `http://localhost:8080`。Vue 构建产物已通过 `go:embed` 打包进 Go 可执行文件，无需额外部署前端。

### 5. 运行测试

```bash
make test
```

## API 接口

### `POST /api/v1/chat/messages`

发送消息和附件，获取智能体回复。

**请求格式**：`multipart/form-data`

| 字段 | 类型 | 说明 |
|------|------|------|
| `session_id` | string | 会话 ID（可选，为空则创建新会话） |
| `provider` | string | 模型提供方（可选，默认 `qwen`） |
| `message` | string | 文本消息 |
| `files` | file[] | 附件文件（图片/文本/音频/PDF） |
| `use_current_page` | bool | 是否启用当前页面上下文 |
| `page_url` | string | 当前页面 URL |
| `page_title` | string | 当前页面标题 |
| `page_text` | string | 当前页面可见文本快照 |

### `GET /api/v1/chat/sessions/:session_id`

读取会话历史，包含消息列表和附件记录。

## 多模态支持

| 文件类型 | 处理方式 |
|----------|----------|
| 图片 (png/jpg/gif/webp) | 转为 `data:image/...;base64` 传入视觉模型 |
| 文本 (txt/md) | 提取文本片段（≤3000 字）进入提示词 |
| 音频 (webm/m4a/mp3/wav) | 浏览器录音会同步转写为文字，并随音频附件进入提示词；普通上传音频仅保存元信息 |
| PDF | 保存文件并记录元信息（文本解析待接入） |

## 智能体特性

- **流式输出**：千问 API 流式响应，前端实时渲染 Markdown
- **联网搜索**：系统提示词要求模型主动调用 `web_search` 核验事实
- **页面感知**：用户输入"结合当前页面"时，自动捕获页面可见文本作为对话上下文
- **附件理解**：支持图文混合提问，模型同时接收文本和图片

## 配置参考

全部配置通过环境变量或 `.env` 文件提供。模型 API Key 仅在 Go 后端读取，前端不接触密钥。

```env
# 运行环境
APP_ENV=development
SERVER_PORT=8080

# 数据存储
DATABASE_PATH=./data/app.db
UPLOAD_DIR=./data/uploads
MAX_UPLOAD_MB=10

# AI 模型
DEFAULT_PROVIDER=qwen

QWEN_API_KEY=
QWEN_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
QWEN_CHAT_MODEL=qwen-plus
QWEN_VISION_MODEL=qwen-vl-plus
```

## 数据库

- SQLite：`data/app.db`（自动创建，含版本化迁移）
- 上传附件：`data/uploads/`（按日期分目录存储）

删除 `data/app.db` 后重启，会自动重建 `chat_sessions`、`chat_messages`、`attachments` 三张表。事故专题和科普内容由前端固定数据维护，不依赖数据库。

## License

本项目仅用于课程设计与技术演示。
