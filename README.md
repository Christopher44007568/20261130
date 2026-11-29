# 20261130

Repository initialized for 20261130.

## tolviz — 公差偏差与彩色间隙图（纯 Go 标准库，无图形 SDK）

轴 / 轴承孔装配的偏差可视化：名义模型、谐波偏差场、彩色间隙图，
渲染单件、装配体与局部超差区。

```sh
go run .                 # 生成 artifacts/demo 与 artifacts/preview
go run . -scale 12       # 偏差显示放大 12x（仅显示，真实配合不变）
go test ./...            # 符号约定 / 比例不变性 / 干涉检测
```

约定：

- 正偏差 = 表面沿径向外法向移动，轴与孔方向一致；
  间隙 = 孔半径 - 轴半径，负值为干涉。
- 尺寸放大关于名义半径做仿射变换（`DisplayRadius`），对两件一致、
  可精确逆变换（`TrueDeviation`），分类始终基于未放大真实值，
  因此放大不改变真实配合关系（`report.json: scaleInvariantFit`）。

输出：

- `artifacts/demo/{nominal,shaft,housing,assembly,detail}.svg` — 矢量图
- `artifacts/demo/{clearance.csv,report.json,index.html}` — 数据与汇总页
- `artifacts/preview/*.png` — 软件栅格预览（`image/png`，无外部依赖）
