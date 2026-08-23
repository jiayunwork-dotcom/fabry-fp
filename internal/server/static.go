// 静态资源托管与安全响应头。
package server

import (
	"net/http"
)

// fileServerHandler 包装 http.FileServer，补上安全的默认响应头。
//
// 静态页只读、不加可执行上下文，避免目录下被写入可脚本执行内容。
func fileServerHandler(staticDir string) http.Handler {
	inner := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		inner.ServeHTTP(w, r)
	})
}
