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
// 使用 GoFrame 提供的默认 CORS 配置处理跨域请求
// 默认配置包括：
// - 允许所有来源（Access-Control-Allow-Origin: *）
// - 允许 GET, POST, PUT, DELETE, OPTIONS 等常见方法
// - 允许常见的请求头
// @param r HTTP请求对象
func CORS(r *ghttp.Request) {
	// 应用默认的 CORS 配置
	r.Response.CORSDefault()
	// 继续执行下一个中间件或处理函数
	r.Middleware.Next()
}
