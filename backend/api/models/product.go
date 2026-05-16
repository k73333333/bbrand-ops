package models

import "time"

// Category 商品分类实体
// 逻辑流程：用于构建平台商品的层级分类树，方便经销商在前端按类目浏览和检索商品。
type Category struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 指向父级分类的ID，0 表示当前为顶级分类。业务流中可通过递归查询构建多级分类树
	ParentID uint `gorm:"index;comment:'父分类ID，0表示顶级分类'" json:"parent_id"`
	
	// 分类的显示名称，用于前端页面展示给用户
	Name string `gorm:"type:varchar(100);not null;comment:'分类名称'" json:"name"`
	
	// 用于控制分类在前端的显示顺序，数值越小在列表中越靠前
	Sort int `gorm:"default:0;comment:'排序字段，数值越小越靠前'" json:"sort"`
}

// SPU 标准化产品单元 (Standard Product Unit)
// 逻辑流程：描述一组具有公共属性的产品集合，作为商品体系的主体骨架。例如 "iPhone 15"。
type SPU struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 该产品所属的分类ID，关联 Category 实体，用于类目检索
	CategoryID uint `gorm:"index;comment:'关联的分类ID'" json:"category_id"`
	
	// 产品的唯一系统编码，用于在与其他系统（如ERP）交互时作为唯一身份识别
	SpuNo string `gorm:"type:varchar(64);uniqueIndex;not null;comment:'SPU编码'" json:"spu_no"`
	
	// 产品的基本名称，主要用于主列表展示
	Name string `gorm:"type:varchar(255);not null;comment:'产品名称'" json:"name"`
	
	// 产品所属的品牌名称，用于品牌维度的筛选
	Brand string `gorm:"type:varchar(100);comment:'品牌名称'" json:"brand"`
	
	// 产品的详细图文描述，用于商品详情页渲染
	Desc string `gorm:"type:text;comment:'产品详细描述'" json:"desc"`
	
	// 控制产品是否可售：1-表示正常上架可被经销商看到并采购, 2-表示已下架冻结
	Status int `gorm:"type:tinyint;default:1;comment:'状态: 1-上架, 2-下架'" json:"status"`
	
	// 全局预售及限购配置
	IsPresale     bool      `gorm:"default:false;comment:'是否预售'" json:"is_presale"`
	PresaleTime   time.Time `gorm:"comment:'预售开始时间'" json:"presale_time"`
	PurchaseLimit int       `gorm:"default:0;comment:'全局限购数量，0表示不限购'" json:"purchase_limit"`
	
	// 营销标签（如 "新品", "热销" 等），以逗号分隔或JSON存储
	Tags string `gorm:"type:varchar(255);comment:'商品营销标签'" json:"tags"`
}

// SKU 库存量单位 (Stock Keeping Unit)
// 逻辑流程：描述一个具体可交易的规格产品。采购下单、库存扣减、价格计算均以 SKU 为最小颗粒度进行。
type SKU struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 该SKU所属的SPU主键，明确规格属于哪个主商品
	SpuID uint `gorm:"index;not null;comment:'关联的SPUID'" json:"spu_id"`
	
	// 具体规格的唯一编码，仓库发货和扫码识别的核心依据
	SkuNo string `gorm:"type:varchar(64);uniqueIndex;not null;comment:'SKU编码'" json:"sku_no"`
	
	// 包含规格详情的名称，如 "iPhone 15 黑色 128G"
	Name string `gorm:"type:varchar(255);not null;comment:'SKU名称(包含规格)'" json:"name"`
	
	// 以JSON形式存储具体的规格键值对，用于前端动态渲染规格选择器，例如 {"color":"黑色", "memory":"128G"}
	Specs string `gorm:"type:json;comment:'规格属性JSON'" json:"specs"`
	
	// 产品的基准指导价格(单位：分，避免浮点数精度问题)，作为后续经销商计算折扣的基础值
	BasePrice int64 `gorm:"not null;comment:'基础指导价格(单位：分)'" json:"base_price"`
}

// DistributorProductRule 指定经销商商品管控规则实体
// 逻辑流程：用于配置针对特定经销商的商品上下架及限购规则
type DistributorProductRule struct {
	BaseModel
	
	// 关联的经销商ID
	DistributorID uint `gorm:"index;not null;comment:'经销商ID'" json:"distributor_id"`
	
	// 关联的SPU ID
	SpuID uint `gorm:"index;not null;comment:'SPU ID'" json:"spu_id"`
	
	// 管控状态: 1-允许销售(上架), 2-禁止销售(下架，对该经销商隐藏)
	Status int `gorm:"type:tinyint;default:1;comment:'管控状态: 1-允许销售, 2-禁止销售'" json:"status"`
	
	// 专属限购数量，0表示使用全局限购或不限购
	PurchaseLimit int `gorm:"default:0;comment:'专属限购数量'" json:"purchase_limit"`
}
