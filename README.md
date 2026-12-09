# MySQL MCP Server

通过 stdio 为 Codex 等 MCP 客户端提供 MySQL 工具。可以连接本地或远程 MySQL 实例，列出数据库和表、查看字段结构，以及执行 SQL。

## 配置 MySQL 连接

复制 `internal/config/config.example.yaml` 为 `internal/config/config.yaml`，至少填写一个连接。连接名可自定义，调用工具时通过 `connection` 指定连接名，通过 `database` 指定实际库名。每个连接都必须填写 `host`、`port`、`user`、`password` 和 `mode`。

```yaml
databases:
  analytics:
    mode: read_only
    host: db.example.com
    port: 3306
    user: analytics_reader
    password: change_me
```

升级旧配置时，可以保留现有连接名，并为每个连接补上 `mode: read_only` 或 `mode: read_write`。

实际配置文件已加入 `.gitignore`。可以通过环境变量 `MYSQL_MCP_CONFIG` 指定其他 YAML 文件。

## 接入 Codex

在项目目录构建：

```sh
mkdir -p bin
go build -o bin/mysql-mcp-server .
```

在 Codex 的 MCP 配置中添加以下内容，并将示例路径替换为项目的绝对路径：

```toml
[mcp_servers.mysql]
command = "/absolute/path/to/mysql-mcp-server/bin/mysql-mcp-server"
cwd = "/absolute/path/to/mysql-mcp-server"
```

重启 Codex 后即可调用以下工具。

| 工具 | 用途 |
| --- | --- |
| `list_databases` | 传入 `connection`，列出该账号可访问的数据库。 |
| `list_tables` | 传入 `connection` 和 `database`，列出表和视图。 |
| `describe_table` | 再传入 `table`，查看字段类型、键、默认值及注释。 |
| `query_database` | 传入 `connection`、`database` 和 `sql`，执行 SQL。 |

`query_database` 默认最多返回 100 行，`limit` 可设为 1 到 500。结果还受约 64 KiB 的大小上限约束，触及上限时通过 `truncated` 标记截断。

## 查询模式

- `read_only` 会先校验 SQL，再开启 MySQL 只读事务执行。支持符合校验规则的单条 `SELECT` 或 `WITH ... SELECT`，会拒绝 SQL 注释、锁定读取和白名单之外的函数调用。可配合 MySQL 只读账号使用。
- `read_write` 按 MySQL 账号已有的权限执行 SQL，账号需具备对应的写权限才能修改数据。

`query_database` 根据配置选择执行模式。缺少 `mode` 或填写其他值时，服务启动会报错。

## 日志

stdout 用于 MCP 协议通信。日志写入 stderr 和 `logs/mysql-mcp-server.log`，可以通过 `MYSQL_MCP_LOG` 修改日志文件路径。查询日志只记录 SQL 长度和 SHA-256 前缀，不记录 SQL 原文。
