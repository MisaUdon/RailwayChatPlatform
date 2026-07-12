# RailwayChatPlat

阿达穆斯高铁事故多模态智能分析与高铁信息化科普平台。

项目以 2026 年 1 月 18 日西班牙 Adamuz 附近高速列车脱轨相撞事故为案例，围绕轨道结构状态、检测维护闭环、监测告警验证、邻线封锁与应急协同四条风险链路，构建事故专题、交互式虚拟情景演示和智能问答模块，用于高速铁路信息化课程设计与技术科普展示。

> 注意：事故专题内容用于课程设计、技术科普和 IT 解决方案演示，不替代官方通报、事故调查报告或真实铁路应急指挥依据。

## 当前能力

- 首页：展示平台入口、事故主线概括和铁路运行视频。视频保留在首页右侧复盘卡片中，按 1280x800 原始比例显示，支持播放、暂停、音量控制；离开首页后自动暂停。
- 事件分析专题：提供事故概览、关键事实、复盘时间线和四条风险链路入口。
- 四组技术科普：分别对应 BIM/CPS 数字孪生、轨道 PHM、多维告警 V&V、5G-R 应急智能体。
- 虚拟情景演示：每条风险链路都有独立交互参数和反馈逻辑，用动态铁路场景解释技术机制。
- 智能问答页：采用主流 AI 平台式布局，支持文本、附件、图片、录音和当前页面上下文提问。
- AI 对话悬浮窗：在事件专题页面显示，进入页面时短暂提示“询问页面相关问题”，可围绕当前页面继续问答。
- 联网搜索：Qwen 模型调用开启 `enable_search`，系统提示词要求默认主动使用 `web_search` 核验事实。
- 当前页面分析：用户输入“结合当前页面”时，前端采集页面可见文本快照并随问题发送给模型。
- 语音转写：浏览器录制的 webm 音频会先转成文字，再与音频附件一起上传给模型。

## 技术栈

| 层级 | 技术 |
| --- | --- |
| 前端 | Vue 3、TypeScript、Vite 7、Element Plus、Pinia、Vue Router、Three.js |
| 后端 | Go 1.24、Gin、GORM、SQLite CGO |
| AI | 阿里云通义千问 DashScope OpenAI 兼容接口 |
| 构建 | Make、Vite、go:embed 单二进制交付 |
| 数据 | SQLite 会话记录、本地上传附件目录 |

## 项目结构

```text
RailwayChatPlat/
├── frontend/
│   └── src/
│       ├── api/                     # axios 请求封装
│       ├── assets/                  # 图片、首页视频等静态资源
│       ├── components/
│       │   ├── FloatingAIWidget.vue # 事件页 AI 悬浮窗
│       │   └── visualizations/      # 四组交互式风险链路演示
│       ├── data/                    # 事故专题固定内容
│       ├── layouts/                 # 主布局与导航
│       ├── router/                  # Vue Router
│       ├── styles/                  # 全局样式
│       ├── utils/                   # Markdown、页面上下文、语音识别
│       └── views/
│           ├── HomeView.vue
│           ├── EventView.vue
│           ├── CauseDetailView.vue
│           └── ChatView.vue
├── backend/
│   ├── cmd/server/                  # Go 服务入口
│   └── internal/
│       ├── app/                     # 应用组装和嵌入前端产物
│       ├── config/                  # 环境变量加载
│       ├── database/                # SQLite 初始化和迁移
│       ├── handler/                 # HTTP handler
│       ├── middleware/              # CORS、RequestID
│       ├── model/                   # 会话、消息、附件模型
│       ├── router/                  # API 路由和 SPA fallback
│       └── service/                 # 聊天业务和 Qwen 适配
├── data/                            # 运行时数据库和上传文件
├── Makefile
├── .env.example
└── README.md
```

## 页面路由

| 路径 | 页面 | 说明 |
| --- | --- | --- |
| `/` | 首页 | 平台介绍、事故主线、运行视频、专题与问答入口 |
| `/event` | 事件分析专题 | 事故概览、关键事实、时间线、四条风险链路 |
| `/event/causes/:slug` | 风险链路详情 | 技术说明、证据关注点、解决方案和虚拟情景演示 |
| `/chat` | 智能问答 | 完整 AI 对话工作台，支持附件、语音和当前页面上下文 |

AI 悬浮窗目前只在 `/event` 和 `/event/causes/:slug` 页面显示。

## 环境要求

- Go 1.24+
- Node.js 20+
- npm 10+
- macOS/Linux 需要可用 C 编译器，因为 SQLite 驱动依赖 CGO
- 浏览器语音转写依赖浏览器 Web Speech API，可用性取决于浏览器支持情况

## 配置

复制环境变量模板：

```bash
cp .env.example .env
```

编辑 `.env`。不要把真实 API Key 提交到版本库。

```env
APP_ENV=development
SERVER_PORT=8080

DATABASE_PATH=./data/app.db
UPLOAD_DIR=./data/uploads
MAX_UPLOAD_MB=10

DEFAULT_PROVIDER=qwen
QWEN_API_KEY=你的通义千问APIKey
QWEN_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
QWEN_CHAT_MODEL=qwen-plus
QWEN_VISION_MODEL=qwen-vl-plus
```

### 模型配置说明

- `QWEN_CHAT_MODEL`：普通文本、联网搜索、页面上下文分析使用的模型。
- `QWEN_VISION_MODEL`：上传图片时自动切换到视觉模型。
- 当前 Qwen 请求参数包含 `enable_thinking: true`、`enable_search: true`、`result_format: "message"`、`stream: true`、`incremental_output: true`。
- `web_search` 通过 Qwen 内置联网能力启用；`web_extractor` 不在本地注册，系统提示词会要求模型在公网 URL 场景下按需使用内置抽取能力。

## 安装依赖

使用 Make：

```bash
make install
```

不使用 Make：

```bash
cd frontend
npm install
```

```bash
cd backend
go mod download
```

## 开发运行

推荐开两个终端分别运行前后端。

使用 Make：

```bash
make dev-backend
```

```bash
make dev-frontend
```

不使用 Make：

```bash
cd backend
go run ./cmd/server
```

```bash
cd frontend
npm run dev
```

访问：

- 前端开发服务：http://localhost:5173
- 后端服务：http://localhost:8080

开发时访问 `http://localhost:5173`，Vite 会把 `/api` 请求代理到后端。需要频繁预览前端改动时，保持 `npm run dev` 运行即可，不需要每次构建 Go 二进制。

## 构建与运行

```bash
make build
./railway-chat-platform
```

构建流程会先执行前端 `vue-tsc -b && vite build`，再把产物写入 `backend/internal/app/web`，最后由 Go 通过 `go:embed` 打包进 `railway-chat-platform`。运行后访问：

```text
http://localhost:8080
```

不使用 Make：

```bash
cd frontend
npm run build
```

```bash
cd backend
go build -o ../railway-chat-platform ./cmd/server
cd ..
./railway-chat-platform
```

## 测试

```bash
make test
```

等价于：

```bash
cd frontend
npm run type-check
```

```bash
cd backend
go test ./...
```

## API

### `POST /api/v1/chat/messages`

发送消息、附件、页面上下文和语音转写，返回模型回复。

请求格式：`multipart/form-data`

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `session_id` | string | 会话 ID，可为空 |
| `provider` | string | 模型提供方，默认 `qwen` |
| `message` | string | 用户文本问题 |
| `files` | file[] | 附件，支持图片、文本、音频、PDF 元信息 |
| `audio_transcripts` | JSON string | 语音附件转写结果，格式为 `[{ "name": "...", "text": "..." }]` |
| `use_current_page` | bool | 是否启用当前页面上下文 |
| `page_url` | string | 当前页面 URL |
| `page_title` | string | 当前页面标题 |
| `page_text` | string | 当前页面可见文本快照 |

### `GET /api/v1/chat/sessions/:session_id`

读取指定会话历史，返回会话、消息和附件记录。

## 附件处理

| 类型 | 当前处理方式 |
| --- | --- |
| 图片 | 转为 data URL，进入视觉模型消息内容 |
| 文本、Markdown | 读取文本摘录，合入用户提示词 |
| 浏览器录音 webm | 保存附件，同时把浏览器语音转写文本合入提示词 |
| 其他音频 | 保存附件；没有转写时只记录元信息，不猜测音频内容 |
| PDF | 保存附件并记录元信息，文本解析尚未接入 |

## 运行时数据

- SQLite 数据库：`data/app.db`
- 上传附件：`data/uploads/`

首次启动会自动创建运行目录和数据库表。删除 `data/app.db` 后重启会重建会话、消息和附件表。事故专题内容由前端固定数据维护，不依赖数据库。

## 设计与交互备注

- 首页被限制在一屏内呈现，避免滚动条；首页视频离开路由时会自动暂停。
- 事件专题的四条风险链路均提供独立参数化虚拟情景，不同链路的输入参数和反馈逻辑不完全相同。
- AI 悬浮窗进入事件页时会短暂展示“询问页面相关问题”，提示用户可针对当前页面提问。
- 智能问答页和悬浮窗采用白底、浅灰侧栏、细边框、10px 圆角的主流 AI 平台式排版。

## License

本项目仅用于课程设计与技术演示。
