# MySQL MCP Server

通过 stdio 为 Codex 等 MCP 客户端提供 MySQL 工具。可以连接本地或远程 MySQL 实例，列出数据库和表、查看字段结构，以及执行 SQL。

## 配置 MySQL 连接

复制 `internal/config/config.example.yaml` 为 `internal/config/config.yaml`。在 `databases` 下为每个连接取名，并用 `mode` 指定其读写模式。同一种模式可以配置多个连接。

```yaml
databases:
  prod:
    mode: read_only
    host: db.example.com
    port: 3306
    user: reader
    password: change_me
  dev:
    mode: read_write
    host: db.example.com
    port: 3306
    user: writer
    password: change_me
```

调用工具时，`connection` 填连接名（如 `dev` 或 `prod`），`database` 填实际库名。例如在 `mysql_tool` 中指定 `connection=dev`、`database=talkin_dev`。同一个连接可以访问账号有权限的多个库。

旧配置中的 `read_only` 和 `read_write` 仍可作为连接名，省略 `mode` 时沿用原有模式。改用新连接名后，请同步更新工具调用中的 `connection`。

实际配置文件已加入 `.gitignore`。可以通过环境变量 `MYSQL_MCP_CONFIG` 指定其他 YAML 文件。

## 接入 Codex

在项目目录构建：

```sh
mkdir -p bin
go build -o bin/mysql-mcp-server .
```

打开用户主目录下的 `~/.codex/config.toml`。这是 Codex 的用户级配置文件，文件不存在时可以新建。如果只想在一个受信任的工作区中启用该工具，也可以编辑该工作区根目录下的 `.codex/config.toml`。

在配置文件中添加以下内容。如果已有 `[mcp_servers.mysql]`，直接更新那一段。将两处项目路径替换为在项目根目录运行 `pwd` 得到的绝对路径。

```toml
[mcp_servers.mysql]
command = "/absolute/path/to/mysql-mcp-server/bin/mysql-mcp-server"
cwd = "/absolute/path/to/mysql-mcp-server"
```

`command` 指向刚编译的可执行文件。`cwd` 是服务的启动目录，服务默认从该目录读取 `internal/config/config.yaml`。

保存后重启 Codex 或 IDE 扩展。已安装 Codex CLI 时，可以运行 `codex mcp list` 查看是否已注册 `mysql`。配置细节见 [Codex MCP 文档](https://learn.chatgpt.com/docs/extend/mcp?surface=cli#configure-with-configtoml)。

服务启动后可调用以下工具。

| 工具 | 用途 |
| --- | --- |
| `list_databases` | 传入 `connection`，列出该账号可访问的数据库。 |
| `list_tables` | 传入 `connection` 和 `database`，列出表和视图。 |
| `describe_table` | 再传入 `table`，查看字段类型、键、默认值及注释。 |
| `query_database` | 传入 `connection`、`database` 和 `sql`，执行 SQL。 |

`query_database` 默认最多返回 100 行，`limit` 可设为 1 到 500。结果还受约 64 KiB 的大小上限约束，触及上限时通过 `truncated` 标记截断。

## 查询模式

- `read_only` 会先校验 SQL，再开启 MySQL 只读事务执行。支持符合校验规则的单条 `SELECT` 或 `WITH ... SELECT`，会拒绝 SQL 注释、锁定读取和白名单之外的函数调用。可配合 MySQL 只读账号使用。
- `read_write` 访问指定库前通过 `SHOW GRANTS` 检查当前账号对目标库的写权限。无法从直接授权确认写权限时，工具返回错误。MySQL 仍会检查具体 SQL 所需的权限。仅通过角色或库名通配符授权的账号，预检可能无法确认。

`query_database` 根据配置选择执行模式。服务启动时会校验连接模式和参数。

## 日志

stdout 用于 MCP 协议通信。日志写入 stderr 和 `logs/mysql-mcp-server.log`，可以通过 `MYSQL_MCP_LOG` 修改日志文件路径。查询日志只记录 SQL 长度和 SHA-256 前缀，不记录 SQL 原文。
