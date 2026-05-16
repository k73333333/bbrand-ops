/*
 * @Description: 价格管理控制器
 */
package price

import (
	"bbrand-backend/service/price"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct {
	service *price.Service
}

func New() *Controller {
	return &Controller{
		service: price.New(),
	}
}

type ListReq struct {
	g.Meta `path:"/api/admin/price/list" method:"get" tags:"价格管理" summary:"获取价格列表"`
	Page   int  `json:"page" v:"min:1#页码最小为1"`
	Size   int  `json:"size" v:"min:1#每页数量最小为1"`
	SkuId  uint `json:"sku_id"`
	Type   int  `json:"type"`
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
	list, total, err := c.service.List(req.Page, req.Size, req.SkuId, req.Type)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type SetReq struct {
	g.Meta    `path:"/api/admin/price/set" method:"post" tags:"价格管理" summary:"设置价格"`
	SkuId     uint       `json:"sku_id" v:"required#SKUID不能为空"`
	Type      int        `json:"type" v:"required#价格类型不能为空"`
	Price     float64    `json:"price" v:"required#价格不能为空"`
	MinQty    int        `json:"min_qty"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	Operator  string     `json:"operator" v:"required#操作人不能为空"`
	Reason    string     `json:"reason"`
}

func (c *Controller) Set(r *ghttp.Request) {
	var req SetReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	err := c.service.SetPrice(r.GetCtx(), req.SkuId, req.Type, req.Price, req.MinQty, req.StartTime, req.EndTime, req.Operator, req.Reason)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "设置成功", "data": nil})
}

type LogListReq struct {
	g.Meta `path:"/api/admin/price/log" method:"get" tags:"价格管理" summary:"获取调价日志"`
	Page   int  `json:"page" v:"min:1#页码最小为1"`
	Size   int  `json:"size" v:"min:1#每页数量最小为1"`
	SkuId  uint `json:"sku_id"`
}

func (c *Controller) LogList(r *ghttp.Request) {
	var req LogListReq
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
	list, total, err := c.service.LogList(req.Page, req.Size, req.SkuId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}
