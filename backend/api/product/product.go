/*
 * @Description: 商品管理控制器
 */
package product

import (
	"bbrand-backend/service"
	productService "bbrand-backend/service/product"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type ListReq struct {
	g.Meta     `path:"/api/admin/product/list" method:"get" tags:"商品管理" summary:"获取商品列表"`
	Page       int    `json:"page" v:"min:1#页码最小为1"`
	Size       int    `json:"size" v:"min:1#每页数量最小为1"`
	Keyword    string `json:"keyword"`
	CategoryId uint   `json:"category_id"`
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
	list, total, err := service.Product.List(req.Page, req.Size, req.Keyword, req.CategoryId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type InfoReq struct {
	g.Meta `path:"/api/admin/product/info/{id}" method:"get" tags:"商品管理" summary:"获取商品详情"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Info(r *ghttp.Request) {
	var req InfoReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	info, err := service.Product.Info(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": info})
}

type CreateReq struct {
	g.Meta      `path:"/api/admin/product/create" method:"post" tags:"商品管理" summary:"创建商品"`
	CategoryId  uint                             `json:"category_id" v:"required#分类ID不能为空"`
	Name        string                           `json:"name" v:"required#商品名称不能为空"`
	Description string                           `json:"description"`
	Content       string                           `json:"content"`
	Status        int                              `json:"status"`
	IsPresale     bool                             `json:"is_presale"`
	PresaleTime   string                           `json:"presale_time"`
	PurchaseLimit int                              `json:"purchase_limit"`
	Tags          string                           `json:"tags"`
	Skus          []productService.CreateSkuInput  `json:"skus"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	id, err := service.Product.Create(r.GetCtx(), req.CategoryId, req.Name, req.Description, req.Content, req.Status, req.IsPresale, req.PresaleTime, req.PurchaseLimit, req.Tags, req.Skus)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功", "data": g.Map{"id": id}})
}

type UpdateReq struct {
	g.Meta        `path:"/api/admin/product/update/{id}" method:"put" tags:"商品管理" summary:"更新商品"`
	Id            uint                             `json:"id" v:"required#ID不能为空"`
	CategoryId    uint                             `json:"category_id" v:"required#分类ID不能为空"`
	Name          string                           `json:"name" v:"required#商品名称不能为空"`
	Description   string                           `json:"description"`
	Content       string                           `json:"content"`
	Status        int                              `json:"status"`
	IsPresale     bool                             `json:"is_presale"`
	PresaleTime   string                           `json:"presale_time"`
	PurchaseLimit int                              `json:"purchase_limit"`
	Tags          string                           `json:"tags"`
	Skus          []productService.CreateSkuInput  `json:"skus"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Product.Update(r.GetCtx(), req.Id, req.CategoryId, req.Name, req.Description, req.Content, req.Status, req.IsPresale, req.PresaleTime, req.PurchaseLimit, req.Tags, req.Skus)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功", "data": nil})
}

type DeleteReq struct {
	g.Meta `path:"/api/admin/product/delete/{id}" method:"delete" tags:"商品管理" summary:"删除商品"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req DeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Product.Delete(r.GetCtx(), req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功", "data": nil})
}

type SetDistributorRuleReq struct {
	g.Meta        `path:"/api/admin/product/distributor-rule" method:"post" tags:"商品管理" summary:"设置指定经销商商品规则"`
	SpuId         uint `json:"spu_id" v:"required#SPU ID不能为空"`
	DistributorId uint `json:"distributor_id" v:"required#经销商ID不能为空"`
	Status        int  `json:"status" v:"required#状态不能为空"`
	PurchaseLimit int  `json:"purchase_limit"`
}

func (c *Controller) SetDistributorRule(r *ghttp.Request) {
	var req SetDistributorRuleReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Product.SetDistributorRule(req.SpuId, req.DistributorId, req.Status, req.PurchaseLimit)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "设置成功", "data": nil})
}
