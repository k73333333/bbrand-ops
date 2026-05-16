/*
 * @Description: 分类服务模块，处理商品分类的数据库操作和业务逻辑
 */
package category

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// CategoryInfo 分类信息结构体
type CategoryInfo struct {
	Id        uint           `json:"id"`         // 分类ID
	ParentId  uint           `json:"parent_id"`  // 父级ID
	Name      string         `json:"name"`       // 分类名称
	Level     int            `json:"level"`      // 层级(1,2,3)
	Sort      int            `json:"sort"`       // 排序
	Status    int            `json:"status"`     // 状态：0-禁用，1-启用
	DealerId  uint           `json:"dealer_id"`  // 绑定的经销商ID，0为无限制
	CreatedAt time.Time      `json:"created_at"` // 创建时间
	UpdatedAt time.Time      `json:"updated_at"` // 更新时间
	Children  []CategoryInfo `json:"children"`   // 子分类列表
}

type Service struct{}

func New() *Service {
	return &Service{}
}

// buildTree 构建分类树
func buildTree(list []CategoryInfo, parentId uint) []CategoryInfo {
	var tree []CategoryInfo
	for _, v := range list {
		if v.ParentId == parentId {
			v.Children = buildTree(list, v.Id)
			tree = append(tree, v)
		}
	}
	return tree
}

// Tree 获取分类树
func (s *Service) Tree() ([]CategoryInfo, error) {
	var list []CategoryInfo
	// 按sort升序排序
	err := g.DB().Model("category").Order("sort ASC, id ASC").Scan(&list)
	if err != nil {
		return nil, err
	}
	return buildTree(list, 0), nil
}

// Create 创建分类
func (s *Service) Create(parentId uint, name string, level, sort, status int, dealerId uint) (uint, error) {
	result, err := g.DB().Model("category").Insert(g.Map{
		"parent_id":  parentId,
		"name":       name,
		"level":      level,
		"sort":       sort,
		"status":     status,
		"dealer_id":  dealerId,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	})
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// Update 更新分类
func (s *Service) Update(id uint, parentId uint, name string, level, sort, status int, dealerId uint) error {
	data := g.Map{
		"parent_id":  parentId,
		"name":       name,
		"level":      level,
		"sort":       sort,
		"status":     status,
		"dealer_id":  dealerId,
		"updated_at": time.Now(),
	}
	_, err := g.DB().Model("category").Where("id = ?", id).Update(data)
	return err
}

// Delete 删除分类
func (s *Service) Delete(id uint) error {
	// 检查是否有子分类
	count, err := g.DB().Model("category").Where("parent_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该分类下有子分类，无法删除")
	}

	// 检查是否有商品关联 (可选，等商品模块开发后可完善)
	productCount, err := g.DB().Model("product").Where("category_id = ?", id).Count()
	if err == nil && productCount > 0 {
		return errors.New("该分类下有商品，无法删除")
	}

	_, err = g.DB().Model("category").Where("id = ?", id).Delete()
	return err
}

// DragSort 拖拽排序
type SortItem struct {
	Id   uint `json:"id"`
	Sort int  `json:"sort"`
}

// Sort 更新排序
func (s *Service) Sort(ctx g.Ctx, items []SortItem) error {
	// 使用事务处理批量更新排序
	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		for _, item := range items {
			_, err := tx.Model("category").Where("id = ?", item.Id).Update(g.Map{
				"sort":       item.Sort,
				"updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}
