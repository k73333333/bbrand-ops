/*
 * @Author: fukaidong
 * @Description: -
 * @Date: 2026-05-15
 * @LastEditTime: 2026-06-15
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

	// 认证模块 - 不需要认证
	s.BindObject("/api/auth", api.Auth)

	// 注册需要认证的路由组
	s.Group("/api/admin", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.JWTAuth)

		// 用户管理模块
		group.BindObject("/user", api.User)

		// 角色管理模块
		group.BindObject("/role", api.Role)

		// 菜单管理模块
		group.BindObject("/menu", api.Menu)

		// 统计模块
		group.BindObject("/stats", api.Stats)

		// 分类模块
		group.BindObject("/category", api.Category)

		// 商品模块
		group.BindObject("/product", api.Product)

		// 营销模块
		group.BindObject("/marketing", api.Marketing)

		// 价格模块
		group.BindObject("/price", api.Price)

		// 仓库及库存模块
		group.BindObject("/warehouse", api.Warehouse)
		group.BindObject("/inventory", api.Warehouse)

		// 经销商模块
		group.BindObject("/dealer", api.Distributor)

		// 政策模块
		group.BindObject("/policy", api.Policy)

		// 订单模块
		group.BindObject("/order", api.Order)
		group.BindObject("/risk", api.Order)
	})

	// 模拟经销商端提单 - 不需要 admin 前缀但可能需要其他认证，暂时保持原样
	s.BindObject("/api/dealer/order", api.Order)

	// 日志模块 - 不需要认证
	s.BindObject("/api/log", api.Log)
}
