/*
 * @Description: 菜单服务模块，处理菜单的CRUD操作和树形结构生成
 * @Author: 
 * @Date: 
 */
package menu

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// MenuInfo 菜单信息结构体
// 用于存储菜单的基本信息，支持树形结构
type MenuInfo struct {
	Id         uint        `json:"id"`         // 菜单ID，主键
	ParentId   uint        `json:"parent_id"`   // 父菜单ID（0表示顶级菜单）
	Name       string      `json:"name"`       // 菜单名称
	Path       string      `json:"path"`       // 路由路径
	Component  string      `json:"component"`  // 组件路径
	Icon       string      `json:"icon"`       // 图标名称
	Sort       int         `json:"sort"`       // 排序号
	Status     int         `json:"status"`     // 状态：0-禁用，1-启用
	IsMenu     int         `json:"is_menu"`    // 是否菜单：0-按钮，1-菜单
	Permission string      `json:"permission"` // 权限标识
	CreatedAt  time.Time   `json:"created_at"` // 创建时间
	UpdatedAt  time.Time   `json:"updated_at"` // 更新时间
	Children   []*MenuInfo `json:"children"`   // 子菜单列表（树形结构）
}

// Service 菜单服务结构体
// 封装所有菜单相关的业务方法
type Service struct{}

// New 创建菜单服务实例
// @return 返回菜单服务指针
func New() *Service {
	return &Service{}
}

// Tree 获取菜单树结构
// 根据角色ID获取有权限的菜单树形结构，如果roleId为0则获取所有菜单
// @param roleId 角色ID（可选，为0时获取所有菜单）
// @param keyword 搜索关键字（可选）
// @return []*MenuInfo 菜单树列表
// @return error 错误信息
func (s *Service) Tree(roleId uint, keyword string) ([]*MenuInfo, error) {
	var list []*MenuInfo
	query := g.DB().Model("menu").Order("sort ASC")

	// 如果指定了角色ID，获取该角色有权限的菜单
	if roleId > 0 {
		menuIds, err := s.getRoleMenuIds(roleId)
		if err != nil {
			return nil, err
		}
		if len(menuIds) > 0 {
			query = query.Where("id IN (?)", menuIds)
		} else {
			return []*MenuInfo{}, nil
		}
	}

	// 如果有搜索关键字，按名称模糊查询
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	// 查询菜单列表
	err := query.Scan(&list)
	if err != nil {
		return nil, err
	}

	// 如果进行了关键字过滤，可能需要返回符合条件的节点及其父节点，或者简单返回平铺结果
	// 这里为了简单，如果带关键字搜索且没有层级要求，可以直接返回过滤后的列表
	if keyword != "" {
		return list, nil
	}

	// 构建树形结构
	return s.buildTree(list, 0), nil
}

// getRoleMenuIds 获取角色拥有的菜单ID列表
// @param roleId 角色ID
// @return []uint 菜单ID列表
// @return error 错误信息
func (s *Service) getRoleMenuIds(roleId uint) ([]uint, error) {
	var ids []uint
	err := g.DB().Model("role_menu").Where("role_id = ?", roleId).Fields("menu_id").Scan(&ids)
	return ids, err
}

// buildTree 递归构建菜单树形结构
// @param list 菜单列表
// @param parentId 父菜单ID
// @return []*MenuInfo 子菜单列表
func (s *Service) buildTree(list []*MenuInfo, parentId uint) []*MenuInfo {
	var result []*MenuInfo
	for _, item := range list {
		if item.ParentId == parentId {
			item.Children = s.buildTree(list, item.Id)
			result = append(result, item)
		}
	}
	return result
}

// List 获取菜单列表（平铺）
// 获取所有菜单信息，按父菜单ID和排序号升序排列
// @return []MenuInfo 菜单列表
// @return error 错误信息
func (s *Service) List() ([]MenuInfo, error) {
	var list []MenuInfo
	err := g.DB().Model("menu").Order("parent_id ASC, sort ASC").Scan(&list)
	return list, err
}

// Info 获取菜单详情
// 根据菜单ID获取菜单详细信息
// @param id 菜单ID
// @return *MenuInfo 菜单信息指针
// @return error 错误信息
func (s *Service) Info(id uint) (*MenuInfo, error) {
	var menu MenuInfo
	_, err := g.DB().Model("menu").Where("id = ?", id).One(&menu)
	if err != nil {
		return nil, err
	}
	if menu.Id == 0 {
		return nil, errors.New("菜单不存在")
	}
	return &menu, nil
}

// Create 创建菜单
// 创建新的菜单记录
// @param parentId 父菜单ID
// @param name 菜单名称
// @param path 路由路径
// @param component 组件路径
// @param icon 图标名称
// @param sort 排序号
// @param status 状态（0禁用，1启用）
// @param isMenu 是否菜单（0按钮，1菜单）
// @param permission 权限标识
// @return uint 新创建菜单ID
// @return error 错误信息
func (s *Service) Create(parentId uint, name, path, component, icon string, sort, status, isMenu int, permission string) (uint, error) {
	result, err := g.DB().Model("menu").Insert(g.Map{
		"parent_id":  parentId,
		"name":       name,
		"path":       path,
		"component":  component,
		"icon":       icon,
		"sort":       sort,
		"status":     status,
		"is_menu":    isMenu,
		"permission": permission,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	})
	if err != nil {
		return 0, err
	}

	// 获取自增ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// Update 更新菜单信息
// 更新指定菜单的信息
// @param id 菜单ID
// @param parentId 父菜单ID
// @param name 菜单名称（为空则不更新）
// @param path 路由路径（为空则不更新）
// @param component 组件路径（为空则不更新）
// @param icon 图标名称（为空则不更新）
// @param sort 排序号（为负数则不更新）
// @param status 状态（为负数则不更新）
// @param isMenu 是否菜单（为负数则不更新）
// @param permission 权限标识（为空则不更新）
// @return error 错误信息
func (s *Service) Update(id uint, parentId uint, name, path, component, icon string, sort, status, isMenu int, permission string) error {
	data := g.Map{}
	if name != "" {
		data["name"] = name
	}
	if path != "" {
		data["path"] = path
	}
	if component != "" {
		data["component"] = component
	}
	if icon != "" {
		data["icon"] = icon
	}
	if sort >= 0 {
		data["sort"] = sort
	}
	if status >= 0 {
		data["status"] = status
	}
	if isMenu >= 0 {
		data["is_menu"] = isMenu
	}
	if permission != "" {
		data["permission"] = permission
	}
	data["parent_id"] = parentId
	data["updated_at"] = time.Now()
	
	// 执行更新操作
	_, err := g.DB().Model("menu").Where("id = ?", id).Update(data)
	return err
}

// Delete 删除菜单
// 根据菜单ID删除菜单记录
// 注意：如果存在子菜单，则不允许删除；同时删除关联的角色菜单权限
// @param id 菜单ID
// @return error 错误信息
func (s *Service) Delete(id uint) error {
	// 检查是否存在子菜单
	count, err := g.DB().Model("menu").Where("parent_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("存在子菜单，无法删除")
	}
	
	// 删除菜单记录
	_, err = g.DB().Model("menu").Where("id = ?", id).Delete()
	if err != nil {
		return err
	}
	
	// 删除关联的角色菜单权限
	_, err = g.DB().Model("role_menu").Where("menu_id = ?", id).Delete()
	return err
}