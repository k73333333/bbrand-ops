package main

import (
	"bbrand-backend/router"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

func main() {
	s := g.Server()
	
	router.Register(s)
	
	s.SetPort(8080)
	s.Run()
}
