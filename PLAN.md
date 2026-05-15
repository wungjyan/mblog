# MBlog - 轻量图文发布系统开发计划

## 一、项目概述

类似微信朋友圈的轻量图文发布系统。**单用户（管理员）模式**：管理员发布和管理所有图文动态；访客可浏览信息流，通过填写邮箱+昵称即可发表评论和回复，无需注册。

**设计决策：**
- 无 users 表，管理员凭据通过 .env 配置
- 评论采用「邮箱即身份」：相同邮箱视为同一用户，昵称允许变更
- 不验证邮箱真实性（个人项目，冒用风险可接受）

## 二、可行性分析

### 2.1 技术栈评估

| 层面 | 方案 | 可行性 |
|------|------|--------|
| 语言 | Go 1.26 | 成熟稳定，高并发性能优秀，适合轻量服务 |
| Web 框架 | Gin | Go 生态最流行的 HTTP 框架，路由/中间件/绑定完善 |
| 数据库 | Neon PostgreSQL | Serverless，按需计费，连接池支持，免费额度足够个人项目 |
| 数据库驱动 | pgx/v5 | 已接入，纯 Go 实现，性能优于 database/sql |
| 配置管理 | godotenv | 已接入，开发阶段足够，生产环境可切环境变量 |
| 图片存储 | 本地文件系统 / 对象存储 | MVP 阶段用本地存储，后期可迁移至 OSS/COS |

### 2.2 结论

**完全可行。** 当前已具备数据库连接能力，剩余工作是搭建 Web 层和业务层。Go 生态成熟，所需依赖均有高质量开源方案。

### 2.3 需要引入的依赖

| 包 | 用途 |
|----|------|
| `github.com/gin-gonic/gin` | HTTP 框架 |
| `github.com/jackc/pgx/v5/pgxpool` | 数据库连接池（替换当前单连接模式） |
| `github.com/gin-contrib/cors` | 跨域处理（前后端分离场景） |

> 暂不引入 ORM，使用原生 SQL + pgx，保持轻量和可控性。

## 三、项目目录结构

```
mblog/
├── .env                     # 环境变量（不入版本控制）
├── .gitignore
├── go.mod
├── go.sum
├── PLAN.md
│
├── cmd/                     # 可执行入口
│   └── server/
│       └── main.go          # 后端启动入口
│
├── server/                  # 后端代码
│   ├── config/              # 配置层
│   ├── db/                  # 数据库层
│   ├── model/               # 数据模型层
│   ├── repo/                # 数据访问层（DAO）
│   ├── handler/             # HTTP 处理层
│   ├── middleware/          # 中间件
│   └── router/              # 路由注册
│
├── web/                     # 前端代码（后续）
└── uploads/                 # 本地图片存储目录
```

## 四、数据库设计（预览）

> 仅规划表结构，建表 SQL 在实现阶段编写。单用户系统，无需 users 表，管理员凭据通过 .env 配置。

### posts 表
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 动态 ID |
| content | TEXT | 文字内容 |
| images | TEXT[] | 图片路径数组 |
| created_at | TIMESTAMPTZ | 发布时间 |
| updated_at | TIMESTAMPTZ | 更新时间 |

### comments 表
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 评论 ID |
| post_id | BIGINT FK | 所属动态 |
| parent_id | BIGINT FK NULL | 父评论 ID（NULL 为一级评论，非 NULL 为回复） |
| nickname | VARCHAR(50) | 评论者昵称（必填） |
| email | VARCHAR(100) | 评论者邮箱（必填，不公开显示） |
| content | TEXT | 评论内容 |
| created_at | TIMESTAMPTZ | 评论时间 |

### users 表
| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGSERIAL PK | 用户 ID |
| username | VARCHAR(50) UNIQUE | 用户名 |
| password_hash | VARCHAR(255) | bcrypt 密码哈希 |
| role | VARCHAR(20) NOT NULL DEFAULT 'user' | 角色（admin / user） |
| created_at | TIMESTAMPTZ | 创建时间 |

> 初始化时从 .env 中的 ADMIN_USER / ADMIN_PASS 自动创建管理员，后续通过接口修改密码。

## 五、分阶段开发计划

### Phase 1 - 基础设施搭建（当前阶段）

**目标：** 项目骨架成型，数据库操作封装完毕，能跑起来。

- [ ] 初始化 git 仓库，配置 .gitignore
- [ ] 创建目录结构
- [ ] 封装 `config` 包：加载 .env，暴露结构化配置（含管理员账号密码）
- [ ] 封装 `db` 包：pgxpool 连接池初始化，暴露全局 Pool
- [ ] 编写 `db/migrate.go`：建表 SQL（posts、comments）
- [ ] 搭建 Gin 服务骨架（main.go 启动 HTTP 服务）
- [ ] 编写路由框架（router/router.go）
- [ ] 验证：启动服务，访问健康检查接口返回 200

### Phase 2 - 管理员认证

- [x] users 表（role 字段区分管理员）
- [x] 启动时从 .env 自动创建初始管理员（bcrypt 哈希存储）
- [x] 管理员登录接口（从数据库校验，签发 JWT）
- [x] 管理员认证中间件（保护管理端路由）
- [x] 修改密码接口（PUT /admin/auth/password）

### Phase 3 - 动态模块

- [ ] 发布图文动态（文字 + 图片上传）【管理员】
- [ ] 查询信息流（分页，按时间倒序）【公开】
- [ ] 查询单条动态详情【公开】
- [ ] 删除动态【管理员】

### Phase 4 - 评论模块

- [ ] 发表评论（填写昵称+邮箱+内容，支持一级评论）【公开】
- [ ] 回复评论（填写昵称+邮箱+内容，支持多级回复）【公开】
- [ ] 查询评论列表（按动态分组，含回复树）【公开】
- [ ] 删除评论【管理员】

### Phase 5 - 完善与优化

- [ ] 点赞 / 取消点赞
- [ ] 图片上传优化（压缩、缩略图）
- [ ] 错误处理统一化
- [ ] 接口文档

## 六、数据库操作封装方案

采用 **Repository 模式**，每个模型对应一个 Repo 文件：

```
model/       → 定义结构体（数据模型）
repository/  → 定义接口 + pgx 实现（数据访问）
handler/     → 调用 repo 接口（业务逻辑）
```

核心原则：
- 使用 `pgxpool.Pool` 而非单连接，支持并发
- SQL 手写，不引入 ORM，保持可控
- Repo 层只负责 SQL 操作，不包含业务逻辑
- 统一错误处理，Repo 返回 error，Handler 层判断并响应

示例伪代码：
```go
// repository/post_repo.go
type PostRepository interface {
    Create(ctx context.Context, post *model.Post) error
    GetByID(ctx context.Context, id int64) (*model.Post, error)
    List(ctx context.Context, offset, limit int) ([]model.Post, error)
    Delete(ctx context.Context, id int64) error
}

type postRepo struct {
    pool *pgxpool.Pool
}

func NewPostRepo(pool *pgxpool.Pool) PostRepository {
    return &postRepo{pool: pool}
}

// repository/comment_repo.go
type CommentRepository interface {
    Create(ctx context.Context, comment *model.Comment) error
    ListByPostID(ctx context.Context, postID int64) ([]model.Comment, error)
    Delete(ctx context.Context, id int64) error
}
```

## 七、当前待执行项（Phase 1）

接下来将按顺序完成以下工作：

1. 初始化 git 仓库 + .gitignore
2. 创建目录结构（config/ db/ model/ repository/ handler/ middleware/ router/ uploads/）
3. 编写 config/config.go
4. 编写 db/db.go（连接池）
5. 编写 db/migrate.go（建表：posts、comments）
6. 改造 main.go（Gin 启动 + 初始化流程）
7. 编写 router/router.go（路由骨架）
8. 验证服务启动
