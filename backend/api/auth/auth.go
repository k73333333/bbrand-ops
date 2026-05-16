/*
 * @Description: 认证模块控制器，处理用户登录、注册、退出、Token刷新等功能
 * @Author:
 * @Date:
 */
package auth

import (
	"bbrand-backend/middleware"
	"bbrand-backend/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 认证控制器结构体
type Controller struct{}

// New 创建认证控制器实例
// @return 返回认证控制器指针
func New() *Controller {
	return &Controller{}
}

// LoginReq 用户登录请求结构体
type LoginReq struct {
	g.Meta   `path:"/api/auth/login" method:"post" tags:"认证" summary:"用户登录"`
	Username string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"` // 用户名
	Password string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"`   // 密码
}

// LoginRes 用户登录响应结构体
type LoginRes struct {
	Token string `json:"token"` // JWT访问令牌
}

// Login 用户登录接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含token或错误信息
func (c *Controller) Login(r *ghttp.Request) {
	var req LoginReq
	// 解析并验证请求参数，自动进行表单验证（用户名、密码格式等）
	if err := r.Parse(&req); err != nil {
		// 参数解析或验证失败，返回400错误响应
		r.Response.WriteJson(g.Map{
			"code": 400,         // HTTP 400: Bad Request - 请求参数错误
			"msg":  err.Error(), // 错误信息
			"data": nil,         // 无数据返回
		})
		return // 终止请求处理
	}

	// 调用 service 层的 Login 方法进行用户身份验证
	userInfo, err := service.User.Login(req.Username, req.Password)
	if err != nil {
		// 用户验证失败（用户名不存在、密码错误、账号禁用等）
		r.Response.WriteJson(g.Map{
			"code": 401,         // HTTP 401: Unauthorized - 未授权
			"msg":  err.Error(), // 错误信息（如：用户名或密码错误）
			"data": nil,         // 无数据返回
		})
		return // 终止请求处理
	}

	// 用户验证成功，生成 JWT Token
	token, err := middleware.GenerateToken(userInfo.Id, userInfo.Username, userInfo.RoleId)
	if err != nil {
		// Token 生成失败（内部错误）
		r.Response.WriteJson(g.Map{
			"code": 500,         // HTTP 500: Internal Server Error - 服务器内部错误
			"msg":  "生成token失败", // 错误描述
			"data": nil,         // 无数据返回
		})
		return // 终止请求处理
	}

	// 登录成功，返回 Token
	r.Response.WriteJson(g.Map{
		"code": 200,                    // HTTP 200: OK - 请求成功
		"msg":  "登录成功",                 // 成功消息
		"data": LoginRes{Token: token}, // 返回包含 Token 的响应数据
	})
}

// RegisterReq 用户注册请求结构体
type RegisterReq struct {
	g.Meta   `path:"/api/auth/register" method:"post" tags:"认证" summary:"用户注册"`
	Username string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"` // 用户名
	Password string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"`   // 密码
	Email    string `json:"email" v:"email#邮箱格式不正确"`                                // 邮箱
	Phone    string `json:"phone"`                                                  // 手机号
}

// RegisterRes 用户注册响应结构体
type RegisterRes struct {
	Id uint `json:"id"` // 新注册用户ID
}

// Register 用户注册接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含用户ID或错误信息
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

// LogoutReq 用户退出请求结构体
type LogoutReq struct {
	g.Meta `path:"/api/auth/logout" method:"post" tags:"认证" summary:"用户退出"`
}

// Logout 用户退出接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，表示退出成功
func (c *Controller) Logout(r *ghttp.Request) {
	r.Response.WriteJson(g.Map{
		"code": 200,
		"msg":  "退出成功",
		"data": nil,
	})
}

// RefreshTokenReq Token刷新请求结构体
type RefreshTokenReq struct {
	g.Meta `path:"/api/auth/refresh" method:"post" tags:"认证" summary:"刷新token"`
	Token  string `json:"token" v:"required#token不能为空"` // 待刷新的token
}

// RefreshToken Token刷新接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含新token或错误信息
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
