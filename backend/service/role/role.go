package role

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type RoleInfo struct {
	Id          uint      `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) List() ([]RoleInfo, error) {
	var list []RoleInfo
	err := g.DB().Model("role").Order("id ASC").Scan(&list)
	return list, err
}

func (s *Service) Info(id uint) (*RoleInfo, error) {
	var role RoleInfo
	err := g.DB().Model("role").Where("id = ?", id).One(&role)
	if err != nil {
		return nil, err
	}
	if role.Id == 0 {
		return nil, errors.New("角色不存在")
	}
	return &role, nil
}

func (s *Service) Create(name, description string, status int) (uint, error) {
	count, err := g.DB().Model("role").Where("name = ?", name).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("角色名称已存在")
	}
	
	result, err := g.DB().Model("role").Insert(g.Map{
		"name":        name,
		"description": description,
		"status":      status,
		"created_at":  g.Time(),
		"updated_at":  g.Time(),
	})
	if err != nil {
		return 0, err
	}
	
	return result.LastInsertId(), nil
}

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
	data["updated_at"] = g.Time()
	
	if len(data) == 1 {
		return errors.New("没有需要更新的字段")
	}
	
	_, err := g.DB().Model("role").Where("id = ?", id).Update(data)
	return err
}

func (s *Service) Delete(id uint) error {
	count, err := g.DB().Model("user").Where("role_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该角色下存在用户，无法删除")
	}
	
	_, err = g.DB().Model("role").Where("id = ?", id).Delete()
	return err
}
