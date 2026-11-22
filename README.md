# Pakku 帕克

一个轻量级的 Go 语言微框架，提供模块加载、依赖注入、配置管理等核心功能。

> **核心特点**: 无第三方依赖、模块化设计、快速开发

```
                 _      _
 _ __     __ _  | | __ | | __  _   _
| '_ \   / _` | | |/ / | |/ / | | | |
| |_) | | (_| | |   <  |   <  | |_| |
| .__/   \__,_| |_|\_\ |_|\_\  \__,_|
|_|
```

## 快速开始

### 安装

```bash
go get -u github.com/wup364/pakku
```

### 基础示例

创建一个最简单的 HTTP 服务:

```go
package main

import (
    "net/http"
    "github.com/wup364/pakku"
    "github.com/wup364/pakku/pkg/logs"
    "github.com/wup364/pakku/ipakku"
)

func main() {
    // 创建应用构建器
    builder := pakku.NewApplication("my-app")

    // 启用配置模块和服务模块
    builder.PakkuModules().EnableAppConfig().EnableAppService()

    // 设置日志级别
    builder.PakkuConfigure().SetLoggerLevel(logs.LOG_LEVEL_DEBUG)

    // 启动应用
    app := builder.BootStart()

    // 获取服务模块
    service := app.PakkuModules().GetAppService()

    // 注册路由
    service.Get("/hello", func(rw http.ResponseWriter, r *http.Request) {
        rw.Write([]byte("Hello, Pakku!"))
    })

    // 启动 HTTP 服务
    service.StartHTTP(ipakku.HTTPServiceConfig{
        ListenAddr: ":8080",
    })
}
```

## 核心概念

### 模块 (Module)

Pakku 的核心是模块系统。所有实现 `ipakku.Module` 接口的对象都可以作为模块被加载。

```go
// Module 接口
type Module interface {
    AsModule() Opts
}

// 模块配置
type Opts struct {
    Name        string                        // 模块 ID(可选)
    Version     float64                       // 模块版本 (必填)
    Description string                        // 模块描述 (可选)
    Updaters    func(app Application) Updaters // 升级执行器 (可选)
    OnReady     func(app Application)          // 加载前回调 (可选)
    OnSetup     func()                        // 安装回调 (可选)
    OnInit      func()                        // 初始化回调 (可选)
}
```

### 模块生命周期

```
OnReady -> OnSetup -> OnUpdate -> OnInit -> OnLoaded
   ↓         ↓          ↓          ↓          ↓
  准备      安装        升级       初始化      完成
```

### 依赖注入

使用 `@autowired` 标签实现自动依赖注入:

```go
type MyModule struct {
    config ipakku.AppConfig `@autowired:""`           // 自动注入 AppConfig
    cache  ipakku.AppCache  `@autowired:"AppCache"`   // 指定模块名注入
}
```

### 配置管理

使用 `@autoConfig` 和 `@value` 标签自动管理配置:

```go
type MyConfig struct {
    Host     string `@value:"server.host"`        // 从配置路径取值
    Port     int    `@value:"server.port:8080"`   // 带默认值
    DBConfig struct {
        User string `@value:"db.user"`
    }
}

type MyModule struct {
    config MyConfig `@autoConfig:"myapp"`  // 配置前缀
}
```

## 内置模块

| 模块名        | 接口             | 描述                                                             |
| ------------- | ---------------- | ---------------------------------------------------------------- |
| AppConfig     | `ipakku.IConfig` | 配置模块，使用 JSON 格式存储，文件位置：`./.conf/{appName}.json` |
| AppCache      | `ipakku.ICache`  | 本地内存缓存 (基于 map)，如需 Redis 等需自行实现                 |
| AppEvent      | `ipakku.IEvent`  | 事件模块，默认未实现，需自行实现 (如 Kafka、RabbitMQ 等)         |
| AppService    | -                | 网络服务模块 (HTTP/RPC)，不可重写但可选启用                      |
| AppStaticPage | -                | 静态页面模块，依赖 AppService                                    |

## 模块启用方式

```go
builder := pakku.NewApplication("my-app")

// 方式 1: 链式调用
builder.PakkuModules()
    .EnableAppConfig()        // 配置模块
    .EnableAppCache()         // 缓存模块
    .EnableAppEvent()         // 事件模块
    .EnableAppService()       // 网络服务模块
    .EnableAppStaticPage()    // 静态页面模块 (会自动启用 AppService)
    .BootStart()

// 方式 2: 通过 PakkuConfigure 启用
builder.PakkuConfigure()
    .SetLoggerLevel(logs.LOG_LEVEL_DEBUG)
    .PakkuModules()
    .EnableAppConfig()
    .BootStart()
```

## 高级特性

### 1. 自定义模块

```go
// 定义自定义模块
type MyCustomModule struct {
    config ipakku.AppConfig `@autowired:""`
}

func (m *MyCustomModule) AsModule() ipakku.Opts {
    return ipakku.Opts{
        Name:        "MyCustomModule",
        Version:     1.0,
        Description: "我的自定义模块",
        OnReady: func(app ipakku.Application) {
            // 模块加载前执行
            logs.Info("Module ready")
        },
        OnInit: func() {
            // 模块初始化执行
            logs.Info("Module init")
        },
    }
}

// 加载自定义模块
builder := pakku.NewApplication("my-app")
builder.CustomModules().AddModule(new(MyCustomModule))
app := builder.BootStart()
```

### 2. 模块版本升级

```go
type MyModule struct{}

func (m *MyModule) AsModule() ipakku.Opts {
    return ipakku.Opts{
        Name:    "MyModule",
        Version: 2.0,
        Updaters: func(app ipakku.Application) ipakku.Updaters {
            return ipakku.Updaters{
                &v1_0To1_5Updater{}, // 1.0 -> 1.5
                &v1_5To2_0Updater{}, // 1.5 -> 2.0
            }
        },
    }
}

// 升级器实现
type v1_0To1_5Updater struct{}
func (u *v1_0To1_5Updater) Version() float64 { return 1.5 }
func (u *v1_0To1_5Updater) Execute(app ipakku.Application) error {
    // 执行数据迁移等升级逻辑
    return nil
}
```

### 3. 模块事件监听

```go
builder := pakku.NewApplication("my-app")

// 监听特定模块的事件
builder.ModuleEvents().Listen(
    "MyModule",
    ipakku.ModuleEventOnReady,
    func(module any, app ipakku.Application) {
        logs.Info("MyModule is ready")
    },
)

// 监听所有模块的 OnInit 事件
builder.ModuleEvents().Listen(
    "*",
    ipakku.ModuleEventOnInit,
    func(module any, app ipakku.Application) {
        logs.Infof("Module %T initialized", module)
    },
)

app := builder.BootStart()
```

### 4. 重写内置模块接口

```go
// 1. 实现自己的配置接口
type MyConfig struct{}
func (c *MyConfig) Init(appName string) error { /* ... */ }
func (c *MyConfig) GetConfig(key string) utypes.Object { /* ... */ }
func (c *MyConfig) SetConfig(key string, value any) error { /* ... */ }

// 2. 注册实现
func init() {
    ipakku.PakkuConf.RegisterPakkuModuleImplement(
        new(MyConfig),
        "IConfig",  // 接口名
        "myconfig", // 实现名称
    )
}

// 3. 在启动时指定使用自己的实现
builder := pakku.NewApplication("my-app")
builder.PakkuModules().EnableAppConfig()
app := builder.Application()
app.Params().SetParam("pakku.module.implement.IConfig", "myconfig")
app = builder.BootStart()
```

### 5. HTTP 服务完整示例

```go
package main

import (
    "net/http"
    "github.com/wup364/pakku"
    "github.com/wup364/pakku/ipakku"
    "github.com/wup364/pakku/pkg/logs"
)

// 定义控制器
type UserController struct{}

func (c *UserController) AsController() ipakku.ControllerConfig {
    return ipakku.ControllerConfig{
        RequestMapping: "/api/v1/user",
        RouterConfig: ipakku.RouterConfig{
            ToLowerCase: true,
            HandlerFunc: [][]any{
                {http.MethodGet, "/list", c.List},
                {http.MethodGet, "/{id}", c.Get},
                {http.MethodPost, "/create", c.Create},
            },
        },
    }
}

func (c *UserController) List(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("User List"))
}

func (c *UserController) Get(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Get User"))
}

func (c *UserController) Create(w http.ResponseWriter, r *http.Request) {
    w.Write([]byte("Create User"))
}

func main() {
    builder := pakku.NewApplication("user-service")
    builder.PakkuModules().EnableAppConfig().EnableAppService()
    builder.PakkuConfigure().SetLoggerLevel(logs.LOG_LEVEL_DEBUG)
    app := builder.BootStart()

    service := app.PakkuModules().GetAppService()

    // 注册控制器
    service.AsController(new(UserController))

    // 启动 HTTPS 服务
    service.StartHTTP(ipakku.HTTPServiceConfig{
        ListenAddr: ":8080",
        CertFile:   "cert.pem",
        KeyFile:    "key.pem",
    })
}
```

### 6. 静态页面模块 (EnableAppStaticPage)

启用方式:

```go
builder.PakkuModules().EnableAppService().EnableAppStaticPage()
```

> `EnableAppStaticPage` 依赖 `AppService` 模块，会自动从 `.conf/pakku-static-pages.json` 读取配置并注册路由。

**配置文件格式** (`.conf/pakku-static-pages.json`):

```json
{
  "enableCORS": true,
  "redirect": {
    "path": "/old",
    "target": "/new",
    "status": 301
  },
  "staticFiles": [
    { "path": "/favicon.ico", "filePath": "./static/favicon.ico" }
  ],
  "staticDirectory": {
    "path": "/",
    "directory": "./static"
  },
  "allowedMethods": ["GET", "HEAD"],
  "allowedHeaders": ["Content-Type", "Authorization"],
  "allowedOrigins": ["http://localhost:3000"]
}
```

| 字段              | 类型   | 说明                                                     |
| ----------------- | ------ | -------------------------------------------------------- |
| `enableCORS`      | bool   | 是否启用跨域预检 (OPTIONS 请求处理)                      |
| `redirect`        | object | 路径重定向: `path`→`target`，状态码 `status`             |
| `staticFiles`     | array  | 单独静态文件映射: `path`(URL路径) → `filePath`(磁盘路径) |
| `staticDirectory` | object | 静态目录: `path`(URL前缀) → `directory`(磁盘目录)        |
| `allowedMethods`  | array  | 允许的 HTTP 方法 (空则不限制)                            |
| `allowedHeaders`  | array  | CORS 允许的请求头 (空则透传)                             |
| `allowedOrigins`  | array  | CORS 允许的源 (空则 `*`)                                 |

**完整示例**:

```go
func main() {
    builder := pakku.NewApplication("my-frontend")
    // 先启用 AppService, 再启用 AppStaticPage
    builder.PakkuModules().EnableAppService().EnableAppStaticPage()
    builder.PakkuConfigure().SetLoggerLevel(logs.LOG_LEVEL_DEBUG)
    app := builder.BootStart()

    service := app.PakkuModules().GetAppService()

    // 也可以手动注册 API 路由 (与静态页面并存)
    service.Get("/api/health", func(rw http.ResponseWriter, r *http.Request) {
        rw.Write([]byte(`{"status":"ok"}`))
    })

    service.StartHTTP(ipakku.HTTPServiceConfig{
        ListenAddr: ":8080",
    })
}
```

> **注意**: 如果 `.conf/pakku-static-pages.json` 不存在，模块会静默跳过（不注册任何路由）。
> 如果只需要简单注册一个静态目录，也可以直接调用 `service.SetStaticDIR("/", "./static", nil)`。

### 7. RPC 服务示例

```go
type MathService struct{}

func (m *MathService) Add(args struct{ A, B int }, reply *int) error {
    *reply = args.A + args.B
    return nil
}

func main() {
    builder := pakku.NewApplication("rpc-service")
    builder.PakkuModules().EnableAppService()
    app := builder.BootStart()

    service := app.PakkuModules().GetAppService()
    service.RegisteRPC(new(MathService))

    service.StartRPC(ipakku.RPCServiceConfig{
        Network:    "tcp",
        ListenAddr: ":8081",
    })
}
```

### 8. SQL 工具 (sqlutil)

`pkg/sqlutil` 提供泛型条件查询构建器，支持链式条件、排序、分页，自动适配不同数据库的分页语法。

**核心 API**:

| 函数/类型                                        | 说明                       |
| ------------------------------------------------ | -------------------------- |
| `NewQueryConditionBuilder()`                     | 创建条件构建器（链式 API） |
| `NewSqlQuerier[T](baseSql, cond)`                | 创建泛型查询器             |
| `NewPageNumberPagination(pageSize, pn)`          | 页码分页 (page 从 1 开始)  |
| `NewLimitOffsetPagination(limit, offset)`        | 偏移分页                   |
| `BuildPaginationSql(sql, driver, limit, offset)` | 手动拼接分页 SQL           |

**条件构建器 API**:

```go
conditions := sqlutil.NewQueryConditionBuilder().
    AndGroup().
    Equals("status", "active").       // WHERE status = ?
    Contains("name", "foo").          // AND name LIKE '%foo%'
    Between("age", 18, 65).           // AND age BETWEEN ? AND ?
    In("dept_id", []any{1, 2, 3}).    // AND dept_id IN (?, ?, ?)
    OrGroup().
    Equals("vip", true).              // OR vip = ?
    OrderByDesc("create_time").       // ORDER BY create_time DESC
    SetPageNumberPagination(20, 1).   // 第 1 页, 每页 20 条
    Build()
```

支持的运算符: `Equals`, `Neq`, `Contains`, `StartsWith`, `EndsWith`, `Like`, `GreaterThan`, `LessThan`, `GreaterThanEqual`, `LessThanEqual`, `In`, `NotIn`, `Between`, `IsNull`, `IsNotNull`

**完整使用示例** (以 SQLite + `database/sql` 为例):

```go
package main

import (
    "database/sql"
    "fmt"

    _ "github.com/mattn/go-sqlite3"
    "github.com/wup364/pakku/pkg/sqlutil"
    "github.com/wup364/pakku/pkg/sqlutil/sqlexecutor"
)

type User struct {
    ID         int
    Name       string
    Status     string
    DeptID     int
    CreateTime string
}

func main() {
    db, _ := sql.Open("sqlite3", "./test.db")
    defer db.Close()

    // 1. 创建 SQL 执行器 (包装 *sql.DB)
    provider := sqlexecutor.NewSimpleSqlExecutorProvider("sqlite3", db)
    executor := provider.GetSqlExecutor()

    // 2. 构建查询条件
    conditions := sqlutil.NewQueryConditionBuilder().
        AndGroup().
        Equals("status", "active").
        Contains("name", "张").
        OrderByDesc("create_time").
        SetPageNumberPagination(20, 1).
        Build()

    // 3. 创建查询器
    querier := sqlutil.NewSqlQuerier[User](
        "SELECT id, name, status, dept_id, create_time FROM users",
        conditions,
    )

    // 4. 查询列表 (自动拼接 WHERE + ORDER BY + LIMIT/OFFSET)
    users, err := querier.QueryList(executor, func(scan sqlutil.Scan) (u User, err error) {
        return u, scan(&u.ID, &u.Name, &u.Status, &u.DeptID, &u.CreateTime)
    })
    if err != nil {
        panic(err)
    }
    for _, u := range users {
        fmt.Printf("User: %d - %s (%s)\n", u.ID, u.Name, u.Status)
    }

    // 5. 查询第一行
    first, _ := querier.QueryFirstRow(executor, func(scan sqlutil.Scan) (u User, err error) {
        return u, scan(&u.ID, &u.Name, &u.Status, &u.DeptID, &u.CreateTime)
    })
    if first != nil {
        fmt.Printf("First: %s\n", first.Name)
    }

    // 6. 查询单个值 (第一行第一列)
    countQ := sqlutil.NewSqlQuerier[int]("SELECT COUNT(*) FROM users", conditions)
    total, _ := countQ.QueryFirstOne(executor)
    fmt.Printf("Total: %d\n", total)
}
```

**事务执行器**:

```go
// 开启事务
txExec, err := provider.GetSqlTxExecutor()
if err != nil {
    panic(err)
}
defer txExec.RollbackIfNotCommitted()

// 批量插入
txExec.ExecWithBatch(
    "INSERT INTO users (name, status) VALUES (?, ?)",
    []any{
        []any{"Alice", "active"},
        []any{"Bob", "active"},
        []any{"Charlie", "inactive"},
    },
)

// 提交
txExec.Commit()
```

**分页说明**:

- `SetPageNumberPagination(pageSize, pageNumber)` — 页码从 **1** 开始，自动计算 offset
- `SetLimitOffsetPagination(limit, offset)` — 直接指定 limit 和 offset
- `BuildPaginationSql(sql, driverName, limit, offset)` — 根据驱动名自动适配分页语法

> **提示**: `driverName` 用于选择正确的分页 SQL 语法。SQLite/PostgreSQL 使用 `LIMIT ? OFFSET ?`，MySQL 使用 `LIMIT ?, ?`。

## 项目结构

```
pakku/
├── pakku/                      # 主入口包
│   ├── pakkuboot.go           # 应用引导和构建器
│   └── pakkuboot_example_test.go  # 示例代码
├── ipakku/                     # 核心接口定义
│   ├── appboot.go             # 引导接口
│   ├── appconfig.go           # 配置接口
│   ├── appcache.go            # 缓存接口
│   ├── appevent.go            # 事件接口
│   ├── appservice.go          # 服务接口
│   ├── loader.go              # 加载器接口
│   └── override.go            # 接口重写机制
├── internal/                   # 内部实现
│   ├── mloader/               # 模块加载器
│   └── modules/               # 内置模块实现
│       ├── appconfig/         # 配置模块
│       ├── appcache/          # 缓存模块
│       ├── appevent/          # 事件模块
│       ├── appservice/        # 服务模块
│       └── appstaticpage/     # 静态页面模块
└── pkg/                        # 工具包
    ├── logs/                  # 日志
    ├── strutil/               # 字符串工具
    ├── utypes/                # 通用类型
    ├── sqlutil/               # SQL 工具
    ├── fileutil/              # 文件工具
    └── serviceutil/           # 服务工具
```

## 特殊标签参考

| TAG           | 所属模块            | 作用域          | 格式                     | 描述                                             |
| ------------- | ------------------- | --------------- | ------------------------ | ------------------------------------------------ |
| `@autowired`  | Loader(加载器)      | struct 成员字段 | `@autowired:"模块名"`    | 通过指定该标签，可实现依赖对象自动注入           |
| `@autoConfig` | AppConfig(配置模块) | struct 成员字段 | `@autoConfig:"配置路径"` | 标注当前字段是个配置 struct, 可选'配置路径'参数  |
| `@value`      | AppConfig(配置模块) | struct 成员字段 | `@value:"配置路径"`      | 通过'配置路径'查找并自动赋值对应字段，可选默认值 |

## 开发建议

1. **模块设计**: 将功能拆分为独立的模块，每个模块职责单一
2. **依赖管理**: 使用 `@autowired` 标签声明依赖，让框架自动处理依赖顺序
3. **配置管理**: 使用 `@autoConfig` 和 `@value` 标签管理配置，避免硬编码
4. **版本控制**: 为模块设置版本号，利用升级机制处理数据迁移
5. **日志记录**: 合理使用日志级别，生产环境建议设置为 INFO 或 ERROR