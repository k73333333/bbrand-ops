/*
 * @Description: 角色服务模块，处理角色的CRUD操作
 * @Author: 
 * @Date: 
 */
package role

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// RoleInfo 角色信息结构体
// 用于存储角色的基本信息
type RoleInfo struct {
	Id          uint      `json:"id"`          // 角色ID，主键
	Name        string    `json:"name"`        // 角色名称
	Description string    `json:"description"` // 角色描述
	Status      int       `json:"status"`      // 状态：0-禁用，1-启用
	CreatedAt   time.Time `json:"created_at"`  // 创建时间
	UpdatedAt   time.Time `json:"updated_at"`  // 更新时间
}

// Service 角色服务结构体
// 封装所有角色相关的业务方法
type Service struct{}

// New 创建角色服务实例
// @return 返回角色服务指针
func New() *Service {
	return &Service{}
}

// List 获取角色列表
// 获取所有角色信息，按ID升序排列
// @return []RoleInfo 角色列表
// @return error 错误信息
func (s *Service) List() ([]RoleInfo, error) {
	var list []RoleInfo
	err := g.DB().Model("role").Order("id ASC").Scan(&list)
	return list, err
}

// Info 获取角色详情
// 根据角色ID获取角色详细信息
// @param id 角色ID
// @return *RoleInfo 角色信息指针
// @return error 错误信息
func (s *Service) Info(id uint) (*RoleInfo, error) {
	var role RoleInfo
	_, err := g.DB().Model("role").Where("id = ?", id).One(&role)
	if err != nil {
		return nil, err
	}
	if role.Id == 0 {
		return nil, errors.New("角色不存在")
	}
	return &role, nil
}

// Create 创建角色
// 创建新的角色记录
// @param name 角色名称
// @param description 角色描述
// @param status 角色状态（0禁用，1启用）
// @return uint 新创建角色ID
// @return error 错误信息
func (s *Service) Create(name, description string, status int) (uint, error) {
	// 检查角色名称是否已存在
	count, err := g.DB().Model("role").Where("name = ?", name).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("角色名称已存在")
	}
	
	// 插入角色记录
	result, err := g.DB().Model("role").Insert(g.Map{
		"name":        name,
		"description": description,
		"status":      status,
		"created_at":  time.Now(),
		"updated_at":  time.Now(),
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

// Update 更新角色信息
// 更新指定角色的信息，支持部分字段更新
// @param id 角色ID
// @param name 角色名称（为空则不更新）
// @param description 角色描述（为空则不更新）
// @param status 角色状态（为负数则不更新）
// @return error 错误信息
func (s *Service) Update(id uint, name, description string, status int) error {
	data := g.Map{}
	if name != "" {
		data["name"] = name
	}
	if description != "" {
		data["description"] = description
	}
	if status >= 0 {
		data["status"] = status
	}
	data["updated_at"] = time.Now()
	
	// 检查是否有需要更新的字段（至少应该有updated_at）
	if len(data) == 1 {
		return errors.New("没有需要更新的字段")
	}
	
	// 执行更新操作
	_, err := g.DB().Model("role").Where("id = ?", id).Update(data)
	return err
}

// Delete 删除角色
// 根据角色ID删除角色记录
// 注意：如果该角色下存在用户，则不允许删除
// @param id 角色ID
// @return error 错误信息
func (s *Service) Delete(id uint) error {
	// 检查该角色下是否存在用户
	count, err := g.DB().Model("user").Where("role_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该角色下存在用户，无法删除")
	}
	
	// 执行删除操作
	_, err = g.DB().Model("role").Where("id = ?", id).Delete()
	return err
}