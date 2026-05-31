/*
 * @Description: 经销商服务模块，处理经销商相关的业务逻辑
 */
package distributor

import (
	"errors"
	"time"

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
func (s *Service) List(page, size int, keyword string, status int, parentId int) ([]map[string]interface{}, int, error) {
	m := g.DB().Model("dealer")
	if keyword != "" {
		m = m.Where("name like ? OR phone like ? OR contact like ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status > 0 {
		m = m.Where("status = ?", status)
	}

	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}

	// 查询数据
	all, err := m.Page(page, size).Order("id DESC").All()
	if err != nil {
		return nil, 0, err
	}
	list := all.List()

	// 字段映射：将数据库字段映射到前端字段
	result := make([]map[string]interface{}, len(list))
	for i, item := range list {
		// 打印数据库返回的原始数据，用于排查字段名不匹配问题
		g.Log().Debugf(g.DB().GetCtx(), "Database item [%d]: %+v", i, item)

		mapped := map[string]interface{}{
			"id":             getMapValue(item, "id", "Id", "ID"),
			"company_name":   getMapValue(item, "name", "Name", "company_name", "CompanyName"),
			"short_name":     getMapValue(item, "short_name", "shortName", "ShortName"),
			"contact_person": getMapValue(item, "contact", "Contact", "contact_person", "ContactPerson"),
			"contact_phone":  getMapValue(item, "phone", "Phone", "contact_phone", "ContactPhone"),
			"email":          getMapValue(item, "email", "Email"),
			"address":        getMapValue(item, "address", "Address"),
			"province":       getMapValue(item, "province", "Province"),
			"city":           getMapValue(item, "city", "City"),
			"district":       getMapValue(item, "district", "District"),
			"level_id":       getMapValue(item, "level", "Level", "level_id", "LevelId"),
			"status":         getMapValue(item, "status", "Status"),
			"user_id":        getMapValue(item, "user_id", "userId", "UserId"),
			"created_at":     getMapValue(item, "created_at", "createdAt", "CreatedAt"),
			"updated_at":     getMapValue(item, "updated_at", "updatedAt", "UpdatedAt"),
		}
		result[i] = mapped
	}

	return result, total, nil
}

// getMapValue 尝试从map中获取值，尝试多个可能的key
func getMapValue(m map[string]interface{}, keys ...string) interface{} {
	for _, key := range keys {
		if val, ok := m[key]; ok {
			return val
		}
	}
	return nil
}

// Create 创建经销商
func (s *Service) Create(data g.Map) (uint, error) {
	// 提取公司名称用于检查
	companyName := getStringValue(data, "company_name")
	if companyName == "" {
		return 0, errors.New("公司名称不能为空")
	}

	// 检查名称是否已存在
	count, err := g.DB().Model("dealer").Where("name = ?", companyName).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("经销商名称已存在")
	}

	// 构建插入数据
	dbData := g.Map{}
	addField(dbData, "name", data, "company_name")
	addField(dbData, "short_name", data, "short_name")
	addField(dbData, "contact", data, "contact_person")
	addField(dbData, "phone", data, "contact_phone")
	addField(dbData, "email", data, "email")
	addField(dbData, "address", data, "address")
	addField(dbData, "province", data, "province")
	addField(dbData, "city", data, "city")
	addField(dbData, "district", data, "district")
	addIntField(dbData, "level", data, "level_id")
	addIntField(dbData, "status", data, "status")
	addIntField(dbData, "user_id", data, "user_id")

	dbData["created_at"] = time.Now()
	dbData["updated_at"] = time.Now()

	result, err := g.DB().Model("dealer").Insert(dbData)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// getStringValue 安全获取字符串值
func getStringValue(data g.Map, key string) string {
	if val, ok := data[key]; ok && val != nil {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

// addField 添加字符串字段（如果值存在且非空）
func addField(dbData g.Map, dbKey string, data g.Map, srcKey string) {
	if val, ok := data[srcKey]; ok && val != nil {
		if str, ok := val.(string); ok && str != "" {
			dbData[dbKey] = str
		}
	}
}

// addIntField 添加整数字段（如果值存在且非零）
func addIntField(dbData g.Map, dbKey string, data g.Map, srcKey string) {
	if val, ok := data[srcKey]; ok && val != nil {
		switch v := val.(type) {
		case int:
			if v != 0 {
				dbData[dbKey] = v
			}
		case uint:
			if v != 0 {
				dbData[dbKey] = v
			}
		case int64:
			if v != 0 {
				dbData[dbKey] = v
			}
		case uint64:
			if v != 0 {
				dbData[dbKey] = v
			}
		}
	}
}

// Update 更新经销商信息
func (s *Service) Update(id uint, data g.Map) error {
	// 检查是否存在
	count, err := g.DB().Model("dealer").Where("id = ?", id).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("经销商不存在")
	}

	// 字段映射：将前端字段映射到数据库字段
	dbData := g.Map{}
	if name, ok := data["company_name"]; ok {
		dbData["name"] = name
	}
	if shortName, ok := data["short_name"]; ok {
		dbData["short_name"] = shortName
	}
	if contact, ok := data["contact_person"]; ok {
		dbData["contact"] = contact
	}
	if phone, ok := data["contact_phone"]; ok {
		dbData["phone"] = phone
	}
	if email, ok := data["email"]; ok {
		dbData["email"] = email
	}
	if address, ok := data["address"]; ok {
		dbData["address"] = address
	}
	if province, ok := data["province"]; ok {
		dbData["province"] = province
	}
	if city, ok := data["city"]; ok {
		dbData["city"] = city
	}
	if district, ok := data["district"]; ok {
		dbData["district"] = district
	}
	if level, ok := data["level_id"]; ok {
		dbData["level"] = level
	}
	if status, ok := data["status"]; ok {
		dbData["status"] = status
	}

	if len(dbData) == 0 {
		return errors.New("没有要更新的字段")
	}

	dbData["updated_at"] = time.Now()
	_, err = g.DB().Model("dealer").Where("id = ?", id).Update(dbData)
	return err
}

// UpdateStatus 更新经销商状态
func (s *Service) UpdateStatus(id uint, status int) error {
	_, err := g.DB().Model("dealer").Where("id = ?", id).Update(g.Map{
		"status":     status,
		"updated_at": time.Now(),
	})
	return err
}

// Delete 删除经销商
func (s *Service) Delete(id uint) error {
	// 检查是否存在
	count, err := g.DB().Model("dealer").Where("id = ?", id).Count()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("经销商不存在")
	}

	_, err = g.DB().Model("dealer").Where("id = ?", id).Delete()
	return err
}
