package models

// 引入 encoding/json 用于处理 JSON 格式的扩展数据字段
import "encoding/json"

// 引入 time 用于处理实体的创建时间、更新时间等时间相关逻辑
import "time"

// BaseModel 定义了所有业务实体模型共享的基础字段
// 逻辑流程：所有其他数据模型（如商品、订单等）都需要通过结构体嵌套（匿名组合）来继承这些基础字段，
// 从而保证系统中所有表都具有统一的主键、时间追踪机制以及灵活的扩展字段。
type BaseModel struct {
	// 唯一标识记录的主键，通常在插入数据库时由自增策略生成
	ID uint `gorm:"primaryKey;comment:'主键ID'" json:"id"`
	
	// 记录的创建时间，由 ORM 框架在插入时自动填充
	CreatedAt time.Time `gorm:"comment:'创建时间'" json:"created_at"`
	
	// 记录的最后更新时间，由 ORM 框架在每次更新操作时自动覆盖为当前时间
	UpdatedAt time.Time `gorm:"comment:'更新时间'" json:"updated_at"`
	
	// 软删除标记时间，调用删除方法时不会真实删除物理记录，而是填充此字段，实现数据安全追溯
	DeletedAt *time.Time `gorm:"index;comment:'软删除时间'" json:"deleted_at,omitempty"`
	
	// 必须包含的 ext_data 扩展字段，用于在不修改表结构的情况下，存储额外的定制化业务数据配置（例如特殊的配置开关）
	ExtData json.RawMessage `gorm:"type:json;comment:'扩展字段，用于存储灵活的JSON数据'" json:"ext_data"`
}
