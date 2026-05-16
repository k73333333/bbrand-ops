/*
 * @Description: 用户模块控制器，处理用户的CRUD操作和角色分配
 * @Author: 
 * @Date: 
 */
package user

import (
	"bbrand-backend/service"
	userService "bbrand-backend/service/user"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 用户控制器结构体
type Controller struct{}

// New 创建用户控制器实例
// @return 返回用户控制器指针
func New() *Controller {
	return &Controller{}
}

// ListReq 获取用户列表请求结构体
type ListReq struct {
	g.Meta   `path:"/api/admin/user/list" method:"get" tags:"用户管理" summary:"获取用户列表"`
	Page     int    `json:"page" v:"min:1#页码最小为1"`                    // 页码
	Size     int    `json:"size" v:"min:1|max:100#每页数量最小为1|每页数量最大为100"` // 每页数量
	Keyword  string `json:"keyword"`                                      // 搜索关键词
}

// ListRes 获取用户列表响应结构体
type ListRes struct {
	List    []userService.UserInfo `json:"list"`  // 用户列表
	Total   int                    `json:"total"` // 总记录数
}

// List 获取用户列表接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含用户列表和总数或错误信息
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

// InfoReq 获取用户信息请求结构体
type InfoReq struct {
	g.Meta `path:"/api/admin/user/info/{id}" method:"get" tags:"用户管理" summary:"获取用户信息"`
	Id     uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"` // 用户ID
}

// Info 获取用户信息接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含用户详情或错误信息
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

// CreateReq 创建用户请求结构体
type CreateReq struct {
	g.Meta    `path:"/api/admin/user/create" method:"post" tags:"用户管理" summary:"创建用户"`
	Username  string `json:"username" v:"required|length:3,50#用户名不能为空|用户名长度在3-50之间"` // 用户名
	Password  string `json:"password" v:"required|length:6,50#密码不能为空|密码长度在6-50之间"` // 密码
	Email     string `json:"email" v:"email#邮箱格式不正确"`                                       // 邮箱
	Phone     string `json:"phone"`                                                               // 手机号
	RoleId    uint   `json:"role_id"`                                                            // 角色ID
	Status    int    `json:"status"`                                                               // 状态(0禁用,1启用)
}

// CreateRes 创建用户响应结构体
type CreateRes struct {
	Id uint `json:"id"` // 新创建用户ID
}

// Create 创建用户接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含用户ID或错误信息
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

// UpdateReq 更新用户请求结构体
type UpdateReq struct {
	g.Meta    `path:"/api/admin/user/update/{id}" method:"put" tags:"用户管理" summary:"更新用户"`
	Id        uint   `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`         // 用户ID
	Username  string `json:"username" v:"length:3,50#用户名长度在3-50之间"`               // 用户名
	Password  string `json:"password" v:"length:6,50#密码长度在6-50之间"`               // 密码
	Email     string `json:"email" v:"email#邮箱格式不正确"`                             // 邮箱
	Phone     string `json:"phone"`                                                   // 手机号
	RoleId    uint   `json:"role_id"`                                                // 角色ID
	Status    int    `json:"status"`                                                 // 状态(0禁用,1启用)
}

// Update 更新用户接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，表示更新成功或失败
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

// DeleteReq 删除用户请求结构体
type DeleteReq struct {
	g.Meta `path:"/api/admin/user/delete/{id}" method:"delete" tags:"用户管理" summary:"删除用户"`
	Id     uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"` // 用户ID
}

// Delete 删除用户接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，表示删除成功或失败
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

// AssignRoleReq 分配角色请求结构体
type AssignRoleReq struct {
	g.Meta  `path:"/api/admin/user/role/{id}" method:"post" tags:"用户管理" summary:"分配角色"`
	Id      uint `json:"id" v:"required|min:1#用户ID不能为空|用户ID最小为1"`   // 用户ID
	RoleId  uint `json:"role_id" v:"required|min:1#角色ID不能为空|角色ID最小为1"` // 角色ID
}

// AssignRole 分配角色接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，表示分配成功或失败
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