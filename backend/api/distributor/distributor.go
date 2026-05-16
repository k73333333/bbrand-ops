/*
 * @Description: 经销商控制器，处理前端请求
 */
package distributor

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
	g.Meta   `path:"/api/admin/distributor/list" method:"get" tags:"经销商管理" summary:"获取经销商列表"`
	Page     int    `json:"page" d:"1"`
	Size     int    `json:"size" d:"20"`
	Keyword  string `json:"keyword"`
	Status   int    `json:"status"`
	ParentID int    `json:"parent_id" d:"-1"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req ListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	list, total, err := service.Distributor.List(req.Page, req.Size, req.Keyword, req.Status, req.ParentID)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{
		"list":  list,
		"total": total,
	}})
}

type CreateReq struct {
	g.Meta         `path:"/api/admin/distributor/create" method:"post" tags:"经销商管理" summary:"创建经销商"`
	LevelID        uint   `json:"level_id" v:"required#经销商层级不能为空"`
	ParentID       uint   `json:"parent_id"`
	AccountName    string `json:"account_name" v:"required#登录账号不能为空"`
	Password       string `json:"password"`
	CompanyName    string `json:"company_name" v:"required#公司名称不能为空"`
	ContactPerson  string `json:"contact_person"`
	ContactPhone   string `json:"contact_phone"`
	Status         int    `json:"status"`
	RegionCode     string `json:"region_code"`
	AllowedRegions string `json:"allowed_regions"`
	CanModifyPrice bool   `json:"can_modify_price"`
	CanViewCost    bool   `json:"can_view_cost"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}

	data := g.Map{
		"level_id":         req.LevelID,
		"parent_id":        req.ParentID,
		"account_name":     req.AccountName,
		"password":         req.Password,
		"company_name":     req.CompanyName,
		"contact_person":   req.ContactPerson,
		"contact_phone":    req.ContactPhone,
		"status":           req.Status,
		"region_code":      req.RegionCode,
		"allowed_regions":  req.AllowedRegions,
		"can_modify_price": req.CanModifyPrice,
		"can_view_cost":    req.CanViewCost,
	}

	id, err := service.Distributor.Create(data)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功", "data": g.Map{"id": id}})
}

type UpdateReq struct {
	g.Meta         `path:"/api/admin/distributor/update/{id}" method:"put" tags:"经销商管理" summary:"更新经销商"`
	Id             uint   `json:"id" v:"required#ID不能为空"`
	LevelID        uint   `json:"level_id" v:"required#经销商层级不能为空"`
	ParentID       uint   `json:"parent_id"`
	AccountName    string `json:"account_name" v:"required#登录账号不能为空"`
	Password       string `json:"password"`
	CompanyName    string `json:"company_name" v:"required#公司名称不能为空"`
	ContactPerson  string `json:"contact_person"`
	ContactPhone   string `json:"contact_phone"`
	Status         int    `json:"status"`
	RegionCode     string `json:"region_code"`
	AllowedRegions string `json:"allowed_regions"`
	CanModifyPrice bool   `json:"can_modify_price"`
	CanViewCost    bool   `json:"can_view_cost"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}

	data := g.Map{
		"level_id":         req.LevelID,
		"parent_id":        req.ParentID,
		"account_name":     req.AccountName,
		"password":         req.Password,
		"company_name":     req.CompanyName,
		"contact_person":   req.ContactPerson,
		"contact_phone":    req.ContactPhone,
		"status":           req.Status,
		"region_code":      req.RegionCode,
		"allowed_regions":  req.AllowedRegions,
		"can_modify_price": req.CanModifyPrice,
		"can_view_cost":    req.CanViewCost,
	}

	err := service.Distributor.Update(req.Id, data)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功", "data": nil})
}

type StatusReq struct {
	g.Meta `path:"/api/admin/distributor/status/{id}" method:"put" tags:"经销商管理" summary:"更新经销商状态"`
	Id     uint `json:"id" v:"required#ID不能为空"`
	Status int  `json:"status" v:"required#状态不能为空"`
}

func (c *Controller) Status(r *ghttp.Request) {
	var req StatusReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Distributor.UpdateStatus(req.Id, req.Status)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "状态更新成功", "data": nil})
}

type DeleteReq struct {
	g.Meta `path:"/api/admin/distributor/delete/{id}" method:"delete" tags:"经销商管理" summary:"删除经销商"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req DeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Distributor.Delete(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功", "data": nil})
}
