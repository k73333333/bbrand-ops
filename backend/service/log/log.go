/*
 * @Description: 日志服务模块，处理用户行为日志的记录
 * @Author: 
 * @Date: 
 */
package log

import (
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// Service 日志服务结构体
// 封装用户行为日志相关的数据库操作
type Service struct{}

// New 创建日志服务实例
// @return 返回日志服务指针
func New() *Service {
	return &Service{}
}

// Record 记录用户行为日志
// 将用户操作记录写入 user_log 表，用于审计和统计
// @param userId 用户ID
// @param username 用户名
// @param module 操作模块（如：用户管理、角色管理）
// @param action 操作动作（如：创建、更新、删除）
// @param content 操作内容描述
// @param ip 客户端IP地址
// @param userAgent 用户代理（浏览器信息）
// @return error 错误信息
func (s *Service) Record(userId uint, username, module, action, content, ip, userAgent string) error {
	_, err := g.DB().Model("user_log").Insert(g.Map{
		"user_id":    userId,
		"username":   username,
		"module":     module,
		"action":     action,
		"content":    content,
		"ip":         ip,
		"user_agent": userAgent,
		"created_at": time.Now(),
	})
	return err
}