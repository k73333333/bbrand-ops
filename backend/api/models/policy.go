package models

// DistributorTask 经销商任务指标实体
// 逻辑流程：配置经销商在特定周期（月度/年度）需要达成的销售或提单任务，作为返利和等级升降的依据。
type DistributorTask struct {
	BaseModel

	// 任务归属的经销商层级ID
	LevelID uint `gorm:"index;not null;comment:'关联的经销商层级ID'" json:"level_id"`

	// 任务周期类型：1-月度任务, 2-年度任务
	TaskType int `gorm:"type:tinyint;not null;comment:'任务类型: 1-月度, 2-年度'" json:"task_type"`

	// 任务目标金额 (单位：分)
	TargetAmount int64 `gorm:"not null;comment:'目标金额(单位：分)'" json:"target_amount"`

	// 达标后的返利比例 (例如 500 表示 5.00%)
	RebateRate int `gorm:"not null;comment:'返利比例(万分比，如500为5%)'" json:"rebate_rate"`

	// 任务有效状态：1-启用, 0-停用
	Status int `gorm:"type:tinyint;default:1;comment:'状态: 1-启用, 0-停用'" json:"status"`
}

// DistributorRebate 经销商达标返利记录实体
// 逻辑流程：根据任务达成情况，系统自动计算并生成的返利记录，可用于抵扣货款。
type DistributorRebate struct {
	BaseModel

	// 获得返利的经销商ID
	DistributorID uint `gorm:"index;not null;comment:'经销商ID'" json:"distributor_id"`

	// 关联的任务ID
	TaskID uint `gorm:"index;not null;comment:'关联的任务ID'" json:"task_id"`

	// 结算的周期标识（如 "2023-10" 或 "2023"）
	Period string `gorm:"type:varchar(20);not null;comment:'结算周期'" json:"period"`

	// 实际完成的金额 (单位：分)
	AchievedAmount int64 `gorm:"not null;comment:'实际完成金额(单位：分)'" json:"achieved_amount"`

	// 实际计算出的返利金额 (单位：分)
	RebateAmount int64 `gorm:"not null;comment:'返利金额(单位：分)'" json:"rebate_amount"`

	// 返利发放状态：0-待发放, 1-已发放, 2-已作废
	Status int `gorm:"type:tinyint;default:0;comment:'状态: 0-待发放, 1-已发放, 2-已作废'" json:"status"`
}
