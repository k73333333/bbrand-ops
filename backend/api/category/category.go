/*
 * @Description: 商品分类控制器
 */
package category

import (
	"bbrand-backend/service"
	categoryService "bbrand-backend/service/category"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type TreeReq struct {
	g.Meta `path:"/api/admin/category/tree" method:"get" tags:"商品分类" summary:"获取分类树"`
}

func (c *Controller) Tree(r *ghttp.Request) {
	list, err := service.Category.Tree()
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": list})
}

type CreateReq struct {
	g.Meta   `path:"/api/admin/category/create" method:"post" tags:"商品分类" summary:"创建分类"`
	ParentId uint   `json:"parent_id"`
	Name     string `json:"name" v:"required#分类名称不能为空"`
	Level    int    `json:"level" v:"required#层级不能为空"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status"`
	DealerId uint   `json:"dealer_id"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	id, err := service.Category.Create(req.ParentId, req.Name, req.Level, req.Sort, req.Status, req.DealerId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "创建成功", "data": g.Map{"id": id}})
}

type UpdateReq struct {
	g.Meta   `path:"/api/admin/category/update/{id}" method:"put" tags:"商品分类" summary:"更新分类"`
	Id       uint   `json:"id" v:"required#ID不能为空"`
	ParentId uint   `json:"parent_id"`
	Name     string `json:"name" v:"required#分类名称不能为空"`
	Level    int    `json:"level" v:"required#层级不能为空"`
	Sort     int    `json:"sort"`
	Status   int    `json:"status"`
	DealerId uint   `json:"dealer_id"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Category.Update(req.Id, req.ParentId, req.Name, req.Level, req.Sort, req.Status, req.DealerId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "更新成功", "data": nil})
}

type DeleteReq struct {
	g.Meta `path:"/api/admin/category/delete/{id}" method:"delete" tags:"商品分类" summary:"删除分类"`
	Id     uint `json:"id" v:"required#ID不能为空"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req DeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Category.Delete(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "删除成功", "data": nil})
}

type SortReq struct {
	g.Meta `path:"/api/admin/category/sort" method:"post" tags:"商品分类" summary:"拖拽排序"`
	Items  []categoryService.SortItem `json:"items" v:"required#排序项不能为空"`
}

func (c *Controller) Sort(r *ghttp.Request) {
	var req SortReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := service.Category.Sort(r.GetCtx(), req.Items)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "排序成功", "data": nil})
}
