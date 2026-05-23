/*
 * @Author: fukaidong
 * @Description: -
 * @Date: 2026-05-15
 * @LastEditTime: 2026-05-22
 */
package router

import (
	"bbrand-backend/api"
	"bbrand-backend/middleware"

	"github.com/gogf/gf/v2/net/ghttp"
)

func Register(s *ghttp.Server) {
	// 禁用框架自动注册的 OpenAPI 路由
	s.SetConfigWithMap(map[string]interface{}{
		"openapiPath": "",
	})

	// 全局中间件 - 应用到所有请求
	s.Use(middleware.CORS)

	// 注册需要认证的路由组
	s.Group("/api/admin", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.JWTAuth)
	})

	// 使用 BindObject 注册控制器（支持OpenAPI文档生成）
	// 认证模块 - 不需要认证
	s.BindObject("/api/auth", api.Auth)

	// 用户管理模块 - 需要认证
	s.BindObject("/api/admin/user", api.User)

	// 角色管理模块 - 需要认证
	s.BindObject("/api/admin/role", api.Role)

	// 菜单管理模块 - 需要认证
	s.BindObject("/api/admin/menu", api.Menu)

	// 统计模块 - 需要认证
	s.BindObject("/api/admin/stats", api.Stats)

	// 分类模块 - 需要认证
	s.BindObject("/api/admin/category", api.Category)

	// 商品模块 - 需要认证
	s.BindObject("/api/admin/product", api.Product)

	// 营销模块 - 需要认证
	s.BindObject("/api/admin/marketing", api.Marketing)

	// 价格模块 - 需要认证
	s.BindObject("/api/admin/price", api.Price)

	// 仓库及库存模块 - 需要认证
	s.BindObject("/api/admin/warehouse", api.Warehouse)
	s.BindObject("/api/admin/inventory", api.Warehouse)

	// 经销商模块 - 需要认证
	s.BindObject("/api/admin/distributor", api.Distributor)

	// 政策模块 - 需要认证
	s.BindObject("/api/admin/policy", api.Policy)

	// 订单模块 - 需要认证
	s.BindObject("/api/admin/order", api.Order)
	s.BindObject("/api/admin/risk", api.Order)
	s.BindObject("/api/dealer/order", api.Order) // 模拟经销商端提单

	// 日志模块 - 不需要认证
	s.BindObject("/api/log", api.Log)
}
