package middleware

import (
	"net/http"
	"strings"

	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

// CORSOptions 跨域配置（对接 Vue3 / React 前端管理后台必备，全部由 config.yaml 驱动）
type CORSOptions struct {
	Enabled       bool     // 是否启用跨域响应头与 OPTIONS 预检拦截
	AllowOrigins  []string // 允许的来源域名列表（如 ["http://localhost:5173"]，包含 "*" 或为空时放行任意来源）
	AllowMethods  []string // 允许的 HTTP 方法列表（默认 GET/POST/PUT/PATCH/DELETE/OPTIONS）
	AllowHeaders  []string // 允许的请求头列表（默认 Content-Type/Authorization/X-Requested-With）
	ExposeHeaders []string // 允许浏览器前端 JS 读取的响应头（默认自动暴露 X-Trace-Id）
}

// CORSFilter 返回 Kratos HTTP Filter，用于处理跨域与 OPTIONS 预检请求
func CORSFilter(opt CORSOptions) khttp.FilterFunc {
	if !opt.Enabled {
		return func(next http.Handler) http.Handler { return next }
	}
	allowMethods := strings.Join(opt.AllowMethods, ", ")
	if allowMethods == "" {
		allowMethods = "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	}
	allowHeaders := strings.Join(opt.AllowHeaders, ", ")
	if allowHeaders == "" {
		allowHeaders = "Content-Type, Authorization, X-Requested-With"
	}
	exposeHeaders := strings.Join(opt.ExposeHeaders, ", ")
	if exposeHeaders == "" {
		exposeHeaders = HeaderTraceID
	}

	allowAll := len(opt.AllowOrigins) == 0
	allowedSet := make(map[string]struct{}, len(opt.AllowOrigins))
	for _, o := range opt.AllowOrigins {
		if o == "*" {
			allowAll = true
		}
		allowedSet[o] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			originAllowed := false
			if origin != "" {
				if allowAll {
					// 通配符模式返回 * 且不附带 Allow-Credentials，避免反射任意 Origin 携带凭据的安全漏洞
					originAllowed = true
					w.Header().Set("Access-Control-Allow-Origin", "*")
				} else if _, ok := allowedSet[origin]; ok {
					originAllowed = true
					w.Header().Set("Access-Control-Allow-Origin", origin)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
					w.Header().Set("Vary", "Origin")
				}
				if originAllowed {
					w.Header().Set("Access-Control-Allow-Methods", allowMethods)
					w.Header().Set("Access-Control-Allow-Headers", allowHeaders)
					w.Header().Set("Access-Control-Expose-Headers", exposeHeaders)
				}
			}

			if r.Method == http.MethodOptions {
				if origin != "" && !originAllowed {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
