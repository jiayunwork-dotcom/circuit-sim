# circuit-sim：Go 编写的修正节点法电路仿真 Web 工具，带 /api/dc 与 /api/tran

circuit-sim 读取含 R/C/L/独立源/二极管的网表，做直流工作点与瞬态分析，并在浏览器页面和 JSON API 中返回节点电压波形。

## 构建 / 运行 / 测试

```bash
go build ./...
go run . -http :8080    # Web UI + API，浏览器打开 http://localhost:8080
go run . dc example/dc_divider.json
go run . tran example/rc.json -dt 0.001 -tstop 1.5
go test ./...
```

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
