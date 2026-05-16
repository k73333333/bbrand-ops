/*
 * @Description: 日志模块控制器，处理用户行为日志的记录功能
 * @Author: 
 * @Date: 
 */
package log

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 日志控制器结构体
type Controller struct{}

// New 创建日志控制器实例
// @return 返回日志控制器指针
func New() *Controller {
	return &Controller{}
}

// RecordReq 记录行为日志请求结构体
type RecordReq struct {
	g.Meta     `path:"/api/log/record" method:"post" tags:"日志管理" summary:"记录行为日志"`
	UserId     uint   `json:"user_id"`     // 用户ID
	Username   string `json:"username"`    // 用户名
	Module     string `json:"module"`      // 操作模块
	Action     string `json:"action"`      // 操作动作
	Content    string `json:"content"`     // 操作内容
	Ip         string `json:"ip"`          // 客户端IP
	UserAgent  string `json:"user_agent"`  // 用户代理
}

// Record 记录行为日志接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，表示记录成功或失败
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