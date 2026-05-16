/*
 * @Description: 营销活动控制器
 */
package marketing

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type ListReq struct {
	g.Meta  `path:"/api/admin/marketing/list" method:"get" tags:"营销管理" summary:"获取营销活动列表"`
	Page    int    `json:"page" v:"min:1#页码最小为1"`
	Size    int    `json:"size" v:"min:1#每页数量最小为1"`
	Keyword string `json:"keyword"`
	Status  int    `json:"status" d:"-1"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req ListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 10
	}
	list, total, err := service.Marketing.List(req.Page, req.Size, req.Keyword, req.Status)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type CreateReq struct {
	g.Meta    `path:"/api/admin/marketing/create" method:"post" tags:"营销管理" summary:"创建营销活动"`
	Name      string      `json:"name" v:"required#活动名称不能为空"`
	Type      int         `json:"type" v:"required#活动类型不能为空"`
	StartTime string      `json:"start_time" v:"required#开始时间不能为空"`
	EndTime   string      `json:"end_time" v:"required#结束时间不能为空"`
	Rules     interface{} `json:"rules" v:"required#活动规则不能为空"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	id, err := service.Marketing.Create(req.Name, req.Type, req.StartTime, req.EndTime, req.Rules)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功", "data": g.Map{"id": id}})
}

type UpdateReq struct {
	g.Meta    `path:"/api/admin/marketing/update/{id}" method:"put" tags:"营销管理" summary:"更新营销活动"`
	Id        uint        `json:"id" v:"required#ID不能为空"`
	Name      string      `json:"name" v:"required#活动名称不能为空"`
	Type      int         `json:"type" v:"required#活动类型不能为空"`
	StartTime string      `json:"start_time" v:"required#开始时间不能为空"`
	EndTime   string      `json:"end_time" v:"required#结束时间不能为空"`
	Rules     interface{} `json:"rules" v:"required#活动规则不能为空"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Marketing.Update(req.Id, req.Name, req.Type, req.StartTime, req.EndTime, req.Rules)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功", "data": nil})
}

type DeleteReq struct {
	g.Meta `path:"/api/admin/marketing/delete/{id}" method:"delete" tags:"营销管理" summary:"删除营销活动"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req DeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Marketing.Delete(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功", "data": nil})
}
