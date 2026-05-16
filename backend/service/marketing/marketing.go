/*
 * @Description: 营销活动服务模块
 */
package marketing

import (
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type CampaignInfo struct {
	Id        uint      `json:"id"`
	Name      string    `json:"name"`
	Type      int       `json:"type"` // 1-满减, 2-折扣, 3-赠品, 4-套餐, 5-分销佣金
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Rules     string    `json:"rules"` // JSON 配置
	Status    int       `json:"status"` // 0-未开始, 1-进行中, 2-已结束
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) List(page, size int, keyword string, status int) ([]CampaignInfo, int, error) {
	var list []CampaignInfo
	query := g.DB().Model("campaign")
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if status >= 0 {
		query = query.Where("status = ?", status)
	}

	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	err = query.Page(page, size).Order("id DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) Create(name string, campaignType int, startTime, endTime string, rules interface{}) (uint, error) {
	rulesJson, _ := json.Marshal(rules)
	sTime, _ := time.Parse("2006-01-02 15:04:05", startTime)
	eTime, _ := time.Parse("2006-01-02 15:04:05", endTime)
	
	status := 0
	now := time.Now()
	if now.After(sTime) && now.Before(eTime) {
		status = 1
	} else if now.After(eTime) {
		status = 2
	}

	res, err := g.DB().Model("campaign").Insert(g.Map{
		"name":       name,
		"type":       campaignType,
		"start_time": sTime,
		"end_time":   eTime,
		"rules":      string(rulesJson),
		"status":     status,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	})
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return uint(id), err
}

func (s *Service) Update(id uint, name string, campaignType int, startTime, endTime string, rules interface{}) error {
	rulesJson, _ := json.Marshal(rules)
	sTime, _ := time.Parse("2006-01-02 15:04:05", startTime)
	eTime, _ := time.Parse("2006-01-02 15:04:05", endTime)
	
	status := 0
	now := time.Now()
	if now.After(sTime) && now.Before(eTime) {
		status = 1
	} else if now.After(eTime) {
		status = 2
	}

	_, err := g.DB().Model("campaign").Where("id = ?", id).Update(g.Map{
		"name":       name,
		"type":       campaignType,
		"start_time": sTime,
		"end_time":   eTime,
		"rules":      string(rulesJson),
		"status":     status,
		"updated_at": time.Now(),
	})
	return err
}

func (s *Service) Delete(id uint) error {
	_, err := g.DB().Model("campaign").Where("id = ?", id).Delete()
	return err
}
