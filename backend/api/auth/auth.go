package auth

import (
	"bbrand-backend/middleware"
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gvalid"
)

type Controller struct{}

func New() *Controller {
	return &Controller{}
}

type LoginReq struct {
	g.Meta `path:"/api/auth/login" method:"post" tags:"认证" summary:"用户登录"`
	Username string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"`
	Password string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"`
}

type LoginRes struct {
	Token string `json:"token"`
}

func (c *Controller) Login(r *ghttp.Request) {
	var req LoginReq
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
	
	userInfo, err := service.User.Login(req.Username, req.Password)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	token, err := middleware.GenerateToken(userInfo.Id, userInfo.Username, userInfo.RoleId)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  "生成token失败",
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "登录成功",
		"data": LoginRes{Token: token},
	})
}

type RegisterReq struct {
	g.Meta `path:"/api/auth/register" method:"post" tags:"认证" summary:"用户注册"`
	Username string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"`
	Password string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"`
	Email    string `json:"email" v:"email#邮箱格式不正确"`
	Phone    string `json:"phone"`
}

type RegisterRes struct {
	Id uint `json:"id"`
}

func (c *Controller) Register(r *ghttp.Request) {
	var req RegisterReq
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
	
	id, err := service.User.Register(req.Username, req.Password, req.Email, req.Phone)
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
		"msg":  "注册成功",
		"data": RegisterRes{Id: id},
	})
}

type LogoutReq struct {
	g.Meta `path:"/api/auth/logout" method:"post" tags:"认证" summary:"用户退出"`
}

func (c *Controller) Logout(r *ghttp.Request) {
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "退出成功",
		"data": nil,
	})
}

type RefreshTokenReq struct {
	g.Meta `path:"/api/auth/refresh" method:"post" tags:"认证" summary:"刷新token"`
	Token  string `json:"token" v:"required#token不能为空"`
}

func (c *Controller) RefreshToken(r *ghttp.Request) {
	var req RefreshTokenReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{
			"code": 400,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	claims, err := middleware.ParseToken(req.Token)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 401,
			"msg":  err.Error(),
			"data": nil,
		})
		return
	}
	
	token, err := middleware.GenerateToken(claims.UserId, claims.Username, claims.RoleId)
	if err != nil {
		r.Response.WriteJson(g.Map{
			"code": 500,
			"msg":  "生成token失败",
			"data": nil,
		})
		return
	}
	
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "刷新成功",
		"data": LoginRes{Token: token},
	})
}
