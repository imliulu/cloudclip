package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

func CORS(allowOrigins []string) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		origin := r.Header.Get("Origin")
		// 判断是否在白名单（*表示放开全部；生产建议列举域名）
		allowOrigin := ""
		if len(allowOrigins) == 1 && allowOrigins[0] == "*" {
			allowOrigin = "*"
		} else {
			for _, o := range allowOrigins {
				if strings.EqualFold(strings.TrimSpace(o), origin) {
					allowOrigin = origin
					break
				}
			}
		}
		if allowOrigin != "" {
			r.Response.Header().Set("Access-Control-Allow-Origin", allowOrigin)
			r.Response.Header().Set("Vary", "Origin") // 便于缓存正确区分
			r.Response.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
			r.Response.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
			// 如果需要携带 cookie，注意前端也要 withCredentials=true，且这里不能用*
			if allowOrigin != "*" {
				r.Response.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			// 预检缓存时长（秒）
			r.Response.Header().Set("Access-Control-Max-Age", "86400")
		}
		// 处理预检请求，直接返回 204
		if r.Method == "OPTIONS" {
			r.Response.WriteStatus(204)
			return
		}
		r.Middleware.Next()
	}
}
func CORSAll(r *ghttp.Request) {
	r.Response.Header().Set("Access-Control-Allow-Origin", "*")
	r.Response.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")
	r.Response.Header().Set("Access-Control-Allow-Headers", "*")
	r.Response.Header().Set("Access-Control-Max-Age", "86400")

	// 处理预检请求，直接返回 204
	if r.Method == "OPTIONS" {
		r.Response.WriteStatus(204)
		return
	}
	r.Middleware.Next()
}
