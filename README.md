# FakeCodex

FakeCodex 是一个完全离线的终端模拟器。它通过本地 JSON 剧本模拟编码 Agent 的思考、工具调用、Diff 和测试输出。

它不需要登录或 API Key，不连接模型服务，不执行真实命令，也不会修改项目文件。

> FakeCodex 是独立的演示工具，不是 OpenAI 官方产品。界面始终显示 `SIMULATION` 标识。

## 构建

需要 Go 1.25 或更高版本。

```bash
go build -o fakecodex ./cmd/fakecodex
```

Windows：

```powershell
go build -o fakecodex.exe ./cmd/fakecodex
./fakecodex.exe
```

## 使用

直接进入交互模式：

```bash
fakecodex
```

选择固定剧本：

```bash
fakecodex --scenario fix-login
fakecodex --scenario build-feature --speed 2
fakecodex --scenario test-failure --ascii --no-color
```

查看内置剧本：

```bash
fakecodex --list
```

管道模式不会播放动画，适合脚本和测试：

```bash
echo "帮我修复登录问题" | fakecodex
fakecodex --scenario fix-login > transcript.txt
```

## 启动参数

```text
--scenario <name|path>  内置剧本名或本地 JSON 文件
--speed <number>        播放速度，默认 1.0
--seed <number>         可复现的时序随机种子
--list                  列出内置剧本
--loop                  持续重播剧本，默认开启
--once                  只运行一轮
--no-color              禁用颜色
--ascii                 使用 ASCII 符号
--version               显示版本信息
--help                  显示帮助
```

## 交互命令

```text
/help
/clear
/scenario [name|auto]
/speed [number]
/loop [on|off]
/status
/quit
```

- `Esc`：中止当前模拟。
- `Ctrl+C`：中止当前模拟；空闲时退出。
- `Up/Down`：浏览输入历史。
- `Ctrl+L`：清理终端。

## 自定义剧本

使用 `--scenario path/to/demo.json` 加载本地剧本。所有命令和路径都只作为显示文本，不会执行或读取。

```json
{
  "schema_version": 1,
  "name": "demo",
  "title": "Demo task",
  "match": ["demo"],
  "events": [
    {
      "type": "thinking",
      "text": "Inspecting the project",
      "duration_ms": 500
    },
    {
      "type": "tool_start",
      "tool": {
        "name": "shell_command",
        "summary": "Run tests",
        "command": "go test ./..."
      },
      "duration_ms": 700
    },
    {
      "type": "tool_output",
      "text": "All tests passed"
    },
    {
      "type": "complete",
      "text": "Task completed"
    }
  ]
}
```

支持的事件类型：

```text
assistant_start  assistant_chunk  thinking  tool_start  tool_output
diff             approval         notice    pause       complete    fail
```

事件可使用 `text_variants` 提供多组文案，工具可使用 `summary_variants`，Diff 可使用 `variants`。持续运行时会轮换这些内容，但不会显示循环次数或重启提示。

## 开发验证

```bash
go fmt ./...
go vet ./...
go test ./...
go build ./cmd/fakecodex
```

架构和完整执行计划见 [DESIGN.md](DESIGN.md) 与 [EXECUTION.md](EXECUTION.md)。
