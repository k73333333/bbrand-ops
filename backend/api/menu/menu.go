/*
 * @Description: 菜单模块控制器，处理菜单的CRUD操作和树形结构获取
 * @Author: 
 * @Date: 
 */
package menu

import (
	"bbrand-backend/service"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

// Controller 菜单控制器结构体
type Controller struct{}

// New 创建菜单控制器实例
// @return 返回菜单控制器指针
func New() *Controller {
	return &Controller{}
}

// TreeReq 获取菜单树请求结构体
type TreeReq struct {
	g.Meta  `path:"/api/admin/menu/tree" method:"get" tags:"菜单管理" summary:"获取菜单树"`
	RoleId  uint   `json:"role_id"` // 角色ID，可选，用于获取角色权限内的菜单
	Keyword string `json:"keyword"` // 搜索关键字，可选
}

// Tree 获取菜单树接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含菜单树数据或错误信息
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

	roleId := req.RoleId
	if roleId == 0 {
		roleId = r.GetCtxVar("roleId").Uint()
	}

	tree, err := service.Menu.Tree(roleId, req.Keyword)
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

// ListReq 获取菜单列表请求结构体
type ListReq struct {
	g.Meta `path:"/api/admin/menu/list" method:"get" tags:"菜单管理" summary:"获取菜单列表"`
}

// List 获取菜单列表接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含菜单列表或错误信息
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

// InfoReq 获取菜单信息请求结构体
type InfoReq struct {
	g.Meta `path:"/api/admin/menu/info/{id}" method:"get" tags:"菜单管理" summary:"获取菜单信息"`
	Id     uint `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"` // 菜单ID
}

// Info 获取菜单信息接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含菜单详情或错误信息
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

// CreateReq 创建菜单请求结构体
type CreateReq struct {
	g.Meta      `path:"/api/admin/menu/create" method:"post" tags:"菜单管理" summary:"创建菜单"`
	ParentId    uint   `json:"parent_id"`           // 父菜单ID
	Name        string `json:"name" v:"required|length:1,50#菜单名称不能为空|菜单名称长度在1-50之间"` // 菜单名称
	Path        string `json:"path"`                // 路由路径
	Component   string `json:"component"`           // 组件路径
	Icon        string `json:"icon"`                // 图标
	Sort        int    `json:"sort"`                // 排序号
	Status      int    `json:"status"`              // 状态(0禁用,1启用)
	IsMenu      int    `json:"is_menu"`             // 是否菜单(0按钮,1菜单)
	Permission  string `json:"permission"`          // 权限标识
}

// CreateRes 创建菜单响应结构体
type CreateRes struct {
	Id uint `json:"id"` // 新创建菜单ID
}

// Create 创建菜单接口
// @param r HTTP请求对象
// @return 返回JSON格式响应，包含菜单ID或错误信息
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

// UpdateReq 更新菜单请求结构体
type UpdateReq struct {
	g.Meta      `path:"/api/admin/menu/update/{id}" method:"put" tags:"菜单管理" summary:"更新菜单"`
	Id          uint   `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"`         // 菜单ID
	ParentId    uint   `json:"parent_id"`                                              // 父菜单ID
	Name        string `json:"name" v:"length:1,50#菜单名称长度在1-50之间"`               // 菜单名称
	Path        string `json:"path"`                                                   // 路由路径
	Component   string `json:"component"`                                              // 组件路径
	Icon        string `json:"icon"`                                                   // 图标
	Sort        int    `json:"sort"`                                                   // 排序号
	Status      int    `json:"status"`                                                 // 状态(0禁用,1启用)
	IsMenu      int    `json:"is_menu"`                                                // 是否菜单(0按钮,1菜单)
	Permission  string `json:"permission"`                                             // 权限标识
}

// Update 更新菜单接口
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

// DeleteReq 删除菜单请求结构体
type DeleteReq struct {
	g.Meta `path:"/api/admin/menu/delete/{id}" method:"delete" tags:"菜单管理" summary:"删除菜单"`
	Id     uint `json:"id" v:"required|min:1#菜单ID不能为空|菜单ID最小为1"` // 菜单ID
}

// Delete 删除菜单接口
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
