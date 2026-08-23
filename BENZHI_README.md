# fabry-fp：Fabry–Pérot 腔透射核算工具

fabry-fp 由腔长、折射率、反射率（可选吸收与入射角）和波长（或波段）出发，用 Airy 公式计算透射率、FSR 与精细度；波段模式输出完整透射谱、共振峰表与峰间隔对账，并按三条交叉规则自查（L 加倍 / R 升高 / θ 增大）。

## 构建 / 运行 / 测试

```text
go build ./...
go run . scan example/air-gap.json
go test ./...
```

Web 形态：`go run . -http :8080`，浏览器开 http://localhost:8080。其它子命令（airy / cross / version / help）见项目 `README.md`。

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
