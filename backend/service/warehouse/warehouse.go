/*
 * @Description: 仓库及库存服务模块，处理多仓管理和库存流转
 */
package warehouse

import (
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type WarehouseInfo struct {
	Id        uint      `json:"id"`
	Name      string    `json:"name"`
	Location  string    `json:"location"`
	Manager   string    `json:"manager"`
	Contact   string    `json:"contact"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type InventoryInfo struct {
	Id           uint      `json:"id"`
	WarehouseId  uint      `json:"warehouse_id"`
	SkuId        uint      `json:"sku_id"`
	Stock        int       `json:"stock"`
	LockedStock  int       `json:"locked_stock"`
	WarningStock int       `json:"warning_stock"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type InventoryFlowInfo struct {
	Id                uint      `json:"id"`
	WarehouseId       uint      `json:"warehouse_id"`
	TargetWarehouseId uint      `json:"target_warehouse_id"`
	SkuId             uint      `json:"sku_id"`
	Type              int       `json:"type"`
	Quantity          int       `json:"quantity"`
	Operator          string    `json:"operator"`
	Remark            string    `json:"remark"`
	CreatedAt         time.Time `json:"created_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

// WarehouseList 获取仓库列表
func (s *Service) WarehouseList(page, size int, keyword string) ([]WarehouseInfo, int, error) {
	var list []WarehouseInfo
	query := g.DB().Model("warehouse")
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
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

func (s *Service) WarehouseCreate(name, location, manager, contact string, status int) error {
	_, err := g.DB().Model("warehouse").Insert(g.Map{
		"name":       name,
		"location":   location,
		"manager":    manager,
		"contact":    contact,
		"status":     status,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	})
	return err
}

func (s *Service) WarehouseUpdate(id uint, name, location, manager, contact string, status int) error {
	_, err := g.DB().Model("warehouse").Where("id = ?", id).Update(g.Map{
		"name":       name,
		"location":   location,
		"manager":    manager,
		"contact":    contact,
		"status":     status,
		"updated_at": time.Now(),
	})
	return err
}

func (s *Service) WarehouseDelete(id uint) error {
	_, err := g.DB().Model("warehouse").Where("id = ?", id).Delete()
	return err
}

// InventoryList 获取库存列表
func (s *Service) InventoryList(page, size int, warehouseId, skuId uint) ([]InventoryInfo, int, error) {
	var list []InventoryInfo
	query := g.DB().Model("inventory")
	if warehouseId > 0 {
		query = query.Where("warehouse_id = ?", warehouseId)
	}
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

// UpdateWarningStock 设置预警库存
func (s *Service) UpdateWarningStock(id uint, warningStock int) error {
	_, err := g.DB().Model("inventory").Where("id = ?", id).Update(g.Map{
		"warning_stock": warningStock,
		"updated_at":    time.Now(),
	})
	return err
}

// Flow 记录库存流转并更新库存
// flowType: 1:入库, 2:出库, 3:调拨, 4:盘点, 5:退换货
func (s *Service) Flow(ctx g.Ctx, warehouseId, targetWarehouseId, skuId uint, flowType, quantity int, operator, remark string) error {
	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		// 1. 记录流水
		_, err := tx.Model("inventory_flow").Insert(g.Map{
			"warehouse_id":        warehouseId,
			"target_warehouse_id": targetWarehouseId,
			"sku_id":              skuId,
			"type":                flowType,
			"quantity":            quantity,
			"operator":            operator,
			"remark":              remark,
			"created_at":          time.Now(),
		})
		if err != nil {
			return err
		}

		// 2. 更新库存
		err = s.updateStock(tx, warehouseId, skuId, flowType, quantity)
		if err != nil {
			return err
		}

		// 如果是调拨，还需要更新目标仓库的库存
		if flowType == 3 && targetWarehouseId > 0 {
			err = s.updateStock(tx, targetWarehouseId, skuId, 1, quantity) // 目标仓相当于入库
			if err != nil {
				return err
			}
		}

		return nil
	})
}

// 辅助函数：更新单仓库存
func (s *Service) updateStock(tx gdb.TX, warehouseId, skuId uint, flowType, quantity int) error {
	var inv InventoryInfo
	err := tx.Model("inventory").Where("warehouse_id = ? AND sku_id = ?", warehouseId, skuId).Scan(&inv)
	
	isExist := (err == nil && inv.Id > 0)
	
	// 计算变化量
	change := 0
	switch flowType {
	case 1: // 入库
		change = quantity
	case 2: // 出库
		change = -quantity
	case 3: // 调拨出库
		change = -quantity
	case 4: // 盘点（quantity是差异量，可正可负）
		change = quantity
	case 5: // 退换货入库
		change = quantity
	}

	if isExist {
		_, err = tx.Model("inventory").Where("id = ?", inv.Id).Update(g.Map{
			"stock":      inv.Stock + change,
			"updated_at": time.Now(),
		})
	} else {
		_, err = tx.Model("inventory").Insert(g.Map{
			"warehouse_id":  warehouseId,
			"sku_id":        skuId,
			"stock":         change,
			"locked_stock":  0,
			"warning_stock": 10,
			"created_at":    time.Now(),
			"updated_at":    time.Now(),
		})
	}
	return err
}

// FlowList 获取流转记录
func (s *Service) FlowList(page, size int, warehouseId, skuId uint) ([]InventoryFlowInfo, int, error) {
	var list []InventoryFlowInfo
	query := g.DB().Model("inventory_flow")
	if warehouseId > 0 {
		query = query.Where("warehouse_id = ?", warehouseId)
	}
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
