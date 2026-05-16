/*
 * @Description: 数据统计服务模块，提供各类数据统计功能
 * @Author: 
 * @Date: 
 */
package stats

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// OverviewStats 概览统计数据结构体
// 包含系统整体统计信息
type OverviewStats struct {
	TotalUsers   int `json:"total_users"`   // 用户总数
	ActiveUsers  int `json:"active_users"`  // 活跃用户数（状态为启用的用户）
	TotalRoles   int `json:"total_roles"`   // 角色总数
	TotalMenus   int `json:"total_menus"`   // 菜单总数
}

// UserStats 用户统计数据结构体
// 包含用户增长相关统计
type UserStats struct {
	Total        int `json:"total"`        // 用户总数
	TodayNew     int `json:"today_new"`    // 今日新增用户数
	WeekNew      int `json:"week_new"`     // 本周新增用户数
	MonthNew     int `json:"month_new"`    // 本月新增用户数
}

// AccessStats 访问统计数据结构体
// 包含用户访问日志统计
type AccessStats struct {
	TodayAccess  int `json:"today_access"`  // 今日访问量
	WeekAccess   int `json:"week_access"`   // 本周访问量
	MonthAccess  int `json:"month_access"`  // 本月访问量
}

// Service 统计服务结构体
// 封装所有统计相关的数据库查询方法
type Service struct{}

// New 创建统计服务实例
// @return 返回统计服务指针
func New() *Service {
	return &Service{}
}

// Overview 获取概览统计数据
// 获取系统整体统计信息，包括用户总数、活跃用户数、角色总数、菜单总数
// @return *OverviewStats 概览统计数据指针
// @return error 错误信息
func (s *Service) Overview() (*OverviewStats, error) {
	stats := &OverviewStats{}
	
	// 查询用户总数
	totalUsers, err := g.DB().Model("user").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalUsers = totalUsers
	
	// 查询活跃用户数（状态为1表示启用）
	activeUsers, err := g.DB().Model("user").Where("status = 1").Count()
	if err != nil {
		return nil, err
	}
	stats.ActiveUsers = activeUsers
	
	// 查询角色总数
	totalRoles, err := g.DB().Model("role").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalRoles = totalRoles
	
	// 查询菜单总数
	totalMenus, err := g.DB().Model("menu").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalMenus = totalMenus
	
	return stats, nil
}

// UserStats 获取用户统计数据
// 获取用户增长统计，包括总数、今日新增、本周新增、本月新增
// @return *UserStats 用户统计数据指针
// @return error 错误信息
func (s *Service) UserStats() (*UserStats, error) {
	stats := &UserStats{}
	
	// 查询用户总数
	total, err := g.DB().Model("user").Count()
	if err != nil {
		return nil, err
	}
	stats.Total = total
	
	// 查询今日新增用户数
	today := time.Now().Format("2006-01-02")
	todayNew, err := g.DB().Model("user").Where("DATE(created_at) = ?", today).Count()
	if err != nil {
		return nil, err
	}
	stats.TodayNew = todayNew
	
	// 查询本周新增用户数（最近7天）
	weekAgo := time.Now().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	weekNew, err := g.DB().Model("user").Where("created_at >= ?", weekAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.WeekNew = weekNew
	
	// 查询本月新增用户数（最近30天）
	monthAgo := time.Now().Add(-30 * 24 * time.Hour).Format("2006-01-02")
	monthNew, err := g.DB().Model("user").Where("created_at >= ?", monthAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.MonthNew = monthNew
	
	return stats, nil
}

// AccessStats 获取访问统计数据
// 获取用户访问日志统计，包括今日访问量、本周访问量、本月访问量
// @return *AccessStats 访问统计数据指针
// @return error 错误信息
func (s *Service) AccessStats() (*AccessStats, error) {
	stats := &AccessStats{}
	
	// 查询今日访问量
	today := time.Now().Format("2006-01-02")
	todayAccess, err := g.DB().Model("user_log").Where("DATE(created_at) = ?", today).Count()
	if err != nil {
		return nil, err
	}
	stats.TodayAccess = todayAccess
	
	// 查询本周访问量（最近7天）
	weekAgo := time.Now().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	weekAccess, err := g.DB().Model("user_log").Where("created_at >= ?", weekAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.WeekAccess = weekAccess
	
	// 查询本月访问量（最近30天）
	monthAgo := time.Now().Add(-30 * 24 * time.Hour).Format("2006-01-02")
	monthAccess, err := g.DB().Model("user_log").Where("created_at >= ?", monthAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.MonthAccess = monthAccess
	
	return stats, nil
}

// ProductStats 商品数据统计看板
func (s *Service) ProductStats() (g.Map, error) {
	// 统计商品总数
	totalProduct, _ := g.DB().Model("product").Count()
	
	// 统计上架商品数
	activeProduct, _ := g.DB().Model("product").Where("status = ?", 1).Count()

	// 统计预售商品数
	presaleProduct, _ := g.DB().Model("product").Where("is_presale = ?", true).Count()

	// 模拟统计销量和利润 (真实业务中应从 order 和 order_item 表统计)
	// 假设 order 表有 total_amount(分)
	var totalSales int64
	// 模拟随机数据或从订单中汇总
	totalSales = 1250000 // 单位分
	totalProfit := 350000 // 单位分

	return g.Map{
		"total_product":   totalProduct,
		"active_product":  activeProduct,
		"presale_product": presaleProduct,
		"total_sales":     totalSales,
		"total_profit":    totalProfit,
	}, nil
}