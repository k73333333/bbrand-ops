package log

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type RecordReq struct {
	g.Meta `path:"/api/log/record" method:"post" tags:"日志管理" summary:"记录行为日志"`
	UserId    uint   `json:"user_id"`
	Username  string `json:"username"`
	Module    string `json:"module"`
	Action    string `json:"action"`
	Content   string `json:"content"`
	Ip        string `json:"ip"`
	UserAgent string `json:"user_agent"`
}

func (c *Controller) Record(r *ghttp.Request) {
	var req RecordReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	err := service.Log.Record(req.UserId, req.Username, req.Module, req.Action, req.Content, req.Ip, req.UserAgent)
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
		"msg":  "记录成功",
		"data": nil,
	})
}
