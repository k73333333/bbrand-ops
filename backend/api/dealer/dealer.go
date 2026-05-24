package dealer

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"

	"bbrand/backend/service/dealer"
)

type Controller struct{}

type ListReq struct {
	g.Meta `path:"/dealer/list" method:"get" tags:"经销商管理" summary:"经销商列表"`
	Name   string `json:"name" v:"optional"`
	Phone  string `json:"phone" v:"optional"`
	Status int    `json:"status" v:"optional"`
	Page   int    `json:"page" v:"optional"`
	Size   int    `json:"size" v:"optional"`
}

type ListRes struct {
	Code  int         `json:"code"`
	Msg   string      `json:"msg"`
	Data  interface{} `json:"data"`
	Total int         `json:"total"`
}

type InfoReq struct {
	g.Meta `path:"/dealer/info/{id}" method:"get" tags:"经销商管理" summary:"经销商详情"`
	Id     int `v:"required|min:1#ID不能为空"`
}

type CreateReq struct {
	g.Meta      `path:"/dealer/create" method:"post" tags:"经销商管理" summary:"创建经销商"`
	Name        string `json:"name" v:"required#名称不能为空"`
	ShortName   string `json:"short_name" v:"optional"`
	Contact     string `json:"contact" v:"optional"`
	Phone       string `json:"phone" v:"optional"`
	Email       string `json:"email" v:"optional"`
	Address     string `json:"address" v:"optional"`
	Province    string `json:"province" v:"optional"`
	City        string `json:"city" v:"optional"`
	District    string `json:"district" v:"optional"`
	Level       int    `json:"level" v:"optional"`
	Status      int    `json:"status" v:"optional"`
}

type UpdateReq struct {
	g.Meta      `path:"/dealer/update/{id}" method:"put" tags:"经销商管理" summary:"更新经销商"`
	Id          int    `v:"required|min:1#ID不能为空"`
	Name        string `json:"name" v:"optional"`
	ShortName   string `json:"short_name" v:"optional"`
	Contact     string `json:"contact" v:"optional"`
	Phone       string `json:"phone" v:"optional"`
	Email       string `json:"email" v:"optional"`
	Address     string `json:"address" v:"optional"`
	Province    string `json:"province" v:"optional"`
	City        string `json:"city" v:"optional"`
	District    string `json:"district" v:"optional"`
	Level       int    `json:"level" v:"optional"`
	Status      int    `json:"status" v:"optional"`
}

type DeleteReq struct {
	g.Meta `path:"/dealer/delete/{id}" method:"delete" tags:"经销商管理" summary:"删除经销商"`
	Id     int `v:"required|min:1#ID不能为空"`
}

type ApplyListReq struct {
	g.Meta  `path:"/dealer/apply/list" method:"get" tags:"经销商管理" summary:"申请列表"`
	Status  int `json:"status" v:"optional"`
	Page    int `json:"page" v:"optional"`
	Size    int `json:"size" v:"optional"`
}

type ApplyInfoReq struct {
	g.Meta `path:"/dealer/apply/info/{id}" method:"get" tags:"经销商管理" summary:"申请详情"`
	Id     int `v:"required|min:1#ID不能为空"`
}

type ApplyCreateReq struct {
	g.Meta          `path:"/dealer/apply/create" method:"post" tags:"经销商管理" summary:"提交申请"`
	Name            string `json:"name" v:"required#姓名不能为空"`
	Phone           string `json:"phone" v:"required#电话不能为空"`
	Email           string `json:"email" v:"optional"`
	CompanyName     string `json:"company_name" v:"optional"`
	Address         string `json:"address" v:"optional"`
	Province        string `json:"province" v:"optional"`
	City            string `json:"city" v:"optional"`
	District        string `json:"district" v:"optional"`
	BusinessLicense string `json:"business_license" v:"optional"`
	Remark          string `json:"remark" v:"optional"`
}

type ApplyAuditReq struct {
	g.Meta       `path:"/dealer/apply/audit/{id}" method:"post" tags:"经销商管理" summary:"审核申请"`
	Id           int    `v:"required|min:1#ID不能为空"`
	Status       int    `json:"status" v:"required|in:1,2#审核状态必须为1(通过)或2(拒绝)"`
	AuditRemark  string `json:"audit_remark" v:"optional"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req ListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	list, total, err := dealer.Service.List(context.Background(), req.Name, req.Phone, req.Status, req.Page, req.Size)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": list, "total": total})
}

func (c *Controller) Info(r *ghttp.Request) {
	id, _ := strconv.Atoi(r.GetRouterParam("id"))
	if id <= 0 {
		r.Response.WriteJson(g.Map{"code": 400, "msg": "ID不能为空"})
		return
	}

	info, err := dealer.Service.Info(context.Background(), id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	if info == nil {
		r.Response.WriteJson(g.Map{"code": 404, "msg": "经销商不存在"})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": info})
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	err := dealer.Service.Create(context.Background(), gconv.Map(req))
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功"})
}

func (c *Controller) Update(r *ghttp.Request) {
	id, _ := strconv.Atoi(r.GetRouterParam("id"))
	if id <= 0 {
		r.Response.WriteJson(g.Map{"code": 400, "msg": "ID不能为空"})
		return
	}

	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	err := dealer.Service.Update(context.Background(), id, gconv.Map(req))
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功"})
}

func (c *Controller) Delete(r *ghttp.Request) {
	id, _ := strconv.Atoi(r.GetRouterParam("id"))
	if id <= 0 {
		r.Response.WriteJson(g.Map{"code": 400, "msg": "ID不能为空"})
		return
	}

	err := dealer.Service.Delete(context.Background(), id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功"})
}

func (c *Controller) ApplyList(r *ghttp.Request) {
	var req ApplyListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	list, total, err := dealer.Service.ApplyList(context.Background(), req.Status, req.Page, req.Size)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": list, "total": total})
}

func (c *Controller) ApplyInfo(r *ghttp.Request) {
	id, _ := strconv.Atoi(r.GetRouterParam("id"))
	if id <= 0 {
		r.Response.WriteJson(g.Map{"code": 400, "msg": "ID不能为空"})
		return
	}

	info, err := dealer.Service.ApplyInfo(context.Background(), id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	if info == nil {
		r.Response.WriteJson(g.Map{"code": 404, "msg": "申请不存在"})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": info})
}

func (c *Controller) ApplyCreate(r *ghttp.Request) {
	var req ApplyCreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	err := dealer.Service.ApplyCreate(context.Background(), gconv.Map(req))
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "申请提交成功"})
}

func (c *Controller) ApplyAudit(r *ghttp.Request) {
	id, _ := strconv.Atoi(r.GetRouterParam("id"))
	if id <= 0 {
		r.Response.WriteJson(g.Map{"code": 400, "msg": "ID不能为空"})
		return
	}

	var req ApplyAuditReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error()})
		return
	}

	// 获取当前登录用户
	username := r.Session.MustGet("username", "admin").String()

	err := dealer.Service.ApplyAudit(context.Background(), id, req.Status, username, req.AuditRemark)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error()})
		return
	}

	r.Response.WriteJson(g.Map{"code": 200, "msg": "审核成功"})
}

func init() {
	s := g.Server()
	s.BindObject("/api/admin/dealer", new(Controller))
	s.BindObject("/api/dealer", new(Controller))
	s.BindObject("/api/admin/distributor", new(Controller))
	s.BindObject("/api/distributor", new(Controller))
}
