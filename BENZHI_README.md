# atom-smd: Go headless HTTP API and CLI for pressure-orifice Sauter mean diameter

atom-smd evaluates D32, Weber, Ohnesorge and Reynolds numbers for a circular pressure atomizer, and serves the same kernels over HTTP.

读入液体密度、粘度与表面张力（或预置液体名）、圆形孔口直径、压降及可选 discharge coefficient Cd，核算孔口出流速度、Weber 数、Ohnesorge 数与 Lefebvre 相关式下的 Sauter 平均粒径 D32。压降按 Bernoulli（或 Cd 修正）进入速度，Weber 与 Oh 再决定 D32/d 比；压降增至四倍时速度加倍、Weber 增四倍、D32 按 We^{-0.4} 变细，表面张力加倍则 Weber 减半、粒径变粗，孔径加倍时 D32 按直径与 Oh 修正项共同缩放。非正压降/孔径/物性或 Cd 不在 (0,1] 时在求解前拒绝；求解结果可写入带 magic 的版本化 JSON 快照，空文件或截断 JSON 读回时报错。

## How to run

```
go run .
go run . serve
go run . d32 example/water-orifice.json
```

## API

- `GET /api/health` — liveness
- `POST /api/d32` — orifice JSON → D32, We, Oh, velocity, Reynolds
- `POST /api/verify` — same JSON → directional invariant factors

Listen on `:8080`. Illegal domain values return HTTP 422.

## 评测镜像

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh atom-smd
```
