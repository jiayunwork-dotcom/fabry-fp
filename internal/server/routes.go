package server

import (
	"net/http"
)

func New(staticDir, examplePath string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/airy", handleAiry)
	mux.HandleFunc("/api/scan", handleScan)
	mux.HandleFunc("/api/cross", handleCross)
	mux.HandleFunc("/api/example", makeExampleHandler(examplePath))
	mux.Handle("/", fileServerHandler(staticDir))
	return mux
}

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
