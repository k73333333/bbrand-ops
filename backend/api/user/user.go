package user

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
	g.Meta `path:"/api/admin/user/list" method:"get" tags:"用户管理" summary:"获取用户列表"`
	Page   int    `json:"page" v:"min:1#页码最小为1"`
	Size   int    `json:"size" v:"min:1|max:100#每页数量最小为1|每页数量最大为100"`
	Keyword string `json:"keyword"`
}

type ListRes struct {
	List  []service.UserInfo `json:"list"`
	Total int                `json:"total"`
}

func (c *Controller) List(r *ghttp.Request) {
	var req ListReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Size == 0 {
		req.Size = 10
	}
	
	list, total, err := service.User.List(req.Page, req.Size, req.Keyword)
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
		"data": ListRes{List: list, Total: total},
	})
}

type InfoReq struct {
	g.Meta `path:"/api/admin/user/info/{id}" method:"get" tags:"用户管理" summary:"获取用户信息"`
	Id     uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`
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
	
	userInfo, err := service.User.Info(req.Id)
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
		"data": userInfo,
	})
}

type CreateReq struct {
	g.Meta `path:"/api/admin/user/create" method:"post" tags:"用户管理" summary:"创建用户"`
	Username string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"`
	Password string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"`
	Email    string `json:"email" v:"email#邮箱格式不正确"`
	Phone    string `json:"phone"`
	RoleId   uint   `json:"role_id"`
	Status   int    `json:"status"`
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
	
	id, err := service.User.Create(req.Username, req.Password, req.Email, req.Phone, req.RoleId, req.Status)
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
	g.Meta `path:"/api/admin/user/update/{id}" method:"put" tags:"用户管理" summary:"更新用户"`
	Id       uint   `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`
	Username string `json:"username" v:"length:3,50#用户名长度在3-50之间"`
	Password string `json:"password" v:"length:6,50#密码长度在6-50之间"`
	Email    string `json:"email" v:"email#邮箱格式不正确"`
	Phone    string `json:"phone"`
	RoleId   uint   `json:"role_id"`
	Status   int    `json:"status"`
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
	
	err := service.User.Update(req.Id, req.Username, req.Password, req.Email, req.Phone, req.RoleId, req.Status)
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
	g.Meta `path:"/api/admin/user/delete/{id}" method:"delete" tags:"用户管理" summary:"删除用户"`
	Id     uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`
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
	
	err := service.User.Delete(req.Id)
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

type AssignRoleReq struct {
	g.Meta `path:"/api/admin/user/role/{id}" method:"post" tags:"用户管理" summary:"分配角色"`
	Id     uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`
	RoleId uint `json:"role_id" v:"required|min:1#角色ID不能为空|角色ID最小为1"`
}

func (c *Controller) AssignRole(r *ghttp.Request) {
	var req AssignRoleReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	err := service.User.AssignRole(req.Id, req.RoleId)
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
		"msg":  "分配成功",
		"data": nil,
	})
}
