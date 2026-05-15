package service

import (
	"bbrand-backend/service/log"
	"bbrand-backend/service/menu"
	"bbrand-backend/service/role"
	"bbrand-backend/service/stats"
	"bbrand-backend/service/user"
)

var (
	User  = user.New()
	Role  = role.New()
	Menu  = menu.New()
	Stats = stats.New()
	Log   = log.New()
)
