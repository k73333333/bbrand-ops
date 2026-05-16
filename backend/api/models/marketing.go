package models

// 引入 time 用于处理营销活动的有效时间周期（开始和结束时间）
import "time"

// Campaign 营销活动实体
// 逻辑流程：用于运营人员在后台配置大促或常规打折策略。在经销商下单计算价格时，
// 引擎会扫描当前时间符合的进行中活动，并基于 Rules 匹配优惠减免逻辑。
type Campaign struct {
	BaseModel // 继承基础字段（包含 ext_data 等）

	// 面向经销商或运营人员展示的促销活动直观名称，如 "双十一经销商大促"
	Name string `gorm:"type:varchar(100);not null;comment:'活动名称'" json:"name"`
	
	// 定义活动的核心玩法与代码处理逻辑分支: 1-达到金额门槛减免(满减), 2-直接按比例打折, 3-达到门槛赠送其他SKU商品, 4-套餐活动(组合购买), 5-分销佣金(设置分销返佣比例)
	Type int `gorm:"type:tinyint;not null;comment:'活动类型: 1-满减, 2-折扣, 3-赠品, 4-套餐, 5-分销佣金'" json:"type"`
	
	// 活动生效的起始时间点，用于下单时的自动过滤和匹配拦截
	StartTime time.Time `gorm:"not null;comment:'活动开始时间'" json:"start_time"`
	
	// 活动失效的终止时间点，超时后活动自动失效
	EndTime time.Time `gorm:"not null;comment:'活动结束时间'" json:"end_time"`
	
	// 存储具体的优惠力度规则配置。因为规则多变且复杂，采用 JSON 格式存储。
	// 例如：对于满减类型可以是 {"threshold": 10000, "reduce": 1000} (满100元减10元)
	Rules string `gorm:"type:json;comment:'活动规则JSON配置'" json:"rules"`
	
	// 当前活动的业务执行状态: 0-未到时间尚未开始, 1-正在生效进行中, 2-已过期或被人为终止结束
	Status int `gorm:"type:tinyint;default:0;comment:'活动状态: 0-未开始, 1-进行中, 2-已结束'" json:"status"`
}
