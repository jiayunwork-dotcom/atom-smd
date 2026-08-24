# atom-smd：压力雾化 Sauter 平均直径（D32）核算命令行工具

`atom-smd` 根据液体物性、喷嘴孔径与压差，按 Lefebvre 经验式核算压力雾化的 Sauter 平均直径 D32，并输出液滴韦伯数、奥内佐格数与出口速度。

## 构建 / 运行 / 测试

```text
go build ./...
go run . d32 example/water-orifice.json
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
