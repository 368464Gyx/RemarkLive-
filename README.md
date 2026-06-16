# RemarkLive - 点评生活平台

一个基于 Vue 3 + Go (Gin) + MySQL 的全栈点评社交平台。用户可以发布对**人物**、**物品**、**事件**的点评，其他用户可以进行点赞和评论互动。

---

## 项目结构

```
RemarkLive/
├── backend/                        # Go 后端
│   ├── main.go                     # 入口：数据库连接、路由注册、CORS、启动服务
│   ├── images/                     # 图片存储
│   │   ├── default.png             # 默认图片
│   │   ├── headerfile/             # 用户头像
│   │   └── project/                # 项目图片
│   └── server/
│       ├── user/user.go            # 用户：注册、登录、昵称修改、头像上传
│       ├── JWT/jwt.go              # JWT 认证中间件
│       ├── JWT/model.go            # JWT 密钥与结构体定义
│       ├── project/project.go      # 项目（点评）CRUD + 点赞计数
│       ├── remark/comment.go       # 评论模块
│       ├── upvote/upvote.go        # 点赞/取消点赞
│       ├── leaveword/leaveword.go  # 个性留言
│       ├── search/search.go        # 关键词搜索（2字符切分 + LIKE 查询）
│       ├── search/model.go         # 搜索数据模型
│       ├── image/image.go          # 图片服务（头像显示、图片上传）
│       └── Tools/tools.go          # 热度排行、计数统计工具
├── database/
│   └── remarklive.sql              # 数据库建表与测试数据
├── web/
│   └── RemarkLive/                 # Vue 3 前端
│       ├── index.html              # HTML 入口
│       ├── package.json            # 依赖配置
│       ├── vite.config.js          # Vite 配置
│       └── src/
│           ├── main.js             # Vue 应用入口
│           ├── App.vue             # 根组件（导航栏 + 路由视图）
│           ├── Login.vue           # 登录/注册页面
│           ├── Home.vue            # 个人中心页面
│           ├── projects.vue        # 项目详情页面
│           ├── Search.vue          # 搜索结果页面
│           ├── router/index.js     # 路由配置
│           ├── assets/             # 静态资源
│           └── components/
│               ├── TopNav.vue              # 顶部导航栏（响应式）
│               ├── HomePage.vue            # 首页（轮播图）
│               ├── LobbyPage.vue           # 点评大厅
│               ├── HotPage.vue             # 热点排行
│               ├── publishPage.vue         # 发布点评
│               ├── login.vue               # 登录组件
│               ├── register.vue            # 注册组件
│               ├── HomePage/slideshow.vue  # 首页轮播组件
│               ├── Lobby/nav.vue           # 大厅分类导航
│               ├── Lobby/thing.vue         # 事件列表
│               ├── Lobby/human.vue         # 人物列表
│               ├── Lobby/objects.vue       # 物品列表
│               ├── HotList/Allhot.vue      # 总榜热度排行
│               ├── HotList/Thinglist.vue   # 事件热度排行
│               ├── HotList/Humanlist.vue   # 人物热度排行
│               ├── HotList/Objectlist.vue  # 物品热度排行
│               ├── HomeFile/AccountHome.vue # 账户信息
│               ├── HomeFile/CommentHome.vue # 我的评论
│               ├── HomeFile/IssueHome.vue   # 我的发布
│               ├── Project/IssueRemark.vue  # 发表评论弹窗
│               └── Project/RemarkInProject.vue # 评论列表
├── go.mod                          # Go 模块依赖
└── go.sum                          # Go 依赖锁定
```

---

## 技术栈

| 层级 | 技术 |
|------|------|
| **前端** | Vue 3 (Composition API), Vue Router 5, Vite 8 |
| **后端** | Go 1.25, Gin Web Framework |
| **数据库** | MySQL 9.4 |
| **认证** | JWT (golang-jwt/jwt/v5) |
| **图片存储** | 本地文件系统 |

---

## 数据库设计

数据库名: `remarklive`

### user（用户表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT (PK, AUTO_INCREMENT) | 主键 |
| nick | VARCHAR(255) | 昵称 |
| account | VARCHAR(255) | 账号 |
| password | VARCHAR(255) | 密码 |

### remarkproject（点评项目表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT (PK, AUTO_INCREMENT) | 主键 |
| title | VARCHAR(255) | 标题 |
| description | VARCHAR(2000) | 描述 |
| type | VARCHAR(255) | 类型: `human` / `objects` / `thing` |
| account | VARCHAR(255) | 发布者账号 |
| date | DATE | 发布日期 |
| pid | VARCHAR(255) | 唯一标识（时间戳） |
| praise | INT | 点赞数 |
| remark | INT | 评论数 |

### comment（评论表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT (PK, AUTO_INCREMENT) | 主键 |
| account | VARCHAR(255) | 评论者账号 |
| content | VARCHAR(255) | 评论内容 |
| uid | VARCHAR(255) | 关联项目 pid |

### praise（点赞表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT (PK, AUTO_INCREMENT) | 主键 |
| account | VARCHAR(255) | 点赞者账号 |
| pid | VARCHAR(255) | 关联项目 pid |

### leaveword（留言表）
| 字段 | 类型 | 说明 |
|------|------|------|
| id | INT (PK, AUTO_INCREMENT) | 主键 |
| account | VARCHAR(255) | 用户账号 |
| leaveword | VARCHAR(500) | 个性留言 |

---

## API 接口

### 用户模块
| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/user/add` | 无 | 注册 |
| POST | `/api/user/login` | 无 | 登录（返回 JWT Token） |
| POST | `/api/user/getnickbyaccount` | 无 | 根据账号查昵称 |
| POST | `/api/user/upnick` | JWT | 修改昵称 |
| POST | `/api/user/upheaderfile` | JWT | 修改头像 |

### 项目模块
| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/projects/show` | 无 | 按类型查询项目列表 |
| POST | `/api/projects/showOne` | 无 | 查询单个项目详情 |
| POST | `/api/projects/add` | JWT | 发布新项目 |
| POST | `/api/projects/alter` | JWT | 修改项目 |
| POST | `/api/projects/delete` | JWT | 删除项目 |
| POST | `/api/projects/queryprivate` | 无 | 查询个人发布 |
| POST | `/api/projects/praise/add` | JWT | 项目点赞数+1 |
| POST | `/api/projects/praise/subtract` | JWT | 项目点赞数-1 |
| GET | `/api/projects/show/title` | 无 | 根据pid查询项目标题 |

### 评论模块
| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/comment/add` | 无 | 添加评论 |
| POST | `/api/comment/showbyuid` | 无 | 按项目查所有评论 |
| POST | `/api/comment/count` | 无 | 评论数量 |
| POST | `/api/comment/querybyaccount` | 无 | 按用户查评论 |

### 点赞模块
| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/upvote/add` | JWT | 点赞 |
| POST | `/api/upvote/subtract` | JWT | 取消点赞 |
| POST | `/api/upvote/judge` | 无 | 判断是否已点赞 |
| POST | `/api/upvote/count` | 无 | 点赞数量 |

### 搜索与热度
| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/api/search` | 无 | 关键词搜索 |
| POST | `/api/tools/hotlist/all` | 无 | 综合热度排行（全部） |
| POST | `/api/tools/hotlist/type` | 无 | 分类热度排行 |

### 图片服务
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/image/header/show` | 显示用户头像 |
| POST | `/api/image/projects/add` | 上传项目图片 |
| GET | `/api/tools/image/find` | 按文件名查找图片 |

### 其他工具
| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/tools/query/count/comment` | 用户评论数 |
| GET | `/api/tools/query/count/upvote` | 用户点赞数 |
| GET | `/api/tools/query/count/commented` | 用户被评论数 |
| GET | `/api/tools/query/count/upvoted` | 用户被赞数 |
| POST | `/api/tools/query/project/maxtype` | 各类别最高热度项目 |
| POST | `/api/leaveword/update` | 更新个性留言 |
| POST | `/api/leaveword/query` | 查询个性留言 |

---

## 前端路由

| 路径 | 页面 | 认证 | 说明 |
|------|------|------|------|
| `/login` | Login.vue | 无 | 登录/注册切换 |
| `/` | HomePage.vue | 无 | 首页（轮播展示热点） |
| `/lobby` | LobbyPage.vue | 无 | 点评大厅（分类浏览） |
| `/hot` | HotPage.vue | 无 | 热点排行（总榜 + 分类榜） |
| `/publish` | publishPage.vue | 需登录 | 发布新点评 |
| `/myhome` | Home.vue | 需登录 | 个人中心 |
| `/project` | projects.vue | 无 | 项目详情 |
| `/search` | Search.vue | 需登录 | 搜索结果 |

---

## 热度算法

```
热度 = 点赞数 × 0.4 + 评论数 × 0.6
```

按热度降序排列，支持全量和按类型（human / objects / thing）筛选。

---

## 快速启动

### 环境要求
- Go ≥ 1.25
- Node.js ≥ 18
- MySQL ≥ 8.0

### 1. 数据库准备
```bash
# 导入数据库
mysql -u root -p < database/remarklive.sql
```

### 2. 启动后端
```bash
cd backend
go run main.go
# 服务运行在 http://localhost:8080
```

### 3. 启动前端
```bash
cd web/RemarkLive
npm install
npm run dev
# Vite 开发服务器自动打开
```

### 4. 访问
打开浏览器访问 Vite 输出的地址（默认 `http://localhost:5173`）

### 测试账号
| 昵称 | 账号 | 密码 |
|------|------|------|
| 希伯利特·昂热 | 241001 | 123456 |
| 饭桶 | ft0001 | 123456 |
| xxx | cjj0000 | 123456 |
| zve-10 | zve6666 | 123456 |

---

## 配置说明

- **MySQL 连接**: `root:123456@tcp(127.0.0.1:3306)/remarklive`（在 `backend/main.go` 中修改）
- **JWT 密钥**: `CJJ_BackTime`（在 `backend/server/JWT/model.go` 中修改）
- **服务端口**: `:8080`（在 `backend/main.go` 中修改）
- **图片存储**: `backend/images/` 目录
- **前端 API 地址**: `http://localhost:8080`（各 Vue 组件中硬编码）

---

## 特性

- 响应式设计：PC 端菜单导航 + 手机端侧滑抽屉
- 图片上传：支持 JPG/PNG/GIF/WebP，限制 5MB（项目图 10MB）
- JWT 认证：登录后 token 存入 localStorage，24 小时过期
- 热度排行：综合各分类热点，金银铜奖牌展示
- 首页轮播：自动展示各类别最热项目
- 搜索功能：按关键词对标题、描述、类型进行模糊匹配
"# RemarkLive-" 
