/*
 * @Description: 订单及风控控制器
 */
package order

import (
	"bbrand-backend/service/order"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct {
	service *order.Service
}

func New() *Controller {
	return &Controller{
		service: order.New(),
	}
}

type SubmitReq struct {
	g.Meta        `path:"/api/dealer/order/submit" method:"post" tags:"订单管理" summary:"提交采购订单"`
	DistributorID uint                 `json:"distributor_id" v:"required#经销商ID不能为空"`
	Items         []order.OrderItemReq `json:"items" v:"required#商品明细不能为空"`
	Remark        string               `json:"remark"`
}

func (c *Controller) Submit(r *ghttp.Request) {
	var req SubmitReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	
	err := c.service.SubmitOrder(r.GetCtx(), req.DistributorID, req.Items, req.Remark)
	if err != nil {
		// 返回拦截错误信息
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "提单成功", "data": nil})
}

type ListReq struct {
	g.Meta        `path:"/api/admin/order/list" method:"get" tags:"订单管理" summary:"获取订单列表"`
	Page          int  `json:"page" v:"min:1#页码最小为1"`
	Size          int  `json:"size" v:"min:1#每页数量最小为1"`
	DistributorID uint `json:"distributor_id"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req ListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	
	list, total, err := c.service.ListOrders(req.Page, req.Size, req.DistributorID)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type RiskLogReq struct {
	g.Meta `path:"/api/admin/risk/logs" method:"get" tags:"风控管理" summary:"获取风控拦截日志"`
	Page   int `json:"page" v:"min:1#页码最小为1"`
	Size   int `json:"size" v:"min:1#每页数量最小为1"`
}

func (c *Controller) RiskLogs(r *ghttp.Request) {
	var req RiskLogReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	
	list, total, err := c.service.ListRiskLogs(req.Page, req.Size)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}
