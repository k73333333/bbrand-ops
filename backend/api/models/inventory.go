package models

// Inventory SKU库存实体
// 逻辑流程：统筹管理每一个具体规格(SKU)的实物库存。当经销商下单时，先扣减 Available 增加 LockedStock，
// 待实际发货出库时，再真正扣减 TotalStock 和 LockedStock。
type Inventory struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 需要进行库存管理的对应SKU的主键ID
	SkuID uint `gorm:"uniqueIndex;not null;comment:'关联的SKUID'" json:"sku_id"`
	
	// 仓库中实际拥有的物理总数量
	TotalStock int `gorm:"not null;default:0;comment:'总库存数量'" json:"total_stock"`
	
	// 被未完成的采购订单占用的库存数量，防止同一件商品被超卖
	LockedStock int `gorm:"not null;default:0;comment:'锁定库存数量(订单未完成)'" json:"locked_stock"`
	
	// 实际可供销售的可用库存数量。计算公式通常为：Available = TotalStock - LockedStock
	Available int `gorm:"not null;default:0;comment:'可用库存数量'" json:"available"`
}

// Price 价格实体 (多维度层级价格)
// 逻辑流程：用于在基础价格之外，针对不同级别的经销商或指定大客户制定特殊的商品销售价格策略。
// 取价逻辑：系统优先匹配指定的 DistributorID 价格，若无则匹配关联的 DistributorLevelID 价格，最后才使用 SKU 基础指导价。
type Price struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 设定特殊价格策略的对应 SKU 主键
	SkuID uint `gorm:"index;not null;comment:'关联的SKUID'" json:"sku_id"`
	
	// 若有值，表示该级别的经销商群体都适用此价格策略
	DistributorLevelID uint `gorm:"index;comment:'针对特定经销商层级的ID(可选)'" json:"distributor_level_id"`
	
	// 若有值，表示与某个具体经销商签署的特定协议价格，优先级最高
	DistributorID uint `gorm:"index;comment:'针对特定经销商的ID(可选)'" json:"distributor_id"`
	
	// 经销商在发生实际采购时，用于最终结算核算的实际价格(单位：分)
	SalePrice int64 `gorm:"not null;comment:'实际销售价格(单位：分)'" json:"sale_price"`
}
