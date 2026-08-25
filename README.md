# fabry-fp

fabry-fp 是一个 Fabry–Pérot 腔透射核算工具。用户给出腔长 L、折射率 n、单面反射率 R（可选单程吸收 A 与入射角 θ）和波长，后端用多光束干涉 Airy 公式 `T = 1/(1+F·sin²(δ/2))` 给出透射率；波段模式还计算自由光谱范围 `FSR = c/(2nLcosθ)`、精细度 `ℱ = π√R/(1−R)`、完整透射谱、共振峰表与峰间隔对账。它是单腔解析内核，不做多层膜特征矩阵，也不做滤光片选型这类应用。

## 用法

最直接的一条命令（预置空气隙算例，L=1 mm、n=1、R=0.9，波段 630–636 nm）：

```text
go run . scan example/air-gap.json
```

输出光谱扫描汇总：FSR、精细度、检出峰数、峰间隔相对 FSR 的偏离，以及逐峰表格。其它子命令：

```text
fabry-fp airy <算例.json>      单波长核算（T、δ、近共振判定、级次）
fabry-fp scan <算例.json>      波段扫描（T(λ)、FSR、精细度、峰表）
fabry-fp cross <算例.json>     交叉规则自查（见下）
fabry-fp -http :8080           启动 Web 服务，浏览器开 http://localhost:8080
fabry-fp version / help
```

## 算例格式

`example/air-gap.json` 是预置的空气隙算例，可直接运行：

```json
{
  "length_m": 0.001,
  "index": 1.0,
  "reflectivity": 0.9,
  "absorption": 0.0,
  "angle_rad": 0.0,
  "wavelength_min_m": 6.30e-7,
  "wavelength_max_m": 6.36e-7,
  "points": 6001
}
```

- 单波长用 `wavelength_m`（airy）；波段扫描用 `wavelength_min_m` / `wavelength_max_m` / `points`（scan、cross）。
- `absorption` 与 `angle_rad` 可省略，默认 0。
- `cross` 另接受可选的 `raised_reflectivity`（默认 0.95）与 `tilt_angle_rad`（默认 15°）。

## 关键约定

- FSR 的因子 2 不能丢：`FSR = c/(2nLcosθ)`，不是 `c/(nL)`。
- 反射率 R=0 时透射率恒为 1、无峰；R=1 时 Airy 分母为 0，直接报错。
- 吸收 A>0 时峰值透射 `T_max < 1`，等效精细度低于理想值。
- 共振峰在波数域等间距排布，相邻峰间隔应等于 FSR；扫描结果会给出实测偏离百分比。
- 入射角 θ 增大时有效 FSR 按 `1/cosθ` 升高，同一波段内峰数相应减少。

## 交叉规则自查

`cross` 用两组真实扫描对账三条物理规律，逐条报告 PASS/FAIL 与前后数值：

1. 腔长加倍 ⇒ FSR 减半、同波段峰数约加倍；
2. 反射率 0.8 → 0.95 ⇒ 精细度升高、实测峰半高全宽变窄、峰位不变；
3. 入射角增大 ⇒ 有效 FSR 升高、峰间隔仍等于新 FSR。

```text
go run . cross example/air-gap.json
```

## 失败行为

腔长 L≤0、折射率 n≤0、反射率越界（R<0 或 R≥1）、波长 λ≤0、波段下界非正或上界不大于下界、采样点数过少等非法输入，CLI 一律写入 stderr 并以非零退出码结束；Web/API 一律返回 400 与 `{"error":"…"}` 错误体。绝不静默给出数值。

## API

同进程 Web 服务提供三个求解接口（`POST`，请求体即算例 JSON）：

- `/api/airy` — 腔参数 + `wavelength_m` → T、δ、近共振判定、级次
- `/api/scan` — 腔参数 + 波段 → 完整 `T(λ)` 数组、FSR、精细度、峰表、峰间隔统计
- `/api/cross` — 腔参数 + 波段 → 三条交叉规则的自查结果

失败路径与 CLI 一致：非法参数返回 `{"error":"…"}` 与 400。

## 构建与测试

```text
go build ./...
go test ./...
go run . -http :8080
```

前端由 Go 同进程托管（`web/`），光谱图表直接绘制 `/api/scan` 返回的数值点，不写死数据。

## 目录

- `internal/cavity/` — Airy 透射、FSR、精细度、共振判据与参数校验
- `internal/spectrum/` — 波段扫描、峰检测、峰间隔统计与交叉规则
- `internal/server/` — HTTP 接口层与错误 JSON
- `example/` — 离线小算例
- `web/` — 由 Go 同进程提供的交互页面
