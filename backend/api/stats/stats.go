/*
 * @Description: 数据统计模块控制器，处理各类统计数据的获取
 * @Author: 
 * @Date: 
 */
package stats

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 统计控制器结构体
type Controller struct{}

// New 创建统计控制器实例
// @return 返回统计控制器指针
func New() *Controller {
	return &Controller{}
}

// OverviewReq 概览统计请求结构体
type OverviewReq struct {
	g.Meta `path:"/api/admin/stats/overview" method:"get" tags:"数据统计" summary:"概览统计"`
}

// Overview 概览统计接口
// 获取系统整体统计数据，包括用户总数、活跃用户数、角色总数、菜单总数
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含概览统计数据或错误信息
func (c *Controller) Overview(r *ghttp.Request) {
	stats, err := service.Stats.Overview()
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "success",
		"data": stats,
	})
}

// UserStatsReq 用户统计请求结构体
type UserStatsReq struct {
	g.Meta `path:"/api/admin/stats/user" method:"get" tags:"数据统计" summary:"用户统计"`
}

// UserStats 用户统计接口
// 获取用户相关统计数据，包括用户总数、今日新增、本周新增、本月新增
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含用户统计数据或错误信息
func (c *Controller) UserStats(r *ghttp.Request) {
	stats, err := service.Stats.UserStats()
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "success",
		"data": stats,
	})
}

// AccessStatsReq 访问统计请求结构体
type AccessStatsReq struct {
	g.Meta `path:"/api/admin/stats/access" method:"get" tags:"数据统计" summary:"访问统计"`
}

// AccessStats 访问统计接口
// 获取用户访问日志统计数据，包括今日访问量、本周访问量、本月访问量
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含访问统计数据或错误信息
func (c *Controller) AccessStats(r *ghttp.Request) {
	stats, err := service.Stats.AccessStats()
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "success",
		"data": stats,
	})
}

// ProductStatsReq 商品统计请求结构体
type ProductStatsReq struct {
	g.Meta `path:"/api/admin/stats/product" method:"get" tags:"数据统计" summary:"商品统计看板"`
}

// ProductStats 商品统计接口
// 获取商品相关统计数据，包括总销量、总利润、商品数量等
func (c *Controller) ProductStats(r *ghttp.Request) {
	stats, err := service.Stats.ProductStats()
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}

	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "success",
		"data": stats,
	})
}