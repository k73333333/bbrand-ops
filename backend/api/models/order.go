package models

// PurchaseOrder 采购订单实体
// 逻辑流程：记录经销商向厂家发起采购请求的核心凭证。流转过程包括：创建、支付、审核、发货与完成。
type PurchaseOrder struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 全局唯一的订单流水号，生成规则一般包含日期及随机数，作为业务沟通和对账的凭证
	OrderNo string `gorm:"type:varchar(64);uniqueIndex;not null;comment:'全局唯一订单编号'" json:"order_no"`
	
	// 发起此次采购行为的经销商系统标识
	DistributorID uint `gorm:"index;not null;comment:'下单的经销商ID'" json:"distributor_id"`
	
	// 订单在经过各类营销活动、层级折扣计算后，最终需要向平台支付的总费用(单位：分)
	TotalAmount int64 `gorm:"not null;comment:'订单总金额(单位：分)'" json:"total_amount"`
	
	// 财务维度的支付状态管控: 0-等待买家付款, 1-财务已确认收款
	PayStatus int `gorm:"type:tinyint;default:0;comment:'支付状态: 0-未支付, 1-已支付'" json:"pay_status"`
	
	// 履约维度的订单生命周期流转状态: 0-待厂家审核, 1-仓库备货中, 2-物流已发货, 3-买家已签收完成, 4-订单已作废取消
	OrderStatus int `gorm:"type:tinyint;default:0;comment:'订单状态: 0-待审核, 1-备货, 2-发货, 3-完成, 4-取消'" json:"order_status"`
	
	// 经销商在提交下单时附带的额外诉求或发货备注说明
	Remark string `gorm:"type:varchar(500);comment:'订单备注说明'" json:"remark"`
}

// OrderItem 订单明细实体
// 逻辑流程：作为采购主订单的子表，详细记录每次采购中包含的各商品规格(SKU)、购买数量及当时的交易快照价格。
type OrderItem struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 关联的采购订单的主键ID，表明该明细条目归属于哪一次交易
	OrderID uint `gorm:"index;not null;comment:'关联的订单ID'" json:"order_id"`
	
	// 经销商实际请求采购的具体商品规格(SKU)标识
	SkuID uint `gorm:"index;not null;comment:'购买的SKUID'" json:"sku_id"`
	
	// 本次采购的单品具体件数，用于扣减对应库存
	Quantity int `gorm:"not null;comment:'购买数量'" json:"quantity"`
	
	// 下单时刻该商品锁定结算的单价(单位：分)。这是交易快照，后续系统价格调整不应影响已生成订单的单价
	UnitPrice int64 `gorm:"not null;comment:'下单时的单价(单位：分)'" json:"unit_price"`
	
	// 该单品的总计费用，计算逻辑始终为: Quantity * UnitPrice
	SubTotal int64 `gorm:"not null;comment:'小计金额(单位：分)'" json:"sub_total"`
}
