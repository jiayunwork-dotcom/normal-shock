# normal-shock — 正激波 Rankine–Hugoniot 核算命令行工具

normal-shock 按 Rankine–Hugoniot 闭式核算正激波：给定超声速来流 M1 与 γ，输出波后 M2、密度比/静压比/温度比/总压比，可选含波前 p1、T1 的有量纲状态。纯标准库，无网络依赖，无 cgo。

## 构建 / 运行 / 测试

```text
go build ./...
go run . jump example/m2.json   # CLI：核算 M1=2、γ=1.4 的波后状态与各比
go run . checks example/m2.json # 交叉规则自检（压缩/总压损失/质量流守恒等）
go test ./...                   # 单元测试（flow / model / cli）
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

进容器后运行 `go build ./... && go test ./...`，再用 `go run . jump example/m2.json` 验证 CLI 输出 M2≈0.5774、p2/p1=4.5 等闭式结果。
