/*
 * @Author: fukaidong qiji777@yeah.net
 * @Date: 2026-05-15
 * @LastEditors: fukaidong qiji777@yeah.net
 * @LastEditTime: 2026-05-18
 * @Description: .
 */
package service

import (
	"bbrand-backend/service/category"
	"bbrand-backend/service/distributor"
	"bbrand-backend/service/log"
	"bbrand-backend/service/marketing"
	"bbrand-backend/service/menu"
	"bbrand-backend/service/order"
	"bbrand-backend/service/policy"
	"bbrand-backend/service/price"
	"bbrand-backend/service/product"
	"bbrand-backend/service/role"
	"bbrand-backend/service/stats"
	"bbrand-backend/service/user"
	"bbrand-backend/service/warehouse"
)

// 服务实例，供其他模块调用
var (
	User        = user.New()        // 用户管理服务
	Role        = role.New()        // 角色管理服务
	Menu        = menu.New()        // 菜单管理服务
	Stats       = stats.New()       // 数据统计服务
	Log         = log.New()         // 日志管理服务
	Category    = category.New()    // 分类服务
	Product     = product.New()     // 商品服务
	Marketing   = marketing.New()   // 营销服务
	Price       = price.New()       // 价格服务
	Warehouse   = warehouse.New()   // 仓库与库存服务
	Distributor = distributor.New() // 经销商服务
	Order       = order.New()       // 订单服务
	Policy      = policy.New()      // 政策服务
)
