package models

// RiskControlRule 风控规则配置实体
// 逻辑流程：配置系统的风控策略，如异常订单拦截、低价拦截阈值等。
type RiskControlRule struct {
	BaseModel

	// 规则类型：1-低价拦截, 2-单笔金额异常拦截, 3-高频下单拦截
	RuleType int `gorm:"type:tinyint;not null;comment:'规则类型: 1-低价拦截, 2-金额异常拦截, 3-高频拦截'" json:"rule_type"`

	// 规则参数，不同规则有不同意义。如：低价拦截时表示折扣下限（如 70 表示不得低于7折）
	RuleValue string `gorm:"type:varchar(255);not null;comment:'规则参数值'" json:"rule_value"`

	// 触发规则后的动作：1-拦截并报错, 2-转入人工审核
	ActionType int `gorm:"type:tinyint;default:1;comment:'动作类型: 1-拦截报错, 2-转人工审核'" json:"action_type"`

	// 状态：1-启用, 0-停用
	Status int `gorm:"type:tinyint;default:1;comment:'状态: 1-启用, 0-停用'" json:"status"`
}

// Blacklist 黑名单管控实体
// 逻辑流程：维护风控黑名单，处于黑名单中的经销商将被限制提单或登录。
type Blacklist struct {
	BaseModel

	// 经销商ID
	DistributorID uint `gorm:"uniqueIndex;not null;comment:'经销商ID'" json:"distributor_id"`

	// 拉黑原因
	Reason string `gorm:"type:varchar(500);not null;comment:'拉黑原因'" json:"reason"`

	// 状态：1-生效中, 0-已解除
	Status int `gorm:"type:tinyint;default:1;comment:'状态: 1-生效中, 0-解除'" json:"status"`
}

// OrderRiskLog 订单风控拦截记录实体
// 逻辑流程：当提单触发风控规则时，记录详细的拦截日志以供审计。
type OrderRiskLog struct {
	BaseModel

	// 尝试下单的经销商ID
	DistributorID uint `gorm:"index;not null;comment:'经销商ID'" json:"distributor_id"`

	// 触碰的风控规则ID（如为黑名单拦截，可存 0 或特殊值）
	RuleID uint `gorm:"index;not null;comment:'触发的规则ID'" json:"rule_id"`

	// 拦截原因描述
	InterceptReason string `gorm:"type:varchar(500);not null;comment:'拦截原因描述'" json:"intercept_reason"`

	// 订单数据快照（JSON），便于后续人工审核和排查
	OrderSnapshot string `gorm:"type:text;comment:'提单数据快照'" json:"order_snapshot"`
}
