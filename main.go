// Command fabry-fp 是 Fabry–Pérot 腔透射核算工具。
//
// 用户给出腔长、折射率、面反射率（可选吸收与入射角）和波长（或波长
// 波段），工具用 Airy 公式给出透射率、FSR 与精细度；波段模式还输出
// 完整透射谱与峰表，并可按三条交叉规则自查。
//
// 子命令：
//
//	fabry-fp airy <算例.json>      单波长 Airy 核算
//	fabry-fp scan <算例.json>      波段扫描：T(λ)、FSR、精细度、峰表
//	fabry-fp cross <算例.json>     交叉规则自查（L 加倍 / R 升高 / θ 增大）
//	fabry-fp -http :8080           启动同进程 Web 服务（页面 + /api/*）
//	fabry-fp version               打印版本
//	fabry-fp help                  显示帮助
//
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"fabry-fp/internal/cavity"
	"fabry-fp/internal/server"
)

// version 是 CLI 版本号。
const version = "1.0.0"

// usageText 是帮助文本。
const usageText = `fabry-fp —— Fabry–Pérot 腔透射核算

用法:
  fabry-fp airy <算例.json>      单波长 Airy 核算（T、δ、近共振判定）
  fabry-fp scan <算例.json>      波段扫描（T(λ)、FSR、精细度、峰表）
  fabry-fp cross <算例.json>     交叉规则自查（L 加倍 / R 升高 / θ 增大）
  fabry-fp -http :8080           启动 Web 服务（同进程托管 web/）
  fabry-fp version               打印版本
  fabry-fp help                  显示本帮助

算例示例:
  fabry-fp scan example/air-gap.json

算例 JSON 字段（与 API 请求体一致）:
  length_m          腔长（m），必须为正
  index             折射率，必须为正
  reflectivity      单面反射率 R，0 ≤ R < 1（R=1 时 Airy 分母为 0）
  absorption        单程吸收损耗 A，0 ≤ A < 1（可省略，默认 0）
  angle_rad         入射角 θ（rad），0 ≤ θ < π/2（可省略，默认 0）
  wavelength_m      单波长核算用（airy）
  wavelength_min_m  波段下界（scan/cross）
  wavelength_max_m  波段上界（scan/cross）
  points            采样点数（scan/cross，默认 2001）
  raised_reflectivity / tilt_angle_rad  cross 专用，可省略

非法输入一律写入 stderr 并以非零退出码结束。
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 fabry-fp help 查看用法")
	}
	switch args[0] {
	case "airy":
		requireArgs(args, "airy 需要一个算例文件参数")
		runAiry(args[1])
	case "scan":
		requireArgs(args, "scan 需要一个算例文件参数")
		runScan(args[1])
	case "cross":
		requireArgs(args, "cross 需要一个算例文件参数")
		runCross(args[1])
	case "-http", "--http":
		runServer(args[1:])
	case "version", "-v", "--version":
		fmt.Printf("fabry-fp %s\n", version)
	case "help", "-h", "--help":
		fmt.Print(usageText)
	default:
		fail("未知子命令 %q，运行 fabry-fp help 查看用法", args[0])
	}
}

// requireArgs 校验子命令是否带上了必要参数。
func requireArgs(args []string, msg string) {
	if len(args) < 2 {
		fail("%s", msg)
	}
}

// runAiry 读取算例文件并做单波长 Airy 核算。
func runAiry(path string) {
	var req server.AiryRequest
	if err := loadJSON(path, &req); err != nil {
		fail("%v", err)
	}
	c, err := cavity.New(req.LengthM, req.Index, req.Reflectivity, req.Absorption, req.AngleRad)
	if err != nil {
		fail("%v", err)
	}
	res, err := cavity.EvaluateSingle(c, req.WavelengthM)
	if err != nil {
		fail("%v", err)
	}
	printAiry(res)
}

// runScan 读取算例文件并做波段扫描。
func runScan(path string) {
	var req server.ScanRequest
	if err := loadJSON(path, &req); err != nil {
		fail("%v", err)
	}
	res, err := server.RunScan(req)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(res.String())
}

// runCross 读取算例文件并执行交叉规则自查。
func runCross(path string) {
	var req server.CrossRequest
	if err := loadJSON(path, &req); err != nil {
		fail("%v", err)
	}
	summary, err := server.RunCross(req)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(summary.String())
	if !summary.AllPass {
		fail("交叉规则未全部通过")
	}
}

// printAiry 打印单波长核算结果。
func printAiry(res *cavity.SingleResult) {
	fmt.Println("== Fabry–Pérot 单波长核算 ==")
	fmt.Printf("腔：%s\n", res.Cavity.Describe())
	fmt.Printf("波长=%s\n", cavity.FormatMeters(res.WavelengthM))
	fmt.Printf("透射率 T=%.6g（峰值 %.6g）\n", res.Transmission, res.PeakTransmission)
	fmt.Printf("相位 δ=%.6g rad，失谐 %.6g rad\n", res.PhaseDeltaRad, res.DetuningRad)
	fmt.Printf("近共振=%v，级次 m=%d\n", res.NearResonance, res.ResonanceOrder)
	fmt.Printf("FSR=%s（波长域 %s）  精细度 ℱ=%g\n",
		cavity.FormatHz(res.FSRHz), cavity.FormatMeters(res.FSRWavelengthM), res.Finesse)
}

// runServer 启动同进程 Web 服务，托管页面与 API。
func runServer(args []string) {
	addr := ":8080"
	if len(args) > 0 {
		addr = args[0]
	}
	if len(args) > 1 {
		fail("未知参数 %q，-http 只接受监听地址", args[1])
	}
	handler := server.New("web", "example/air-gap.json")
	fmt.Printf("fabry-fp Web 服务已启动：http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		fail("HTTP 服务退出：%v", err)
	}
}

// loadJSON 读取并解析算例文件，返回带文件路径上下文的错误。
func loadJSON(path string, dst any) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("无法读取算例 %s：%v", path, err)
	}
	defer f.Close()
	if err := json.NewDecoder(f).Decode(dst); err != nil {
		return fmt.Errorf("算例 %s 不是合法 JSON：%v", path, err)
	}
	return nil
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "fabry-fp: "+format+"\n", a...)
	os.Exit(1)
}
