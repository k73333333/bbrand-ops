package api

import (
	"bbrand-backend/api/auth"
	"bbrand-backend/api/log"
	"bbrand-backend/api/menu"
	"bbrand-backend/api/role"
	"bbrand-backend/api/stats"
	"bbrand-backend/api/user"
)

var (
	Auth  = auth.New()
	User  = user.New()
	Role  = role.New()
	Menu  = menu.New()
	Stats = stats.New()
	Log   = log.New()
)
