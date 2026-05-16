/*
 * @Description: API 模块导出文件，统一管理所有控制器实例
 * @Author: 
 * @Date: 
 */
package api

import (
	"bbrand-backend/api/auth"
	"bbrand-backend/api/category"
	"bbrand-backend/api/distributor"
	"bbrand-backend/api/log"
	"bbrand-backend/api/marketing"
	"bbrand-backend/api/menu"
	"bbrand-backend/api/order"
	"bbrand-backend/api/policy"
	"bbrand-backend/api/price"
	"bbrand-backend/api/product"
	"bbrand-backend/api/role"
	"bbrand-backend/api/stats"
	"bbrand-backend/api/user"
	"bbrand-backend/api/warehouse"
)

// 控制器实例，供路由注册使用
var (
	Auth        = auth.New()        // 认证控制器
	User        = user.New()        // 用户管理控制器
	Role        = role.New()        // 角色管理控制器
	Menu        = menu.New()        // 菜单管理控制器
	Stats       = stats.New()       // 数据统计控制器
	Log         = log.New()         // 日志管理控制器
	Category    = category.New()    // 分类控制器
	Product     = product.New()     // 商品控制器
	Marketing   = marketing.New()   // 营销控制器
	Price       = price.New()       // 价格控制器
	Warehouse   = warehouse.New()   // 仓库与库存控制器
	Distributor = distributor.New() // 经销商控制器
	Order       = order.New()       // 订单控制器
	Policy      = policy.New()      // 政策控制器
)