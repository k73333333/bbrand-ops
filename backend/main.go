package main

import (
	"bbrand-backend/router"
	"context"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func main() {
	// 初始化数据库（自动创建数据库和表结构）
	initDatabase()

	s := g.Server()

	// 注册路由
	router.Register(s)

	// 手动生成 OpenAPI 文档
	s.BindHandler("/api.json", func(r *ghttp.Request) {
		openapi := generateOpenApi()
		r.Response.WriteJson(openapi)
	})

	// 注册 Swagger UI 路由
	s.BindHandler("/swagger", func(r *ghttp.Request) {
		r.Response.Write(`
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <title>API 文档</title>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@4.18.3/swagger-ui-bundle.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@4.18.3/swagger-ui-standalone-preset.js"></script>
    <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@4.18.3/swagger-ui.css">
</head>
<body>
    <div id="swagger-ui"></div>
    <script>
        const ui = SwaggerUIBundle({
            url: "/api.json",
            dom_id: '#swagger-ui',
            deepLinking: true,
            presets: [
                SwaggerUIBundle.presets.apis,
                SwaggerUIStandalonePreset
            ],
            plugins: [
                SwaggerUIBundle.plugins.DownloadUrl
            ],
            layout: "StandaloneLayout"
        });
    </script>
</body>
</html>
		`)
	})

	s.SetPort(32767)
	s.Run()
}

func initDatabase() {
	ctx := context.Background()
	g.Log().Info(ctx, "Initializing database...")

	// 创建数据库
	_, err := g.DB().Exec(ctx, "CREATE DATABASE IF NOT EXISTS bbrand DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci")
	if err != nil {
		g.Log().Error(ctx, "Failed to create database:", err)
		return
	}

	// 切换到新数据库
	_, err = g.DB().Exec(ctx, "USE bbrand")
	if err != nil {
		g.Log().Error(ctx, "Failed to use database:", err)
		return
	}

	// 创建表结构
	createTables(ctx)
	g.Log().Info(ctx, "Database initialized successfully")
}

func createTables(ctx context.Context) {
	// 角色表
	g.DB().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS role (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(50) NOT NULL,
			description VARCHAR(255),
			status INT DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)

	// 用户表
	g.DB().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS user (
			id INT AUTO_INCREMENT PRIMARY KEY,
			username VARCHAR(50) NOT NULL UNIQUE,
			password VARCHAR(100) NOT NULL,
			email VARCHAR(100),
			phone VARCHAR(20),
			role_id INT DEFAULT 1,
			status INT DEFAULT 1,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)

	// 菜单表
	g.DB().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS menu (
			id INT AUTO_INCREMENT PRIMARY KEY,
			parent_id INT DEFAULT 0,
			name VARCHAR(50) NOT NULL,
			path VARCHAR(255),
			component VARCHAR(255),
			icon VARCHAR(50),
			sort INT DEFAULT 0,
			status INT DEFAULT 1,
			is_menu INT DEFAULT 1,
			permission VARCHAR(100),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
		)
	`)

	// 初始化默认角色
	g.DB().Exec(ctx, "INSERT IGNORE INTO role (id, name, description) VALUES (1, 'admin', '管理员')")
	g.DB().Exec(ctx, "INSERT IGNORE INTO role (id, name, description) VALUES (2, 'dealer', '经销商')")

	// 初始化默认管理员账号（admin/admin）
	g.DB().Exec(ctx, "INSERT IGNORE INTO user (id, username, password, role_id) VALUES (1, 'admin', '21232f297a57a5a743894a0e4a801fc3', 1)")
	// 初始化默认经销商账号（dealer/dealer）
	g.DB().Exec(ctx, "INSERT IGNORE INTO user (id, username, password, role_id) VALUES (2, 'dealer', '96e79218965eb72c92a549dd5a330112', 2)")

	// 初始化菜单（路径需要与前端 admin/src/router/index.ts 中的路由配置一致）
	g.DB().Exec(ctx, `INSERT IGNORE INTO menu (id, parent_id, name, path, component, icon, sort, is_menu) VALUES 
		(1, 0, '仪表盘', '/dashboard', 'dashboard/index', 'Grid', 1, 1),
		(2, 0, '用户管理', '/user', '', 'People', 2, 1),
		(3, 2, '用户列表', '/user/list', 'user/index', '', 1, 1),
		(4, 2, '新增用户', '/user/add', 'user/form', '', 2, 1),
		(5, 2, '编辑用户', '/user/edit/:id', 'user/form', '', 3, 1),
		(6, 0, '角色管理', '/role', '', 'Shield', 3, 1),
		(7, 6, '角色列表', '/role/list', 'role/index', '', 1, 1),
		(8, 6, '新增角色', '/role/add', 'role/form', '', 2, 1),
		(9, 6, '编辑角色', '/role/edit/:id', 'role/form', '', 3, 1),
		(10, 0, '菜单管理', '/menu', '', 'Menu', 4, 1),
		(11, 10, '菜单列表', '/menu/list', 'menu/index', '', 1, 1),
		(12, 10, '新增菜单', '/menu/add', 'menu/form', '', 2, 1),
		(13, 10, '编辑菜单', '/menu/edit/:id', 'menu/form', '', 3, 1),
		(14, 0, '数据统计', '/stats', '', 'BarChart', 5, 1),
		(15, 0, '经销商管理', '/dealer', '', 'Storefront', 6, 1),
		(16, 15, '经销商列表', '/dealer/list', 'dealer/list', '', 1, 1),
		(17, 15, '新增经销商', '/dealer/add', 'dealer/form', '', 2, 1),
		(18, 15, '编辑经销商', '/dealer/edit/:id', 'dealer/form', '', 3, 1),
		(19, 15, '申请审核', '/dealer/apply', 'dealer/apply', '', 4, 1),
		(20, 0, '商品管理', '/product', '', 'ShoppingCart', 7, 1),
		(21, 0, '营销管理', '/marketing', '', 'Gift', 8, 1)`)

	// 经销商表
	g.DB().Exec(ctx, "DROP TABLE IF EXISTS dealer")
	g.DB().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS dealer (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL COMMENT '经销商名称',
			short_name VARCHAR(50) DEFAULT '' COMMENT '简称',
			contact VARCHAR(50) DEFAULT '' COMMENT '联系人',
			phone VARCHAR(20) DEFAULT '' COMMENT '联系电话',
			email VARCHAR(100) DEFAULT '' COMMENT '邮箱',
			address VARCHAR(500) DEFAULT '' COMMENT '地址',
			province VARCHAR(50) DEFAULT '' COMMENT '省份',
			city VARCHAR(50) DEFAULT '' COMMENT '城市',
			district VARCHAR(50) DEFAULT '' COMMENT '区县',
			level TINYINT DEFAULT 1 COMMENT '级别 1:一级, 2:二级, 3:三级',
			status TINYINT DEFAULT 1 COMMENT '状态 1:正常, 0:禁用',
			user_id BIGINT UNSIGNED DEFAULT 0 COMMENT '关联用户ID',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_user_id (user_id),
			KEY idx_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='经销商表'
	`)

	// 初始化一个默认经销商数据
	g.DB().Exec(ctx, `INSERT IGNORE INTO dealer (id, name, short_name, contact, phone, email, province, city, district, level, status, user_id) 
		VALUES (1, '演示经销商公司', '演示经销商', '张三', '13800138000', 'dealer@example.com', '广东省', '深圳市', '南山区', 1, 1, 2)`)

	// 经销商申请表
	g.DB().Exec(ctx, "DROP TABLE IF EXISTS dealer_apply")
	g.DB().Exec(ctx, `
		CREATE TABLE IF NOT EXISTS dealer_apply (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			name VARCHAR(100) NOT NULL COMMENT '申请人姓名',
			phone VARCHAR(20) NOT NULL COMMENT '联系电话',
			email VARCHAR(100) DEFAULT '' COMMENT '邮箱',
			company_name VARCHAR(200) DEFAULT '' COMMENT '公司名称',
			address VARCHAR(500) DEFAULT '' COMMENT '地址',
			province VARCHAR(50) DEFAULT '' COMMENT '省份',
			city VARCHAR(50) DEFAULT '' COMMENT '城市',
			district VARCHAR(50) DEFAULT '' COMMENT '区县',
			business_license VARCHAR(255) DEFAULT '' COMMENT '营业执照',
			remark VARCHAR(1000) COMMENT '备注',
			status TINYINT DEFAULT 0 COMMENT '状态 0:待审核, 1:通过, 2:拒绝',
			audit_user VARCHAR(50) DEFAULT '' COMMENT '审核人',
			audit_time DATETIME DEFAULT NULL COMMENT '审核时间',
			audit_remark VARCHAR(1000) COMMENT '审核备注',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_status (status)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='经销商申请表'
	`)

	// 角色菜单关联表
	g.DB().Exec(ctx, `CREATE TABLE IF NOT EXISTS role_menu (
		role_id INT NOT NULL,
		menu_id INT NOT NULL,
		PRIMARY KEY (role_id, menu_id)
	)`)

	// 初始化角色菜单关联
	// 管理员菜单 (1-21)，拥有所有菜单权限
	g.DB().Exec(ctx, `INSERT IGNORE INTO role_menu (role_id, menu_id) VALUES 
		(1, 1), (1, 2), (1, 3), (1, 4), (1, 5), (1, 6), (1, 7), (1, 8), (1, 9),
		(1, 10), (1, 11), (1, 12), (1, 13), (1, 14), (1, 15), (1, 16), (1, 17),
		(1, 18), (1, 19), (1, 20), (1, 21)`)
}

func generateOpenApi() g.Map {
	return g.Map{
		"openapi": "3.0.0",
		"info": g.Map{
			"title":       "BBrand API",
			"version":     "1.0.0",
			"description": "BBrand 后端接口文档",
		},
		"paths": g.Map{
			// 认证模块
			"/api/auth/login": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"认证"},
					"summary": "用户登录",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"username": g.Map{"type": "string", "description": "用户名"},
										"password": g.Map{"type": "string", "description": "密码"},
									},
									"required": g.Slice{"username", "password"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{
							"description": "登录成功",
							"content": g.Map{
								"application/json": g.Map{
									"schema": g.Map{
										"type": "object",
										"properties": g.Map{
											"code": g.Map{"type": "integer"},
											"msg":  g.Map{"type": "string"},
											"data": g.Map{
												"type": "object",
												"properties": g.Map{
													"token": g.Map{"type": "string"},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			"/api/auth/register": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"认证"},
					"summary": "用户注册",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"username": g.Map{"type": "string", "description": "用户名"},
										"password": g.Map{"type": "string", "description": "密码"},
										"email":    g.Map{"type": "string", "description": "邮箱"},
										"phone":    g.Map{"type": "string", "description": "手机号"},
									},
									"required": g.Slice{"username", "password"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "注册成功"},
					},
				},
			},
			"/api/auth/logout": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"认证"},
					"summary": "用户退出",
					"responses": g.Map{
						"200": g.Map{"description": "退出成功"},
					},
				},
			},
			"/api/auth/refresh": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"认证"},
					"summary": "刷新token",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"token": g.Map{"type": "string", "description": "待刷新的token"},
									},
									"required": g.Slice{"token"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "刷新成功"},
					},
				},
			},
			// 用户管理
			"/api/admin/user/list": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "获取用户列表",
					"parameters": g.Slice{
						g.Map{"name": "page", "in": "query", "type": "integer", "description": "页码"},
						g.Map{"name": "size", "in": "query", "type": "integer", "description": "每页数量"},
						g.Map{"name": "keyword", "in": "query", "type": "string", "description": "搜索关键词"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/user/info/{id}": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "获取用户信息",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "用户ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/user/create": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "创建用户",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"username": g.Map{"type": "string", "description": "用户名"},
										"password": g.Map{"type": "string", "description": "密码"},
										"email":    g.Map{"type": "string", "description": "邮箱"},
										"phone":    g.Map{"type": "string", "description": "手机号"},
										"role_id":  g.Map{"type": "integer", "description": "角色ID"},
										"status":   g.Map{"type": "integer", "description": "状态"},
									},
									"required": g.Slice{"username", "password"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "创建成功"},
					},
				},
			},
			"/api/admin/user/update/{id}": g.Map{
				"put": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "更新用户",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "用户ID"},
					},
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"username": g.Map{"type": "string", "description": "用户名"},
										"password": g.Map{"type": "string", "description": "密码"},
										"email":    g.Map{"type": "string", "description": "邮箱"},
										"phone":    g.Map{"type": "string", "description": "手机号"},
										"role_id":  g.Map{"type": "integer", "description": "角色ID"},
										"status":   g.Map{"type": "integer", "description": "状态"},
									},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "更新成功"},
					},
				},
			},
			"/api/admin/user/delete/{id}": g.Map{
				"delete": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "删除用户",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "用户ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "删除成功"},
					},
				},
			},
			"/api/admin/user/role/{id}": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"用户管理"},
					"summary": "分配角色",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "用户ID"},
					},
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"role_id": g.Map{"type": "integer", "description": "角色ID"},
									},
									"required": g.Slice{"role_id"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "分配成功"},
					},
				},
			},
			// 角色管理
			"/api/admin/role/list": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"角色管理"},
					"summary": "获取角色列表",
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/role/info/{id}": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"角色管理"},
					"summary": "获取角色信息",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "角色ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/role/create": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"角色管理"},
					"summary": "创建角色",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"name":        g.Map{"type": "string", "description": "角色名称"},
										"description": g.Map{"type": "string", "description": "角色描述"},
										"status":      g.Map{"type": "integer", "description": "状态"},
									},
									"required": g.Slice{"name"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "创建成功"},
					},
				},
			},
			"/api/admin/role/update/{id}": g.Map{
				"put": g.Map{
					"tags":    g.Slice{"角色管理"},
					"summary": "更新角色",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "角色ID"},
					},
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"name":        g.Map{"type": "string", "description": "角色名称"},
										"description": g.Map{"type": "string", "description": "角色描述"},
										"status":      g.Map{"type": "integer", "description": "状态"},
									},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "更新成功"},
					},
				},
			},
			"/api/admin/role/delete/{id}": g.Map{
				"delete": g.Map{
					"tags":    g.Slice{"角色管理"},
					"summary": "删除角色",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "角色ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "删除成功"},
					},
				},
			},
			// 菜单管理
			"/api/admin/menu/tree": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "获取菜单树",
					"parameters": g.Slice{
						g.Map{"name": "role_id", "in": "query", "type": "integer", "description": "角色ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/menu/list": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "获取菜单列表",
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/menu/info/{id}": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "获取菜单信息",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "菜单ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/menu/create": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "创建菜单",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"parent_id":  g.Map{"type": "integer", "description": "父菜单ID"},
										"name":       g.Map{"type": "string", "description": "菜单名称"},
										"path":       g.Map{"type": "string", "description": "路由路径"},
										"component":  g.Map{"type": "string", "description": "组件路径"},
										"icon":       g.Map{"type": "string", "description": "图标"},
										"sort":       g.Map{"type": "integer", "description": "排序号"},
										"status":     g.Map{"type": "integer", "description": "状态"},
										"is_menu":    g.Map{"type": "integer", "description": "是否菜单"},
										"permission": g.Map{"type": "string", "description": "权限标识"},
									},
									"required": g.Slice{"name"},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "创建成功"},
					},
				},
			},
			"/api/admin/menu/update/{id}": g.Map{
				"put": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "更新菜单",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "菜单ID"},
					},
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"parent_id":  g.Map{"type": "integer", "description": "父菜单ID"},
										"name":       g.Map{"type": "string", "description": "菜单名称"},
										"path":       g.Map{"type": "string", "description": "路由路径"},
										"component":  g.Map{"type": "string", "description": "组件路径"},
										"icon":       g.Map{"type": "string", "description": "图标"},
										"sort":       g.Map{"type": "integer", "description": "排序号"},
										"status":     g.Map{"type": "integer", "description": "状态"},
										"is_menu":    g.Map{"type": "integer", "description": "是否菜单"},
										"permission": g.Map{"type": "string", "description": "权限标识"},
									},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "更新成功"},
					},
				},
			},
			"/api/admin/menu/delete/{id}": g.Map{
				"delete": g.Map{
					"tags":    g.Slice{"菜单管理"},
					"summary": "删除菜单",
					"parameters": g.Slice{
						g.Map{"name": "id", "in": "path", "required": true, "type": "integer", "description": "菜单ID"},
					},
					"responses": g.Map{
						"200": g.Map{"description": "删除成功"},
					},
				},
			},
			// 统计模块
			"/api/admin/stats/overview": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"数据统计"},
					"summary": "概览统计",
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/stats/user": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"数据统计"},
					"summary": "用户统计",
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			"/api/admin/stats/access": g.Map{
				"get": g.Map{
					"tags":    g.Slice{"数据统计"},
					"summary": "访问统计",
					"responses": g.Map{
						"200": g.Map{"description": "成功"},
					},
				},
			},
			// 日志模块
			"/api/log/record": g.Map{
				"post": g.Map{
					"tags":    g.Slice{"日志管理"},
					"summary": "记录日志",
					"requestBody": g.Map{
						"required": true,
						"content": g.Map{
							"application/json": g.Map{
								"schema": g.Map{
									"type": "object",
									"properties": g.Map{
										"user_id":    g.Map{"type": "integer", "description": "用户ID"},
										"username":   g.Map{"type": "string", "description": "用户名"},
										"module":     g.Map{"type": "string", "description": "操作模块"},
										"action":     g.Map{"type": "string", "description": "操作动作"},
										"content":    g.Map{"type": "string", "description": "操作内容"},
										"ip":         g.Map{"type": "string", "description": "IP地址"},
										"user_agent": g.Map{"type": "string", "description": "用户代理"},
									},
								},
							},
						},
					},
					"responses": g.Map{
						"200": g.Map{"description": "记录成功"},
					},
				},
			},
		},
		"components": g.Map{
			"schemas": g.Map{},
		},
	}
}
