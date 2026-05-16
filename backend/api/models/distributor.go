package models

// DistributorLevel 经销商层级实体
// 逻辑流程：用于建立经销商的等级制度，不同的层级对应不同的默认拿货折扣以及不同的平台权益。
type DistributorLevel struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 层级的展示名称，例如："省级代理"、"市级分销商"
	LevelName string `gorm:"type:varchar(50);not null;comment:'层级名称'" json:"level_name"`
	
	// 用于系统比较层级高低的数字权重，数字越大代表级别越高、权限越大
	LevelRank int `gorm:"not null;comment:'层级权重，数字越大级别越高'" json:"level_rank"`
	
	// 该层级默认享受的全局折扣基数(如90表示9折)。在没有设定专属 SKU 价格时，采用此折扣计算结算价
	Discount int `gorm:"comment:'默认折扣基数(如90表示9折)'" json:"discount"`
}

// Distributor 经销商账号实体
// 逻辑流程：维护经销商的认证信息、上下级网络拓扑以及账号的安全性限制。
// 安全与合规说明：为防范数据泄露，密码字段严格要求哈希存储，并从 JSON 序列化中剔除以避免前端意外暴露。
type Distributor struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 经销商当前所处的层级ID，决定了其业务结算折扣与可视权限
	LevelID uint `gorm:"index;not null;comment:'关联的经销商层级ID'" json:"level_id"`
	
	// 用于构建经销商的推荐或发展上下级网络，0表示由直属厂家直接发展
	ParentID uint `gorm:"index;comment:'上级经销商ID，0表示直属厂家'" json:"parent_id"`
	
	// 经销商登录 B 端后台系统使用的唯一账号
	AccountName string `gorm:"type:varchar(100);uniqueIndex;not null;comment:'登录账号'" json:"account_name"`
	
	// 加密后的密码哈希值。遵循安全合规，禁止明文存储。json:"-" 表示在返回 API 数据时强制忽略此敏感字段
	PasswordHash string `gorm:"type:varchar(255);not null;comment:'加密后的密码哈希值'" json:"-"`
	
	// 经销商企业营业执照上的官方公司名称，用于财务对账开票
	CompanyName string `gorm:"type:varchar(200);not null;comment:'经销商公司名称'" json:"company_name"`
	
	// 业务对接的主要负责人姓名
	ContactPerson string `gorm:"type:varchar(50);comment:'主要联系人姓名'" json:"contact_person"`
	
	// 负责人的主要联系电话，用于发送业务通知或告警
	ContactPhone string `gorm:"type:varchar(20);comment:'联系人手机号'" json:"contact_phone"`
	
	// 控制经销商账号的系统登录与下单能力: 1-表示状态正常可流转业务, 2-表示被平台风控或违约冻结
	Status int `gorm:"type:tinyint;default:1;comment:'账号状态: 1-正常, 2-冻结'" json:"status"`
	
	// 区域保护：该经销商所在的经营区域编码（防串货限制核心字段）
	RegionCode string `gorm:"type:varchar(50);comment:'所属经营区域编码'" json:"region_code"`
	
	// 区域保护：允许跨区销售的区域编码集合（JSON 数组格式存储），用于防串货逻辑
	AllowedRegions string `gorm:"type:text;comment:'允许销售的区域范围(JSON)'" json:"allowed_regions"`
	
	// 功能权限：是否允许该经销商修改下级经销商或客户的售价
	CanModifyPrice bool `gorm:"default:false;comment:'是否允许改价'" json:"can_modify_price"`
	
	// 功能权限：是否允许该经销商查看进货底价/成本价
	CanViewCost bool `gorm:"default:false;comment:'是否允许查看成本价'" json:"can_view_cost"`
}
