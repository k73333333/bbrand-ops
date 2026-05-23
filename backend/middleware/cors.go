/*
 * @Description: CORS跨域中间件，处理跨域请求
 * @Author:
 * @Date:
 */
package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// CORS 跨域请求处理中间件
// 处理跨域请求，设置必要的CORS响应头
// @param r HTTP请求对象
func CORS(r *ghttp.Request) {
	// 获取请求的Origin头
	origin := r.Header.Get("Origin")
	
	// 设置CORS响应头
	r.Response.Header().Set("Access-Control-Allow-Origin", origin)
	r.Response.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
r.Response.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
	r.Response.Header().Set("Access-Control-Allow-Credentials", "true")
	r.Response.Header().Set("Access-Control-Max-Age", "3600")
	
	// OPTIONS预检请求直接返回，不需要继续执行后续中间件
	if r.Method == "OPTIONS" {
		r.Response.Status = 204
	r.Exit()
		return
	}
	
	// 继续执行下一个中间件或处理函数
	r.Middleware.Next()
}
