// Package server 提供 fabry-fp 的 HTTP 接口层。
//
// 三个求解接口全部把参数交给 internal/cavity 与 internal/spectrum
// 计算，返回 JSON；非法参数一律返回带人可读中文描述的 error JSON，
// 绝不静默给出数值。同进程还托管 web/ 静态页与 example 加载接口。
package server

import (
	"net/http"
)

// New 构造完整的 http.Handler。
//
// staticDir 是 web/ 静态资源目录（挂到 /），examplePath 是预置算例
// 文件路径（挂到 /api/example 供页面"加载示例"）。
func New(staticDir, examplePath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/airy", handleAiry)
	mux.HandleFunc("/api/scan", handleScan)
	mux.HandleFunc("/api/cross", handleCross)
	mux.HandleFunc("/api/example", makeExampleHandler(examplePath))
	mux.Handle("/", fileServerHandler(staticDir))
	return mux
}

// makeExampleHandler 返回读取预置算例文件的处理器。
//
// 每次请求实时读文件并原样返回，保证页面拿到的示例与仓内文件一致。
func makeExampleHandler(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "需要 GET")
			return
		}
		data, err := readExample(path)
		if err != nil {
			writeError(w, http.StatusNotFound, "示例文件不可用："+err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}
