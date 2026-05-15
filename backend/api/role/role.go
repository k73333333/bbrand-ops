package role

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

type ListReq struct {
	g.Meta `path:"/api/admin/role/list" method:"get" tags:"角色管理" summary:"获取角色列表"`
}

func (c *Controller) List(r *ghttp.Request) {
	list, err := service.Role.List()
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
	g.Meta `path:"/api/admin/role/info/{id}" method:"get" tags:"角色管理" summary:"获取角色信息"`
	Id     uint `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"`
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
	
	roleInfo, err := service.Role.Info(req.Id)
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
		"data": roleInfo,
	})
}

type CreateReq struct {
	g.Meta `path:"/api/admin/role/create" method:"post" tags:"角色管理" summary:"创建角色"`
	Name        string `json:"name" v:"required|length:1,50#角色名称不能为空|角色名称长度在1-50之间"`
	Description string `json:"description"`
	Status      int    `json:"status"`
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
	
	id, err := service.Role.Create(req.Name, req.Description, req.Status)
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
	g.Meta `path:"/api/admin/role/update/{id}" method:"put" tags:"角色管理" summary:"更新角色"`
	Id          uint   `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"`
	Name        string `json:"name" v:"length:1,50#角色名称长度在1-50之间"`
	Description string `json:"description"`
	Status      int    `json:"status"`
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
	
	err := service.Role.Update(req.Id, req.Name, req.Description, req.Status)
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
	g.Meta `path:"/api/admin/role/delete/{id}" method:"delete" tags:"角色管理" summary:"删除角色"`
	Id     uint `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"`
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
	
	err := service.Role.Delete(req.Id)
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
