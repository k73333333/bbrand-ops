/*
 * @Description: 价格服务模块，处理商品不同价格体系及调价日志
 */
package price

import (
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type PriceInfo struct {
	Id        uint       `json:"id"`
	SkuId     uint       `json:"sku_id"`
	Type      int        `json:"type"` // 1:零售价, 2:阶梯供货价, 3:活动特价, 4:限时调价
	Price     float64    `json:"price"`
	MinQty    int        `json:"min_qty"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	Status    int        `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type PriceLogInfo struct {
	Id        uint      `json:"id"`
	SkuId     uint      `json:"sku_id"`
	OldPrice  float64   `json:"old_price"`
	NewPrice  float64   `json:"new_price"`
	Type      int       `json:"type"`
	Operator  string    `json:"operator"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

// List 获取价格列表
func (s *Service) List(page, size int, skuId uint, priceType int) ([]PriceInfo, int, error) {
	var list []PriceInfo
	query := g.DB().Model("price")
	if skuId > 0 {
		query = query.Where("sku_id = ?", skuId)
	}
	if priceType > 0 {
		query = query.Where("type = ?", priceType)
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

// SetPrice 设置/调整价格并记录日志
func (s *Service) SetPrice(ctx g.Ctx, skuId uint, priceType int, newPrice float64, minQty int, startTime, endTime *time.Time, operator, reason string) error {
	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		var oldPrice float64 = 0
		var existing PriceInfo
		
		// 查询旧价格 (如果不是阶梯价，通常一个SKU一个类型只有一条生效记录)
		query := tx.Model("price").Where("sku_id = ? AND type = ?", skuId, priceType)
		if priceType == 2 {
			// 阶梯价需要按起订量区分
			query = query.Where("min_qty = ?", minQty)
		}
		err := query.Scan(&existing)
		if err == nil && existing.Id > 0 {
			oldPrice = existing.Price
			// 更新
			_, err = tx.Model("price").Where("id = ?", existing.Id).Update(g.Map{
				"price":      newPrice,
				"start_time": startTime,
				"end_time":   endTime,
				"updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		} else {
			// 新增
			_, err = tx.Model("price").Insert(g.Map{
				"sku_id":     skuId,
				"type":       priceType,
				"price":      newPrice,
				"min_qty":    minQty,
				"start_time": startTime,
				"end_time":   endTime,
				"status":     1,
				"created_at": time.Now(),
				"updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		}

		// 记录调价日志
		_, err = tx.Model("price_log").Insert(g.Map{
			"sku_id":     skuId,
			"old_price":  oldPrice,
			"new_price":  newPrice,
			"type":       priceType,
			"operator":   operator,
			"reason":     reason,
			"created_at": time.Now(),
		})
		return err
	})
}

// LogList 获取调价日志列表
func (s *Service) LogList(page, size int, skuId uint) ([]PriceLogInfo, int, error) {
	var list []PriceLogInfo
	query := g.DB().Model("price_log")
	if skuId > 0 {
		query = query.Where("sku_id = ?", skuId)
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
