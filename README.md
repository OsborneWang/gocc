# goConnect - SSH连接管理器

一个用Go语言构建的简单命令行工具，用于管理和快速连接SSH服务器。

## 功能特性

- **添加服务器**：存储SSH服务器配置，包括名称、主机、端口、用户名和密码
- **列出服务器**：以格式化表格查看所有已配置的服务器
- **快速连接**：通过名称一键连接到服务器
- **删除服务器**：删除不再需要的服务器配置
- **简单存储**：配置以JSON格式存储，具有受限的文件权限

## 安装

### 前置要求

- Go 1.16 或更高版本
- Git（可选，用于克隆）

### 从源码构建

```bash
# 克隆仓库（或下载源代码）
git clone <仓库地址>
cd goConnect

# 构建二进制文件
go build -o gocc.exe cmd/goconnect/main.go

# 可选：移动到PATH中的目录
# Linux/macOS:
sudo mv gocc /usr/local/bin/

# Windows: 移动到PATH中的目录或将当前目录添加到PATH
```

## 使用方法

### 添加新服务器

```bash
gocc add prod-server
```

系统会提示您输入：
- 主机（IP地址或域名）
- 端口（默认：22）
- 用户名
- 密码

### 列出所有服务器

```bash
gocc list
# 或
gocc ls
```

### 连接到服务器

```bash
gocc connect prod-server
# 或简写
gocc prod-server
```

### 删除服务器

```bash
gocc remove prod-server
# 或
gocc rm prod-server
```

### 显示帮助

```bash
gocc help
```

## 配置

配置存储在JSON文件中，位置为：
- **Linux/macOS**: `~/.config/goConnect/config.json`
- **Windows**: `%APPDATA%\goConnect\config.json`

配置文件具有受限权限（0600）以保护存储的凭据。

### 配置示例

```json
{
  "servers": [
    {
      "name": "prod-server",
      "host": "192.168.1.100",
      "port": "22",
      "user": "admin",
      "password": "secret123"
    }
  ]
}
```

## 安全注意事项

⚠️ **重要安全提示**：

1. **密码存储**：密码当前以**明文**形式存储在配置文件中。虽然文件具有受限权限（0600），但这对于生产环境来说并不安全。

2. **主机密钥验证**：当前实现使用`InsecureIgnoreHostKey()`，不验证SSH主机密钥。这使连接容易受到中间人攻击。

3. **学习项目**：此工具设计为学习项目，用于理解Go和SSH连接。**请勿在生产系统或敏感环境中使用**。

### 生产环境建议改进

- 使用基于SSH密钥的身份验证而不是密码
- 实现适当的主机密钥验证
- 加密存储的密码（例如，使用go-keyring或AES加密）
- 添加SSH代理转发支持
- 实现连接超时和重试逻辑

## 项目结构

```
goConnect/
├── cmd/
│   └── goconnect/
│       └── main.go           # 程序入口点
├── internal/
│   ├── config/
│   │   ├── config.go         # 配置文件管理
│   │   └── server.go         # 服务器数据结构
│   ├── ssh/
│   │   └── client.go         # SSH连接逻辑
│   └── commands/
│       ├── add.go            # 添加服务器命令
│       ├── list.go           # 列出服务器命令
│       ├── connect.go        # 连接命令
│       └── remove.go         # 删除服务器命令
├── go.mod
├── go.sum
└── README.md
```

## 依赖项

- `golang.org/x/crypto/ssh` - 官方Go SSH实现
- `golang.org/x/crypto/ssh/terminal` - 交互式会话的终端处理

## 学习目标

此项目演示了：
- 使用`internal/`包的Go项目结构
- 使用`flag`包进行命令行参数解析
- JSON配置文件处理
- Go中的SSH客户端实现
- Go中的错误处理模式
- 文件I/O和权限管理
- 交互式终端会话

## 故障排除

### 连接失败

- 验证服务器是否可达：`ping <主机>`
- 检查SSH端口是否开放：`telnet <主机> <端口>`
- 验证凭据是否正确
- 检查防火墙设置

### 找不到配置文件

当您添加第一个服务器时，配置文件会自动创建。如果遇到问题，请检查以下目录的权限：
- Linux/macOS: `~/.config/`
- Windows: `%APPDATA%\`

### 权限被拒绝错误

在Linux/macOS上，确保配置文件具有正确的权限：
```bash
chmod 600 ~/.config/goConnect/config.json
```

## 未来增强功能

学习的潜在改进：
- [ ] SSH密钥身份验证支持
- [ ] 适当的主机密钥验证
- [ ] 密码加密
- [ ] 连接历史/日志记录
- [ ] 端口转发支持
- [ ] 配置导入/导出
- [ ] 单元测试
- [ ] 与系统密钥环集成
- [ ] 支持跳板机/堡垒主机

## 许可证

这是一个学习项目。可以根据需要自由使用、修改和分发。

## 贡献

这是一个个人学习项目，但欢迎提出建议和改进！

## 致谢

- 使用Go优秀的标准库构建
- 使用官方`golang.org/x/crypto/ssh`包
- 受快速管理多个SSH连接需求的启发
