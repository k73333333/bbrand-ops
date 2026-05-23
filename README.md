# BBrand 体育品牌运营系统

一个专为体育品牌打造的全栈运营管理系统，以羽毛球品牌和私域运营为典型应用场景，提供完整的用户端、经销商端和管理端解决方案。

## 📋 项目概述

### 项目定位
本系统是一个针对体育品牌运营的专业管理平台，专注于私域用户运营和渠道管理。以羽毛球品牌运营为示例场景，帮助品牌方实现：

- **用户运营**：构建品牌私域流量池，精细化用户管理
- **渠道管理**：高效管理经销商网络，优化渠道布局
- **数据驱动**：全面的数据统计分析，助力业务决策

### 应用场景
- **羽毛球品牌**：球拍、球鞋、配件等产品的线上运营
- **私域运营**：会员体系、积分商城、活动营销
- **经销商管理**：渠道分销、库存管理、业绩考核

### 核心价值
- 统一管理后台，提升运营效率
- 多端覆盖，用户体验一致
- 数据可视化，决策有据可依

## 🛠 技术栈

### 后端
| 技术 | 版本 | 说明 |
|------|------|------|
| Go | 1.22+ | 编程语言 |
| GoFrame | v2 | 后端框架 |
| MySQL | 8.4.9 LTS | 数据库 |
| JWT | - | 身份认证 |

### 前端
| 技术 | 版本 | 说明 |
|------|------|------|
| Vue | 3.4+ | 前端框架 |
| TypeScript | 5.3+ | 类型安全 |
| Vite | 5.0+ | 构建工具 |
| Naive UI | 2.38+ | UI组件库 |
| Vue Router | 4.3+ | 路由管理 |

## 📁 项目结构

```
bbrand-ops/
├── backend/                    # GoFrame 后端服务
│   ├── api/                    # API 控制层
│   │   ├── auth/               # 认证模块
│   │   ├── user/               # 用户管理
│   │   ├── role/               # 角色管理
│   │   ├── menu/               # 菜单管理
│   │   ├── stats/              # 数据统计
│   │   └── log/                # 行为日志
│   ├── service/                # 业务服务层
│   ├── middleware/             # 中间件
│   ├── router/                 # 路由配置
│   ├── config/                 # 配置文件
│   └── sql/                    # 数据库脚本
├── frontend/                   # Vue 前端应用（Monorepo）
│   ├── packages/
│   │   ├── admin/              # 管理端应用
│   │   ├── user-pc/            # 用户端PC应用
│   │   ├── user-h5/            # 用户端H5应用
│   │   ├── dealer/             # 经销商端应用
│   │   └── shared/             # 共享组件库
│   └── pnpm-workspace.yaml     # 工作区配置
└── my.ini                      # MySQL 配置
```

## ✨ 功能模块

### 1. 用户认证模块
- [x] 用户登录
- [x] 用户注册
- [x] 密码重置（预留接口）
- [x] Token刷新

### 2. 用户管理模块
- [x] 用户列表查询
- [x] 用户详情查看
- [x] 用户创建/编辑
- [x] 用户删除
- [x] 角色分配

### 3. 角色权限模块
- [x] 角色列表
- [x] 角色创建/编辑
- [x] 角色删除

### 4. 菜单管理模块
- [x] 菜单树形结构
- [x] 菜单CRUD操作
- [x] 权限控制

### 5. 数据运营模块
- [x] 数据概览统计
- [x] 用户增长统计
- [x] 访问统计

## 🚀 快速开始

### 环境要求
- Go 1.22+
- Node.js 18+
- pnpm 8+
- MySQL 8.4+

### 一键启动（推荐）

项目提供了 PowerShell 启动脚本，可自动完成数据库初始化和服务启动：

```powershell
# 以管理员身份打开 PowerShell
cd E:\amy\bbrand-ops

# 运行启动脚本
.\start.ps1
```

**脚本功能：**
- ✅ 自动检查 MySQL 安装
- ✅ 停止占用端口的进程
- ✅ 创建并初始化数据库
- ✅ 更新配置文件
- ✅ 启动后端服务
- ✅ 启动前端管理端

### 手动启动

#### 数据库配置

1. 确保 MySQL 服务已启动
2. 配置数据库连接（修改 `backend/config/config.yaml`）：
   ```yaml
   database:
     default:
       link: "mysql:root:你的密码@tcp(127.0.0.1:3306)/bbrand?charset=utf8mb4&parseTime=True&loc=Local"
   ```
3. 初始化数据库：
   ```bash
   mysql -u root -p < backend/sql/init.sql
   ```

#### 启动后端服务

```bash
cd backend
go run main.go
```

服务将在 `http://localhost:32767` 启动。

#### 启动前端应用

```bash
# 安装依赖（首次运行）
cd frontend
pnpm install

# 启动管理端（推荐）
pnpm run dev:admin

# 启动用户端PC
pnpm run dev:user-pc

# 启动用户端H5
pnpm run dev:user-h5

# 启动经销商端
pnpm run dev:dealer
```

### 访问地址

| 服务 | 地址 |
|------|------|
| 后端 API | `http://localhost:32767/` |
| 管理端 | `http://localhost:5173/` |
| 用户端PC | `http://localhost:5174/` |
| 用户端H5 | `http://localhost:5175/` |
| 经销商端 | `http://localhost:5176/` |

### 默认账号

| 账号 | 密码 | 说明 |
|------|------|------|
| admin | admin | 管理员账号 |

## 🔌 API 接口

### 认证接口
| 接口 | 方法 | 路径 |
|------|------|------|
| 登录 | POST | `/api/auth/login` |
| 注册 | POST | `/api/auth/register` |
| 退出 | POST | `/api/auth/logout` |
| 刷新Token | POST | `/api/auth/refresh` |

### 用户管理接口
| 接口 | 方法 | 路径 |
|------|------|------|
| 用户列表 | GET | `/api/admin/user/list` |
| 用户详情 | GET | `/api/admin/user/info/:id` |
| 创建用户 | POST | `/api/admin/user/create` |
| 更新用户 | PUT | `/api/admin/user/update/:id` |
| 删除用户 | DELETE | `/api/admin/user/delete/:id` |
| 分配角色 | POST | `/api/admin/user/role/:userId` |

### 角色管理接口
| 接口 | 方法 | 路径 |
|------|------|------|
| 角色列表 | GET | `/api/admin/role/list` |
| 角色详情 | GET | `/api/admin/role/info/:id` |
| 创建角色 | POST | `/api/admin/role/create` |
| 更新角色 | PUT | `/api/admin/role/update/:id` |
| 删除角色 | DELETE | `/api/admin/role/delete/:id` |

### 菜单管理接口
| 接口 | 方法 | 路径 |
|------|------|------|
| 菜单树 | GET | `/api/admin/menu/tree` |
| 菜单列表 | GET | `/api/admin/menu/list` |
| 菜单详情 | GET | `/api/admin/menu/info/:id` |
| 创建菜单 | POST | `/api/admin/menu/create` |
| 更新菜单 | PUT | `/api/admin/menu/update/:id` |
| 删除菜单 | DELETE | `/api/admin/menu/delete/:id` |

### 统计接口
| 接口 | 方法 | 路径 |
|------|------|------|
| 概览统计 | GET | `/api/admin/stats/overview` |
| 用户统计 | GET | `/api/admin/stats/user` |
| 访问统计 | GET | `/api/admin/stats/access` |

## 📝 开发规范

### 代码规范
- 使用 ES6 Class 语法进行模块化组织
- 统一采用 Promise/async/await 进行异步处理
- 所有 Promise 调用必须追加 `.catch()` 方法进行异常捕获
- 避免硬编码敏感信息（如密码、密钥等）

### 安全规范
- 遵循 SonarQube 和奇安信安全扫描要求
- 防止常见漏洞（如 XSS、SQL注入等）
- 密码使用 MD5 加密存储

## 📧 联系我

如有功能需求或问题反馈，欢迎联系我！

**联系方式**：请通过项目 Issues 或邮件联系([邮箱:k73333333@qq.com](mailto:k73333333@qq.com))。

---

