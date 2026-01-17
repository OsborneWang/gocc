# Go项目目录结构最佳实践

本文档解释了goConnect项目的目录结构设计，以及为什么采用这种组织方式。

## 目录结构概览

```
goConnect/
├── cmd/                    # 可执行程序入口点
│   └── goconnect/
│       └── main.go        # 主程序入口
├── internal/              # 私有应用代码
│   ├── config/           # 配置管理
│   │   ├── config.go
│   │   └── server.go
│   ├── ssh/              # SSH客户端
│   │   └── client.go
│   └── commands/         # 命令实现
│       ├── add.go
│       ├── list.go
│       ├── connect.go
│       └── remove.go
├── go.mod                # Go模块定义
├── go.sum                # 依赖版本锁定
└── README.md             # 项目文档
```

## 为什么使用这种结构？

### 1. `cmd/` 目录 - 应用程序入口点

**用途**：存放所有可执行程序的main包

**为什么这样设计？**
- 支持一个项目包含多个可执行文件
- 保持main.go简洁，只负责程序启动和命令路由
- 便于构建和安装特定的命令

**示例场景**：
```
cmd/
├── goconnect/          # CLI工具
│   └── main.go
├── goconnect-server/   # 假设将来添加服务器端
│   └── main.go
└── goconnect-gui/      # 假设将来添加GUI版本
    └── main.go
```

**构建命令**：
```bash
# 构建特定程序
go build ./cmd/goconnect

# 构建所有程序
go build ./cmd/...

# 安装到 $GOPATH/bin
go install ./cmd/goconnect
```

### 2. `internal/` 目录 - 私有应用代码

**用途**：存放项目的核心业务逻辑

**为什么叫 internal？**
- Go编译器的特殊规则：`internal/` 下的包**只能被同一模块内的代码导入**
- 防止外部项目依赖你的内部实现
- 给你自由重构的空间，不用担心破坏外部兼容性

**示例**：
```go
// ✅ 允许：同一项目内导入
// 在 cmd/goconnect/main.go 中
import "goConnect/internal/config"

// ❌ 禁止：外部项目无法导入
// 在其他项目中
import "github.com/yourname/goConnect/internal/config"  // 编译错误！
```

**按功能模块划分**：
- `internal/config/` - 配置文件的读写和管理
- `internal/ssh/` - SSH连接的建立和管理
- `internal/commands/` - 各个CLI命令的具体实现

### 3. 包的职责划分

#### `cmd/goconnect/main.go` - 薄层入口
```go
// 职责：
// 1. 解析命令行参数
// 2. 路由到对应的命令处理函数
// 3. 处理顶层错误
// 4. 程序退出

// 不应该包含：
// - 复杂的业务逻辑
// - 数据处理
// - 文件操作
```

#### `internal/config/` - 配置管理
```go
// 职责：
// 1. 定义数据结构（Server, Config）
// 2. 配置文件的读写
// 3. 配置的增删改查

// 优点：
// - 可以单独测试
// - 可以被多个命令复用
// - 修改配置格式只需改这一个包
```

#### `internal/ssh/` - SSH客户端
```go
// 职责：
// 1. 建立SSH连接
// 2. 处理终端交互
// 3. 管理会话生命周期

// 优点：
// - SSH逻辑与命令逻辑分离
// - 可以单独测试连接功能
// - 将来可以添加其他SSH功能（端口转发等）
```

#### `internal/commands/` - 命令实现
```go
// 职责：
// 1. 实现每个CLI命令的具体逻辑
// 2. 用户交互（提示输入、显示输出）
// 3. 调用config和ssh包完成任务

// 优点：
// - 每个命令独立文件，易于维护
// - 可以单独测试每个命令
// - 添加新命令不影响现有代码
```

## 标准Go项目布局

我们的项目遵循Go社区的[标准项目布局](https://github.com/golang-standards/project-layout)，这是一个被广泛采用的约定。

### 常见目录说明

| 目录 | 用途 | 本项目是否使用 |
|------|------|----------------|
| `cmd/` | 可执行程序入口 | ✅ 使用 |
| `internal/` | 私有应用代码 | ✅ 使用 |
| `pkg/` | 可被外部导入的公共库 | ❌ 暂不需要 |
| `api/` | API定义（OpenAPI/Swagger等） | ❌ 暂不需要 |
| `web/` | Web应用资源（HTML/CSS/JS） | ❌ 暂不需要 |
| `configs/` | 配置文件模板 | ❌ 暂不需要 |
| `test/` | 额外的测试数据 | ❌ 暂不需要 |
| `docs/` | 设计文档和用户文档 | ❌ 暂不需要 |
| `scripts/` | 构建、安装、分析等脚本 | ❌ 暂不需要 |

### 何时使用 `pkg/` vs `internal/`

**使用 `internal/`（我们的选择）**：
- 代码只供本项目使用
- 不希望被外部项目导入
- 可以自由修改API而不担心破坏兼容性

**使用 `pkg/`**：
- 代码设计为可复用的库
- 希望其他项目可以导入使用
- 需要维护稳定的公共API

**示例**：
```
项目A（库项目）：
├── pkg/
│   └── sshclient/      # 通用SSH客户端库，供其他项目使用
└── internal/
    └── utils/          # 仅供本项目使用的工具函数

项目B（应用项目，如goConnect）：
└── internal/           # 所有代码都是应用特定的
    ├── config/
    ├── ssh/
    └── commands/
```

## 对比其他结构

### ❌ 单文件结构（不推荐）
```
goConnect/
└── main.go    # 所有代码在一个文件（500+行）
```

**问题**：
- 代码难以组织和查找
- 无法进行模块化测试
- 多人协作容易冲突
- 不符合Go最佳实践

### ⚠️ 扁平结构（仅适合极小项目）
```
goConnect/
├── main.go
├── config.go
├── ssh.go
└── commands.go
```

**问题**：
- 所有包名都是 `main`，无法复用
- 随着功能增加会变得混乱
- 难以进行单元测试
- 不利于学习模块化设计

### ✅ 标准结构（推荐，当前使用）
```
goConnect/
├── cmd/goconnect/main.go
└── internal/
    ├── config/
    ├── ssh/
    └── commands/
```

**优点**：
- 清晰的模块划分
- 易于测试和维护
- 符合Go社区标准
- 易于扩展新功能
- 便于团队协作

## 实际应用示例

### 场景1：添加新命令

假设要添加一个 `edit` 命令来编辑服务器配置：

```bash
# 1. 创建新文件
internal/commands/edit.go

# 2. 实现命令逻辑
package commands
func Edit(name string) error { ... }

# 3. 在main.go中添加路由
case "edit":
    commands.Edit(os.Args[2])
```

**优点**：不需要修改其他命令的代码，影响范围小。

### 场景2：添加配置加密

假设要加密存储密码：

```bash
# 只需修改 internal/config/ 包
internal/config/encryption.go  # 新增加密函数
internal/config/config.go      # 修改SaveConfig和LoadConfig

# 其他代码无需改动！
# commands/ 和 ssh/ 包不需要知道加密细节
```

**优点**：修改局部化，不影响其他模块。

### 场景3：添加Web界面

假设将来要添加Web管理界面：

```
cmd/
├── goconnect/          # 原有CLI工具
│   └── main.go
└── goconnect-web/      # 新增Web服务器
    └── main.go

internal/
├── config/             # CLI和Web共享
├── ssh/                # CLI和Web共享
├── commands/           # CLI专用
└── web/                # Web专用
    ├── handlers/
    └── templates/
```

**优点**：复用现有的config和ssh逻辑，不需要重写。

## 包的导入关系

```
cmd/goconnect/main.go
    ↓ 导入
internal/commands/
    ↓ 导入
internal/config/  ←→  internal/ssh/
```

**规则**：
- `cmd/` 可以导入 `internal/` 下的任何包
- `internal/` 下的包可以互相导入
- 避免循环依赖（A导入B，B又导入A）

## 测试组织

虽然本项目暂未添加测试，但标准结构便于添加测试：

```
internal/config/
├── config.go
├── config_test.go      # 测试配置读写
├── server.go
└── server_test.go      # 测试数据结构

internal/ssh/
├── client.go
└── client_test.go      # 测试SSH连接（可以mock）

internal/commands/
├── add.go
├── add_test.go         # 测试add命令
├── list.go
└── list_test.go        # 测试list命令
```

**运行测试**：
```bash
# 测试所有包
go test ./...

# 测试特定包
go test ./internal/config

# 测试覆盖率
go test -cover ./...
```

## 项目演进示例

### 阶段1：当前状态（学习阶段）
```
goConnect/
├── cmd/goconnect/
└── internal/
    ├── config/
    ├── ssh/
    └── commands/
```

### 阶段2：添加测试
```
goConnect/
├── cmd/goconnect/
├── internal/
│   ├── config/
│   │   ├── *.go
│   │   └── *_test.go
│   ├── ssh/
│   │   ├── *.go
│   │   └── *_test.go
│   └── commands/
│       ├── *.go
│       └── *_test.go
└── testdata/              # 测试数据
    └── sample_config.json
```

### 阶段3：提取可复用库
```
goConnect/
├── cmd/goconnect/
├── pkg/                   # 公共库
│   └── sshclient/        # 通用SSH客户端
├── internal/             # 应用特定代码
│   ├── config/
│   └── commands/
└── examples/             # 使用示例
    └── simple_connect.go
```

### 阶段4：多程序支持
```
goConnect/
├── cmd/
│   ├── goconnect/        # CLI工具
│   ├── goconnect-web/    # Web界面
│   └── goconnect-tui/    # 终端UI
├── pkg/
│   └── sshclient/
├── internal/
│   ├── config/
│   ├── commands/         # CLI专用
│   ├── web/              # Web专用
│   └── tui/              # TUI专用
└── web/
    ├── static/
    └── templates/
```

## 常见问题

### Q1: 为什么不直接把main.go放在根目录？

**A**:
- 根目录的main.go意味着整个项目是一个main包
- 无法创建其他可导入的包
- 不支持多个可执行文件
- 不符合Go项目标准

### Q2: internal和pkg有什么区别？

**A**:
- `internal/`: Go编译器强制私有，外部项目无法导入
- `pkg/`: 公共库，外部项目可以导入
- 本项目使用`internal/`因为代码是应用特定的

### Q3: 可以在internal下再创建子目录吗？

**A**:
可以！根据需要组织：
```
internal/
├── config/
├── ssh/
├── commands/
└── utils/           # 内部工具函数
    ├── validation/
    └── formatting/
```

### Q4: 什么时候应该拆分包？

**A**: 考虑拆分的信号：
- 单个文件超过300-500行
- 多个不相关的功能混在一起
- 想要单独测试某个功能
- 代码可能被多处复用

### Q5: 包名应该怎么命名？

**A**: Go包命名最佳实践：
- 使用小写单词，不要下划线或驼峰
- 简短但有意义：`config` 而不是 `configuration`
- 避免通用名称：`util`、`common`、`base`
- 包名应该是单数：`config` 而不是 `configs`

## 学习资源

1. **官方文档**：
   - [How to Write Go Code](https://golang.org/doc/code)
   - [Organizing a Go module](https://go.dev/doc/modules/layout)

2. **社区标准**：
   - [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
   - [Go Project Layout](https://medium.com/golang-learn/go-project-layout-e5213cdcfaa2)

3. **最佳实践**：
   - [Effective Go](https://golang.org/doc/effective_go)
   - [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

## 总结

这种目录结构的核心思想：

1. **关注点分离**：每个包有明确的职责
2. **可测试性**：模块化设计便于单元测试
3. **可扩展性**：添加新功能不影响现有代码
4. **可维护性**：清晰的结构便于理解和修改
5. **标准化**：遵循社区约定，便于协作

虽然对于小项目看起来"过度设计"，但这正是学习专业Go开发的最佳实践！随着项目增长，你会发现这种结构的价值。
