package menu

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gvalid"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type TreeReq struct {
	g.Meta `path:"/api/admin/menu/tree" method:"get" tags:"菜单管理" summary:"获取菜单树"`
	RoleId uint `json:"role_id"`
}

func (c *Controller) Tree(r *ghttp.Request) {
	var req TreeReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	tree, err := service.Menu.Tree(req.RoleId)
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
		"msg":  "success",
		"data": tree,
	})
}

type ListReq struct {
	g.Meta `path:"/api/admin/menu/list" method:"get" tags:"菜单管理" summary:"获取菜单列表"`
}

func (c *Controller) List(r *ghttp.Request) {
	list, err := service.Menu.List()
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
		"msg":  "success",
		"data": list,
	})
}

type InfoReq struct {
	g.Meta `path:"/api/admin/menu/info/{id}" method:"get" tags:"菜单管理" summary:"获取菜单信息"`
	Id     uint `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"`
}

func (c *Controller) Info(r *ghttp.Request) {
	var req InfoReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	menuInfo, err := service.Menu.Info(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 404,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "success",
		"data": menuInfo,
	})
}

type CreateReq struct {
	g.Meta `path:"/api/admin/menu/create" method:"post" tags:"菜单管理" summary:"创建菜单"`
	ParentId    uint   `json:"parent_id"`
	Name        string `json:"name" v:"required|length:1,50#菜单名称不能为空|菜单名称长度在1-50之间"`
	Path        string `json:"path"`
	Component   string `json:"component"`
	Icon        string `json:"icon"`
	Sort        int    `json:"sort"`
	Status      int    `json:"status"`
	IsMenu      int    `json:"is_menu"`
	Permission  string `json:"permission"`
}

type CreateRes struct {
	Id uint `json:"id"`
}

func (c *Controller) Create(r *ghttp.Request) {
	var req CreateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	if err := gvalid.CheckStruct(r.Context(), req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.FirstString(),
			"data": nil,
		})
		return
	}
	
	id, err := service.Menu.Create(req.ParentId, req.Name, req.Path, req.Component, req.Icon, req.Sort, req.Status, req.IsMenu, req.Permission)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "创建成功",
		"data": CreateRes{Id: id},
	})
}

type UpdateReq struct {
	g.Meta `path:"/api/admin/menu/update/{id}" method:"put" tags:"菜单管理" summary:"更新菜单"`
	Id          uint   `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"`
	ParentId    uint   `json:"parent_id"`
	Name        string `json:"name" v:"length:1,50#菜单名称长度在1-50之间"`
	Path        string `json:"path"`
	Component   string `json:"component"`
	Icon        string `json:"icon"`
	Sort        int    `json:"sort"`
	Status      int    `json:"status"`
	IsMenu      int    `json:"is_menu"`
	Permission  string `json:"permission"`
}

func (c *Controller) Update(r *ghttp.Request) {
	var req UpdateReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	err := service.Menu.Update(req.Id, req.ParentId, req.Name, req.Path, req.Component, req.Icon, req.Sort, req.Status, req.IsMenu, req.Permission)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "更新成功",
		"data": nil,
	})
}

type DeleteReq struct {
	g.Meta `path:"/api/admin/menu/delete/{id}" method:"delete" tags:"菜单管理" summary:"删除菜单"`
	Id     uint `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"`
}

func (c *Controller) Delete(r *ghttp.Request) {
	var req DeleteReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	err := service.Menu.Delete(req.Id)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "删除成功",
		"data": nil,
	})
}
