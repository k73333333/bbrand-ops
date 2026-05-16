/*
 * @Description: 角色模块控制器，处理角色的CRUD操作
 * @Author: 
 * @Date: 
 */
package role

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 角色控制器结构体
type Controller struct{}

// New 创建角色控制器实例
// @return 返回角色控制器指针
func New() *Controller {
	return &Controller{}
}

// ListReq 获取角色列表请求结构体
type ListReq struct {
	g.Meta `path:"/api/admin/role/list" method:"get" tags:"角色管理" summary:"获取角色列表"`
}

// List 获取角色列表接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含角色列表或错误信息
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

// InfoReq 获取角色信息请求结构体
type InfoReq struct {
	g.Meta `path:"/api/admin/role/info/{id}" method:"get" tags:"角色管理" summary:"获取角色信息"`
	Id     uint `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"` // 角色ID
}

// Info 获取角色信息接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含角色详情或错误信息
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

// CreateReq 创建角色请求结构体
type CreateReq struct {
	g.Meta       `path:"/api/admin/role/create" method:"post" tags:"角色管理" summary:"创建角色"`
	Name         string `json:"name" v:"required|length:1,50#角色名称不能为空|角色名称长度在1-50之间"` // 角色名称
	Description  string `json:"description"`                                                      // 角色描述
	Status       int    `json:"status"`                                                             // 状态(0禁用,1启用)
}

// CreateRes 创建角色响应结构体
type CreateRes struct {
	Id uint `json:"id"` // 新创建角色ID
}

// Create 创建角色接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含角色ID或错误信息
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

// UpdateReq 更新角色请求结构体
type UpdateReq struct {
	g.Meta       `path:"/api/admin/role/update/{id}" method:"put" tags:"角色管理" summary:"更新角色"`
	Id           uint   `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"`         // 角色ID
	Name         string `json:"name" v:"length:1,50#角色名称长度在1-50之间"`               // 角色名称
	Description  string `json:"description"`                                              // 角色描述
	Status       int    `json:"status"`                                                 // 状态(0禁用,1启用)
}

// Update 更新角色接口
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

// DeleteReq 删除角色请求结构体
type DeleteReq struct {
	g.Meta `path:"/api/admin/role/delete/{id}" method:"delete" tags:"角色管理" summary:"删除角色"`
	Id     uint `json:"id" v:"required|min:1#角色ID不能为空|角色ID最小为1"` // 角色ID
}

// Delete 删除角色接口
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