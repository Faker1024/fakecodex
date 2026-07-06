# FakeCodex 设计文档

## 1. 文档信息

- 状态：Draft
- 产品名：FakeCodex（暂定）
- 产品形态：纯终端命令行工具
- 目标平台：Windows、macOS、Linux
- 技术方案：Go + Bubble Tea v2

## 2. 产品定义

FakeCodex 是一个完全离线的终端交互模拟器。它通过本地剧本、关键词规则和定时事件，模拟编码 Agent 在终端中的工作过程，包括思考、读取文件、执行命令、展示 Diff 和输出测试结果。

它只复现交互体验，不连接模型服务，也不执行真实的开发操作。

### 2.1 目标

- 在终端中提供接近编码 Agent 的交互观感。
- 无需登录、API Key 和网络连接。
- 编译为单个可执行文件，开箱即用。
- 支持可复现的演示剧本，适合录屏、教学和产品演示。
- 在常见终端宽度和颜色能力下保持稳定显示。

### 2.2 非目标

- 不调用 LLM 或任何远程 API。
- 不执行真实 Shell 命令。
- 不创建、编辑或删除用户文件。
- 不操作 Git 仓库。
- 不实现真实的代码分析能力。
- 不冒充官方 Codex 客户端。

默认界面应显示低调但明确的 `SIMULATION` 标识。

## 3. 用户体验原则

### 3.1 终端原生

程序采用 inline 模式，不使用全屏 alternate screen。已完成内容保留在终端 scrollback 中，只重绘当前活动步骤和输入区域。

### 3.2 看起来真实，行为必须安全

工具调用、命令输出和文件修改都来自模拟事件。命令文本可以看起来真实，但绝不能传递给 `os/exec`。

### 3.3 可控与可复现

同一个剧本配合同一个随机种子，应产生一致的事件顺序、内容和结果。播放速度可以调整，但不能改变逻辑结果。

### 3.4 克制的视觉表现

- 不使用厚重边框或大面积背景色。
- 主要依赖缩进、符号、灰度和少量语义色。
- 成功、失败、警告、Diff 增删使用稳定的颜色语义。
- 窄终端优先保证内容可读，允许隐藏次要状态信息。

## 4. 典型交互

```text
FakeCodex 0.1.0  ·  SIMULATION
workspace: D:\workspace\demo

> 帮我修复登录失效问题

• Inspecting the repository
  └ Read internal/auth/token.go

• Found an expired-token validation issue

• Edited internal/auth/token.go
  42 - return token.ExpiresAt.Before(time.Now())
  42 + return token.ExpiresAt.After(time.Now())

• Running tests
  └ go test ./...
  └ 12 passed

✓ Fixed the token validation issue

> _
```

## 5. 功能范围

### 5.1 MVP

- 启动信息和模拟模式标识。
- 单行或多行用户输入。
- 输入历史导航。
- 流式文本输出。
- Spinner 和活动步骤展示。
- 模拟文件读取、搜索、命令执行、文件修改和测试。
- 统一 Diff 展示。
- 成功、失败、中止三种结束状态。
- JSON 剧本加载。
- 内置剧本选择。
- 关键词匹配剧本。
- 播放速度控制。
- 固定随机种子。
- 终端宽度变化响应。
- 无颜色和 ASCII 兼容模式。

### 5.2 后续版本

- YAML 剧本。
- 会话导出和重播。
- 自定义主题。
- 剧本变量与条件分支。
- 只读扫描当前目录，用真实文件名增强演示可信度。
- 交互式剧本录制器。

只读目录扫描必须独立开关，且不进入 MVP。

## 6. 命令设计

```text
fakecodex [flags]

Flags:
  --scenario <name|path>  使用内置剧本名或本地 JSON 文件
  --speed <number>        播放速度，默认 1.0
  --seed <number>         随机种子
  --loop                  持续重播剧本，默认开启
  --once                  只运行一轮
  --list                  列出可用剧本后退出
  --no-color              禁用颜色
  --ascii                 使用 ASCII 符号
  --version               显示版本
  --help                  显示帮助
```

交互命令：

```text
/help
/clear
/scenario [name]
/speed [number]
/loop [on|off]
/status
/quit
```

快捷键：

- `Enter`：提交输入。
- `Up/Down`：浏览输入历史。
- `Esc`：中止当前模拟任务。
- `Ctrl+C`：首次中止活动任务，无活动任务时退出。
- `Ctrl+L`：清理当前显示。

默认持续模式下，剧本到达 `complete` 或 `fail` 后等待一秒并开始下一轮。此时 `Ctrl+C` 直接退出进程，`Esc` 停止循环并返回输入状态。使用 `--once` 可以只运行一轮。

循环边界不显示轮次或重启提示。每轮根据 seed 派生值轮换事件 `text_variants`、工具 `summary_variants` 和 Diff `variants`，降低重复感，同时保持结果可复现。

## 7. 技术选型

### 7.1 核心依赖

- Go：运行时、构建、嵌入资源和跨平台发布。
- Bubble Tea v2：事件循环、输入处理和终端渲染。
- Lip Gloss v2：颜色、布局、换行和语义样式。
- Bubbles v2：textarea、spinner 等基础组件。

其余能力优先使用标准库：

- `encoding/json`：剧本解析。
- `embed`：内置剧本打包。
- `flag`：启动参数。
- `math/rand/v2`：可复现的模拟变化。
- `time`：事件调度。

MVP 不引入 Cobra、Viper、数据库、日志框架或插件框架。

### 7.2 选择 Go 的原因

- 生成单文件程序，不要求用户安装运行时。
- 冷启动快，适合短生命周期命令行工具。
- 并发和定时事件模型简单。
- 跨平台编译和发布流程成熟。
- Charmbracelet 组件能够覆盖所需的终端交互。

## 8. 系统架构

```text
main / flags
      |
      v
Bubble Tea App
      |
      +--> Input Controller
      +--> Transcript Renderer
      +--> Active Step Renderer
      |
      v
Simulation Engine
      |
      +--> Scenario Loader
      +--> Keyword Router
      +--> Event Scheduler
      |
      v
Embedded / Local JSON Scenarios
```

### 8.1 模块边界

```text
cmd/fakecodex/       程序入口、flag 解析、版本信息
internal/app/        Bubble Tea Model、Update、View
internal/simulation/ 事件定义、状态机、调度器
internal/scenario/   剧本读取、校验、路由
internal/ui/         纯渲染函数和语义样式
internal/platform/   TTY、颜色和终端能力检测
scenarios/           通过 go:embed 打包的内置剧本
```

UI 不直接读取剧本，剧本层不依赖 Bubble Tea。模拟引擎应可在无终端环境中独立测试。

## 9. 状态与事件模型

### 9.1 应用状态

```go
type AppState int

const (
    StateIdle AppState = iota
    StateRunning
    StateCancelling
    StateCompleted
    StateFailed
)
```

主 Model 至少包含：

- 当前应用状态。
- 输入组件和输入历史。
- 已完成的 transcript block。
- 当前活动事件。
- 当前剧本和事件索引。
- 终端宽高。
- 播放速度、随机种子和显示能力。
- 取消函数或任务代次 ID。

任务代次 ID 用于丢弃中止任务残留的延迟消息，避免旧定时事件污染新会话。

### 9.2 事件类型

```text
assistant_start
assistant_chunk
thinking
tool_start
tool_output
diff
approval
notice
complete
fail
pause
```

MVP 可以定义统一事件结构：

```go
type Event struct {
    Type       EventType       `json:"type"`
    DelayMS    int             `json:"delay_ms,omitempty"`
    DurationMS int             `json:"duration_ms,omitempty"`
    Text       string          `json:"text,omitempty"`
    Tool       *ToolPayload    `json:"tool,omitempty"`
    Diff       *DiffPayload    `json:"diff,omitempty"`
    Meta       map[string]any  `json:"meta,omitempty"`
}
```

UI 根据事件类型选择渲染器，不解析事件文本来推断含义。

## 10. 剧本格式

```json
{
  "schema_version": 1,
  "name": "fix-login",
  "title": "Fix login expiration",
  "match": ["登录", "login", "token"],
  "events": [
    {
      "type": "thinking",
      "text": "Inspecting the authentication flow",
      "duration_ms": 700
    },
    {
      "type": "tool_start",
      "tool": {
        "name": "read_file",
        "summary": "Read internal/auth/token.go"
      },
      "duration_ms": 500
    },
    {
      "type": "diff",
      "diff": {
        "path": "internal/auth/token.go",
        "old_start": 42,
        "lines": [
          "- return token.ExpiresAt.Before(time.Now())",
          "+ return token.ExpiresAt.After(time.Now())"
        ]
      }
    },
    {
      "type": "complete",
      "text": "Fixed the token validation issue"
    }
  ]
}
```

### 10.1 校验规则

- `schema_version` 必须为受支持版本。
- `name` 不能为空且只能包含安全字符。
- `events` 至少包含一个事件。
- `delay_ms` 和 `duration_ms` 不能为负数，并设置合理上限。
- `diff` 事件必须包含路径和至少一行内容。
- `tool_start` 必须包含工具名。
- 剧本必须以 `complete` 或 `fail` 收束；缺失时加载器追加失败事件。
- 未知事件类型返回包含文件名和事件序号的错误。

本地剧本中的路径和命令均作为普通文本处理，不访问文件系统，也不传递给 Shell。

## 11. 调度设计

模拟引擎一次只推进一个事件：

1. App 向引擎请求下一个事件。
2. 引擎根据速度计算延迟。
3. Bubble Tea command 返回一个带任务代次 ID 的消息。
4. Update 验证代次 ID。
5. 当前事件完成后写入 transcript，并请求下一个事件。
6. 收到 `Esc` 时提升任务代次 ID，旧消息自然失效。

禁止为所有事件一次性创建大量 goroutine 或 timer。任意时刻只保留当前步骤所需的调度任务。

流式输出由单个事件拆成 chunk tick。速度倍率只影响等待时间，不改变文本内容。

## 12. 渲染设计

### 12.1 区域

- Header：版本、模拟标识、工作目录。
- Transcript：已经完成的用户消息和模拟步骤。
- Active：当前 spinner、流式文字或工具调用。
- Prompt：输入区域和必要的状态提示。

完成的 block 使用 Bubble Tea 的 inline/print-above 能力固化到 scrollback；动态 View 仅包含 Active 和 Prompt。具体 API 在实现时按锁定的 Bubble Tea v2 版本确认。

### 12.2 响应式规则

- `< 60` 列：隐藏工作目录和次要元数据，Diff 不显示行号列。
- `60-99` 列：显示标准布局。
- `>= 100` 列：允许更宽的 Diff 和工具摘要。
- 所有文本使用终端单元格宽度计算，不用字节数或 rune 数代替显示宽度。
- 终端 resize 后重新换行，不改变事件状态。

### 12.3 颜色语义

- 普通文本：终端默认前景色。
- 次要信息：灰色或 faint。
- 活动状态：青色。
- 成功：绿色。
- 警告：黄色。
- 失败：红色。
- Diff 新增：绿色。
- Diff 删除：红色。

遵守 `NO_COLOR` 环境变量。检测不到 TTY、设置 `--no-color` 或终端不支持颜色时，退化为无颜色文本。

### 12.4 Unicode 兼容

默认使用 `•`、`└`、`✓` 等符号。`--ascii` 模式替换为 `*`、`+-`、`OK`，保证旧终端和特殊字体环境可用。

## 13. 安全边界

- 代码中不得导入或调用 `os/exec`。
- 不发起 HTTP、Socket 或 DNS 请求。
- 除显式加载的本地剧本外，不读取用户文件。
- 不写入工作目录或用户主目录。
- 错误和调试信息输出到 stderr，不包含敏感环境变量。
- 外部 JSON 剧本设置文件大小、事件数量和文本长度上限。

CI 应增加静态检查，防止无意引入命令执行或网络能力。

## 14. 错误处理

- 参数错误：输出简短原因、用法提示并返回非零状态。
- 剧本不存在：列出最接近的内置剧本名。
- 剧本格式错误：显示文件、字段或事件序号。
- 非 TTY 环境：使用顺序文本模式，不启动动态输入。
- 终端过窄：显示提示，但尽可能继续工作。
- 用户中止：输出 `Task interrupted`，清理活动状态并返回输入模式。

## 15. 测试策略

### 15.1 单元测试

- JSON 校验和错误定位。
- 关键词路由优先级。
- 速度换算和事件推进。
- 中止后丢弃过期消息。
- Diff、工具块和状态文本渲染。
- ASCII、无颜色和不同宽度输出。

### 15.2 集成测试

- 完整剧本从输入到结束的事件序列。
- `--scenario`、`--list`、`--speed` 和非法参数。
- 非 TTY 顺序输出。
- `Ctrl+C` 和 `Esc` 中止行为。

测试使用可注入时钟，不能依赖真实 sleep。终端快照应固定宽度、颜色能力、随机种子和时间。

### 15.3 手工测试矩阵

- Windows Terminal：PowerShell、CMD。
- macOS Terminal 或 iTerm2。
- Linux：常见终端模拟器。
- 40、60、80、120 列宽。
- TrueColor、256 色、无颜色。
- 中文输入、粘贴、长行和快速 resize。

## 16. 发布设计

使用 GoReleaser 仅作为发布工具，不进入运行时依赖。

发布产物：

```text
fakecodex_windows_amd64.exe
fakecodex_windows_arm64.exe
fakecodex_darwin_amd64
fakecodex_darwin_arm64
fakecodex_linux_amd64
fakecodex_linux_arm64
```

首版同时提供校验和文件。版本通过构建参数注入，`fakecodex --version` 输出版本、提交和构建时间。

## 17. 完成标准

- 在三个目标操作系统中可启动并完成内置剧本。
- 运行期间不产生网络请求、Shell 子进程和文件写入。
- 80 列和 120 列下无明显截断或错位。
- 中文输入和 Unicode 宽度正确。
- 中止后没有残留动画或延迟输出。
- 所有自动化测试通过。
- 发布产物无需额外运行时即可执行。
