package log

import (
	"github.com/gogf/gf/v2/frame/g"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Record(userId uint, username, module, action, content, ip, userAgent string) error {
	_, err := g.DB().Model("user_log").Insert(g.Map{
		"user_id":    userId,
		"username":   username,
		"module":     module,
		"action":     action,
		"content":    content,
		"ip":         ip,
		"user_agent": userAgent,
		"created_at": g.Time(),
	})
	return err
}
