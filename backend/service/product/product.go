/*
 * @Description: 商品服务模块，处理SPU/SKU的数据库操作和业务逻辑
 */
package product

import (
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type SkuInfo struct {
	Id        uint    `json:"id"`
	ProductId uint    `json:"product_id"`
	SkuNo     string  `json:"sku_no"`
	Specs     string  `json:"specs"` // JSON string
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
}

type ProductInfo struct {
	Id            uint      `json:"id"`
	CategoryId    uint      `json:"category_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Content       string    `json:"content"`
	Status        int       `json:"status"`
	IsPresale     bool      `json:"is_presale"`
	PresaleTime   time.Time `json:"presale_time"`
	PurchaseLimit int       `json:"purchase_limit"`
	Tags          string    `json:"tags"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Skus          []SkuInfo `json:"skus"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) List(page, size int, keyword string, categoryId uint) ([]ProductInfo, int, error) {
	var list []ProductInfo
	query := g.DB().Model("product")
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}
	if categoryId > 0 {
		query = query.Where("category_id = ?", categoryId)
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

func (s *Service) Info(id uint) (*ProductInfo, error) {
	var product ProductInfo
	err := g.DB().Model("product").Where("id = ?", id).Scan(&product)
	if err != nil {
		return nil, err
	}
	// 查询SKU
	err = g.DB().Model("product_sku").Where("product_id = ?", id).Scan(&product.Skus)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

type CreateSkuInput struct {
	SkuNo string      `json:"sku_no"`
	Specs interface{} `json:"specs"` // Can be map
	Price float64     `json:"price"`
	Stock int         `json:"stock"`
}

func (s *Service) Create(ctx g.Ctx, categoryId uint, name, description, content string, status int, isPresale bool, presaleTime string, purchaseLimit int, tags string, skus []CreateSkuInput) (uint, error) {
	var productId uint

	// 解析预售时间
	var pTime time.Time
	if presaleTime != "" {
		pTime, _ = time.Parse("2006-01-02 15:04:05", presaleTime)
	}

	err := g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		// 1. 创建SPU
		res, err := tx.Model("product").Insert(g.Map{
			"category_id":    categoryId,
			"name":           name,
			"description":    description,
			"content":        content,
			"status":         status,
			"is_presale":     isPresale,
			"presale_time":   pTime,
			"purchase_limit": purchaseLimit,
			"tags":           tags,
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		})
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		productId = uint(id)

		// 2. 创建SKU
		for _, sku := range skus {
			specsJson, _ := json.Marshal(sku.Specs)
			_, err = tx.Model("product_sku").Insert(g.Map{
				"product_id": productId,
				"sku_no":     sku.SkuNo,
				"specs":      string(specsJson),
				"price":      sku.Price,
				"stock":      sku.Stock,
				"created_at": time.Now(),
				"updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return productId, err
}

func (s *Service) Update(ctx g.Ctx, id uint, categoryId uint, name, description, content string, status int, isPresale bool, presaleTime string, purchaseLimit int, tags string, skus []CreateSkuInput) error {
	// 解析预售时间
	var pTime time.Time
	if presaleTime != "" {
		pTime, _ = time.Parse("2006-01-02 15:04:05", presaleTime)
	}

	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		// 1. 更新SPU
		_, err := tx.Model("product").Where("id = ?", id).Update(g.Map{
			"category_id":    categoryId,
			"name":           name,
			"description":    description,
			"content":        content,
			"status":         status,
			"is_presale":     isPresale,
			"presale_time":   pTime,
			"purchase_limit": purchaseLimit,
			"tags":           tags,
			"updated_at":     time.Now(),
		})
		if err != nil {
			return err
		}

		// 2. 删除旧SKU
		_, err = tx.Model("product_sku").Where("product_id = ?", id).Delete()
		if err != nil {
			return err
		}

		// 3. 插入新SKU
		for _, sku := range skus {
			specsJson, _ := json.Marshal(sku.Specs)
			_, err = tx.Model("product_sku").Insert(g.Map{
				"product_id": id,
				"sku_no":     sku.SkuNo,
				"specs":      string(specsJson),
				"price":      sku.Price,
				"stock":      sku.Stock,
				"created_at": time.Now(),
				"updated_at": time.Now(),
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) Delete(ctx g.Ctx, id uint) error {
	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		_, err := tx.Model("product").Where("id = ?", id).Delete()
		if err != nil {
			return err
		}
		_, err = tx.Model("product_sku").Where("product_id = ?", id).Delete()
		return err
	})
}

// SetDistributorRule 设置指定经销商的商品管控规则
func (s *Service) SetDistributorRule(spuId uint, distributorId uint, status int, purchaseLimit int) error {
	// 查询是否已存在记录
	count, err := g.DB().Model("distributor_product_rule").Where("spu_id = ? AND distributor_id = ?", spuId, distributorId).Count()
	if err != nil {
		return err
	}

	if count > 0 {
		// 更新
		_, err = g.DB().Model("distributor_product_rule").Where("spu_id = ? AND distributor_id = ?", spuId, distributorId).Update(g.Map{
			"status":         status,
			"purchase_limit": purchaseLimit,
			"updated_at":     time.Now(),
		})
	} else {
		// 插入
		_, err = g.DB().Model("distributor_product_rule").Insert(g.Map{
			"spu_id":         spuId,
			"distributor_id": distributorId,
			"status":         status,
			"purchase_limit": purchaseLimit,
			"created_at":     time.Now(),
			"updated_at":     time.Now(),
		})
	}
	return err
}
