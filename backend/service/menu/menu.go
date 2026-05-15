package menu

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type MenuInfo struct {
	Id         uint      `json:"id"`
	ParentId   uint      `json:"parent_id"`
	Name       string    `json:"name"`
	Path       string    `json:"path"`
	Component  string    `json:"component"`
	Icon       string    `json:"icon"`
	Sort       int       `json:"sort"`
	Status     int       `json:"status"`
	IsMenu     int       `json:"is_menu"`
	Permission string    `json:"permission"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	Children   []*MenuInfo `json:"children"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Tree(roleId uint) ([]*MenuInfo, error) {
	var list []*MenuInfo
	query := g.DB().Model("menu").Order("sort ASC")
	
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
	
	err := query.Scan(&list)
	if err != nil {
		return nil, err
	}
	
	return s.buildTree(list, 0), nil
}

func (s *Service) getRoleMenuIds(roleId uint) ([]uint, error) {
	var ids []uint
	err := g.DB().Model("role_menu").Where("role_id = ?", roleId).Fields("menu_id").Scan(&ids)
	return ids, err
}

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

func (s *Service) List() ([]MenuInfo, error) {
	var list []MenuInfo
	err := g.DB().Model("menu").Order("parent_id ASC, sort ASC").Scan(&list)
	return list, err
}

func (s *Service) Info(id uint) (*MenuInfo, error) {
	var menu MenuInfo
	err := g.DB().Model("menu").Where("id = ?", id).One(&menu)
	if err != nil {
		return nil, err
	}
	if menu.Id == 0 {
		return nil, errors.New("菜单不存在")
	}
	return &menu, nil
}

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
		"created_at": g.Time(),
		"updated_at": g.Time(),
	})
	if err != nil {
		return 0, err
	}
	
	return result.LastInsertId(), nil
}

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
	data["updated_at"] = g.Time()
	
	_, err := g.DB().Model("menu").Where("id = ?", id).Update(data)
	return err
}

func (s *Service) Delete(id uint) error {
	count, err := g.DB().Model("menu").Where("parent_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("存在子菜单，无法删除")
	}
	
	_, err = g.DB().Model("menu").Where("id = ?", id).Delete()
	if err != nil {
		return err
	}
	
	_, err = g.DB().Model("role_menu").Where("menu_id = ?", id).Delete()
	return err
}
