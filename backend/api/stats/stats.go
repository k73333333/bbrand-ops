package stats

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type OverviewReq struct {
	g.Meta `path:"/api/admin/stats/overview" method:"get" tags:"数据统计" summary:"概览统计"`
}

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

type UserStatsReq struct {
	g.Meta `path:"/api/admin/stats/user" method:"get" tags:"数据统计" summary:"用户统计"`
}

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

type AccessStatsReq struct {
	g.Meta `path:"/api/admin/stats/access" method:"get" tags:"数据统计" summary:"访问统计"`
}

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
