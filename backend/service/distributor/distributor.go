/*
 * @Description: 经销商服务模块，处理经销商相关的业务逻辑
 */
package distributor

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/frame/g"
)

// DistributorInfo 经销商信息结构体（用于返回，不包含密码等敏感信息）
type DistributorInfo struct {
	Id             uint      `json:"id"`
	LevelID        uint      `json:"level_id"`
	ParentID       uint      `json:"parent_id"`
	AccountName    string    `json:"account_name"`
	CompanyName    string    `json:"company_name"`
	ContactPerson  string    `json:"contact_person"`
	ContactPhone   string    `json:"contact_phone"`
	Status         int       `json:"status"`           // 1-正常, 2-冻结
	RegionCode     string    `json:"region_code"`      // 所属区域
	AllowedRegions string    `json:"allowed_regions"`  // 允许跨区销售(JSON)
	CanModifyPrice bool      `json:"can_modify_price"` // 是否允许改价
	CanViewCost    bool      `json:"can_view_cost"`    // 是否允许查看成本价
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

// List 获取经销商列表
func (s *Service) List(page, size int, keyword string, status int, parentId int) ([]DistributorInfo, int, error) {
	m := g.DB().Model("distributor")
	if keyword != "" {
		m = m.Where("company_name like ? OR account_name like ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status > 0 {
		m = m.Where("status = ?", status)
	}
	if parentId >= 0 {
		m = m.Where("parent_id = ?", parentId)
	}

	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}

	var list []DistributorInfo
	err = m.Page(page, size).Order("id DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// Create 创建经销商
func (s *Service) Create(data g.Map) (uint, error) {
	// 检查账号是否已存在
	count, err := g.DB().Model("distributor").Where("account_name = ?", data["account_name"]).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("账号名已存在")
	}

	// 密码加密
	pwd, ok := data["password"].(string)
	if !ok || pwd == "" {
		pwd = "123456" // 默认密码
	}
	data["password_hash"] = gmd5.MustEncryptString(pwd)
	delete(data, "password")

	data["created_at"] = time.Now()
	data["updated_at"] = time.Now()

	result, err := g.DB().Model("distributor").Insert(data)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// Update 更新经销商信息
func (s *Service) Update(id uint, data g.Map) error {
	// 检查是否存在
	count, err := g.DB().Model("distributor").Where("id = ?", id).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("经销商不存在")
	}

	if pwd, ok := data["password"].(string); ok && pwd != "" {
		data["password_hash"] = gmd5.MustEncryptString(pwd)
	}
	delete(data, "password")

	data["updated_at"] = time.Now()
	_, err = g.DB().Model("distributor").Where("id = ?", id).Update(data)
	return err
}

// UpdateStatus 更新经销商状态
func (s *Service) UpdateStatus(id uint, status int) error {
	_, err := g.DB().Model("distributor").Where("id = ?", id).Update(g.Map{
		"status":     status,
		"updated_at": time.Now(),
	})
	return err
}

// Delete 删除经销商
func (s *Service) Delete(id uint) error {
	// 检查是否有下级
	count, err := g.DB().Model("distributor").Where("parent_id = ?", id).Count()
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该经销商存在下级，无法删除")
	}

	_, err = g.DB().Model("distributor").Where("id = ?", id).Delete()
	return err
}
