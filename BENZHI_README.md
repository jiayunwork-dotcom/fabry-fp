# fabry-fp：Go Fabry–Pérot 腔透射 Web 服务（Airy 公式 + 波段扫描 + 前端控制台）

由腔长、折射率、反射率（可选吸收与入射角）和波长或波段，用 Airy 公式计算透射率、FSR 与精细度；提供 `/api/airy`、`/api/scan` 与嵌入 Web 控制台。

## 构建 / 运行 / 测试

```text
go build ./...
./fabry-fp -http :8080
curl -s http://127.0.0.1:8080/api/example
go run . scan example/air-gap.json
go test ./...
```

## 评测镜像

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -d -P --name fabry-b14 <image-name>:latest
curl -s http://127.0.0.1:$(docker port fabry-b14 8080 | cut -d: -f2)/api/example
docker rm -f fabry-b14
```
