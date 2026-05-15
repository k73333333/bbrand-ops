package stats

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type OverviewStats struct {
	TotalUsers   int `json:"total_users"`
	ActiveUsers  int `json:"active_users"`
	TotalRoles   int `json:"total_roles"`
	TotalMenus   int `json:"total_menus"`
}

type UserStats struct {
	Total        int `json:"total"`
	TodayNew     int `json:"today_new"`
	WeekNew      int `json:"week_new"`
	MonthNew     int `json:"month_new"`
}

type AccessStats struct {
	TodayAccess  int `json:"today_access"`
	WeekAccess   int `json:"week_access"`
	MonthAccess  int `json:"month_access"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Overview() (*OverviewStats, error) {
	stats := &OverviewStats{}
	
	totalUsers, err := g.DB().Model("user").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalUsers = totalUsers
	
	activeUsers, err := g.DB().Model("user").Where("status = 1").Count()
	if err != nil {
		return nil, err
	}
	stats.ActiveUsers = activeUsers
	
	totalRoles, err := g.DB().Model("role").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalRoles = totalRoles
	
	totalMenus, err := g.DB().Model("menu").Count()
	if err != nil {
		return nil, err
	}
	stats.TotalMenus = totalMenus
	
	return stats, nil
}

func (s *Service) UserStats() (*UserStats, error) {
	stats := &UserStats{}
	
	total, err := g.DB().Model("user").Count()
	if err != nil {
		return nil, err
	}
	stats.Total = total
	
	today := g.Time().Format("2006-01-02")
	todayNew, err := g.DB().Model("user").Where("DATE(created_at) = ?", today).Count()
	if err != nil {
		return nil, err
	}
	stats.TodayNew = todayNew
	
	weekAgo := g.Time().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	weekNew, err := g.DB().Model("user").Where("created_at >= ?", weekAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.WeekNew = weekNew
	
	monthAgo := g.Time().Add(-30 * 24 * time.Hour).Format("2006-01-02")
	monthNew, err := g.DB().Model("user").Where("created_at >= ?", monthAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.MonthNew = monthNew
	
	return stats, nil
}

func (s *Service) AccessStats() (*AccessStats, error) {
	stats := &AccessStats{}
	
	today := g.Time().Format("2006-01-02")
	todayAccess, err := g.DB().Model("user_log").Where("DATE(created_at) = ?", today).Count()
	if err != nil {
		return nil, err
	}
	stats.TodayAccess = todayAccess
	
	weekAgo := g.Time().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	weekAccess, err := g.DB().Model("user_log").Where("created_at >= ?", weekAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.WeekAccess = weekAccess
	
	monthAgo := g.Time().Add(-30 * 24 * time.Hour).Format("2006-01-02")
	monthAccess, err := g.DB().Model("user_log").Where("created_at >= ?", monthAgo).Count()
	if err != nil {
		return nil, err
	}
	stats.MonthAccess = monthAccess
	
	return stats, nil
}
