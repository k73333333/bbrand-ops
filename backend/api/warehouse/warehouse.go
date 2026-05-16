/*
 * @Description: 仓库及库存管理控制器
 */
package warehouse

import (
	"bbrand-backend/service/warehouse"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct {
	service *warehouse.Service
}

func New() *Controller {
	return &Controller{
		service: warehouse.New(),
	}
}

// ---- Warehouse API ----

type WhListReq struct {
	g.Meta  `path:"/api/admin/warehouse/list" method:"get" tags:"仓库管理" summary:"获取仓库列表"`
	Page    int    `json:"page" v:"min:1#页码最小为1"`
	Size    int    `json:"size" v:"min:1#每页数量最小为1"`
	Keyword string `json:"keyword"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req WhListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	list, total, err := c.service.WarehouseList(req.Page, req.Size, req.Keyword)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type WhCreateReq struct {
	g.Meta   `path:"/api/admin/warehouse/create" method:"post" tags:"仓库管理" summary:"创建仓库"`
	Name     string `json:"name" v:"required#仓库名称不能为空"`
	Location string `json:"location"`
	Manager  string `json:"manager"`
	Contact  string `json:"contact"`
	Status   int    `json:"status"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req WhCreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.WarehouseCreate(req.Name, req.Location, req.Manager, req.Contact, req.Status)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功", "data": nil})
}

type WhUpdateReq struct {
	g.Meta   `path:"/api/admin/warehouse/update/{id}" method:"put" tags:"仓库管理" summary:"更新仓库"`
	Id       uint   `json:"id" v:"required#ID不能为空"`
	Name     string `json:"name" v:"required#仓库名称不能为空"`
	Location string `json:"location"`
	Manager  string `json:"manager"`
	Contact  string `json:"contact"`
	Status   int    `json:"status"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req WhUpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.WarehouseUpdate(req.Id, req.Name, req.Location, req.Manager, req.Contact, req.Status)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功", "data": nil})
}

type WhDeleteReq struct {
	g.Meta `path:"/api/admin/warehouse/delete/{id}" method:"delete" tags:"仓库管理" summary:"删除仓库"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req WhDeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.WarehouseDelete(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功", "data": nil})
}

// ---- Inventory API ----

type InvListReq struct {
	g.Meta      `path:"/api/admin/inventory/list" method:"get" tags:"库存管理" summary:"获取库存列表"`
	Page        int  `json:"page" v:"min:1#页码最小为1"`
	Size        int  `json:"size" v:"min:1#每页数量最小为1"`
	WarehouseId uint `json:"warehouse_id"`
	SkuId       uint `json:"sku_id"`
}

func (c *Controller) InventoryList(r *ghttp.Request) {
	var req InvListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	list, total, err := c.service.InventoryList(req.Page, req.Size, req.WarehouseId, req.SkuId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type SetWarningReq struct {
	g.Meta       `path:"/api/admin/inventory/warning" method:"put" tags:"库存管理" summary:"设置预警库存"`
	Id           uint `json:"id" v:"required#库存ID不能为空"`
	WarningStock int  `json:"warning_stock" v:"min:0#预警库存不能为负数"`
}

func (c *Controller) SetWarningStock(r *ghttp.Request) {
	var req SetWarningReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.UpdateWarningStock(req.Id, req.WarningStock)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "设置成功", "data": nil})
}

type FlowReq struct {
	g.Meta            `path:"/api/admin/inventory/flow" method:"post" tags:"库存管理" summary:"库存流转"`
	WarehouseId       uint   `json:"warehouse_id" v:"required#仓库ID不能为空"`
	TargetWarehouseId uint   `json:"target_warehouse_id"`
	SkuId             uint   `json:"sku_id" v:"required#SKUID不能为空"`
	Type              int    `json:"type" v:"required#流转类型不能为空"`
	Quantity          int    `json:"quantity"`
	Operator          string `json:"operator" v:"required#操作人不能为空"`
	Remark            string `json:"remark"`
}

func (c *Controller) Flow(r *ghttp.Request) {
	var req FlowReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.Flow(r.GetCtx(), req.WarehouseId, req.TargetWarehouseId, req.SkuId, req.Type, req.Quantity, req.Operator, req.Remark)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "操作成功", "data": nil})
}

type FlowListReq struct {
	g.Meta      `path:"/api/admin/inventory/flow/list" method:"get" tags:"库存管理" summary:"获取流转记录"`
	Page        int  `json:"page" v:"min:1#页码最小为1"`
	Size        int  `json:"size" v:"min:1#每页数量最小为1"`
	WarehouseId uint `json:"warehouse_id"`
	SkuId       uint `json:"sku_id"`
}

func (c *Controller) FlowList(r *ghttp.Request) {
	var req FlowListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	list, total, err := c.service.FlowList(req.Page, req.Size, req.WarehouseId, req.SkuId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}
