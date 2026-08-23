// JSON 编解码与错误响应：所有失败路径都返回结构化 error 体。
package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// maxBodyBytes 限制请求体大小，防止超大 JSON 打满内存。
const maxBodyBytes = 1 << 20 // 1 MiB

// decodeJSON 解析请求体到 dst。请求体非法时返回带人可读描述的 error，
// 调用方应把它转成 400 + error JSON。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("请求体不是合法 JSON：%v", err)
	}
	return nil
}

// writeJSON 以 application/json 写出状态码与结构体。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError 写出统一格式的错误 JSON：{"error": "..."}。
//
// 错误体来自后端校验或计算，前端直接展示其中文案即可复述失败原因。
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

// readExample 读取示例文件内容。文件缺失或不可读时返回错误。
func readExample(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
