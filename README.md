# regtool — 点云 / BIM 坐标配准与偏差可视化（纯 Go）

检修场景下把设备点云与 BIM 模型叠加时，两套坐标轻微错位就会出现“墙体穿模”。
本工具用 Go 标准库从零实现坐标配准、逐点置信度、偏差着色和软件光栅化渲染，
**不依赖任何图形 SDK 或第三方库**。

## 硬性约束（结构保证，而非事后校验）

- **不弯管**：配准参数只有 4 个自由度——绕竖直 Z 轴的偏航角 + 三维平移。
  该变换属于 SE(3)，保持任意两点距离与夹角不变，直线管道变换后仍严格共线。
  不存在非刚性形变项，管道在数学上不可能被拉弯。
- **地面水平**：没有横滚（roll）和俯仰（pitch）自由度，Z 轴是变换的不动轴，
  任意水平面变换后仍水平。`internal/geom/transform.go` 中的
  `RigidTransform` 只暴露 `Yaw` 与 `T`。

## 处理流程

1. **粗配准**：质心对齐后在 `[0, 2π)` 全周扫描偏航角，用绝对点到面距离评分，
   免去初值依赖（`internal/reg/pipeline.go`）。
2. **精配准**：点对面 ICP，Gauss-Newton 求解 4 参数增量，Huber 鲁棒核抑制
   离群点，Cholesky 分解解 4×4 正规方程（`internal/reg/icp.go`、`solve.go`）。
3. **偏差评估**：逐点计算到 BIM 表面最近点的有符号点对面距离。
4. **置信度**：局部点密度、局部平面粗糙度（3×3 协方差矩阵最小特征向量）、
   配准残差三因子几何均值（`internal/reg/confidence.go`）。
5. **渲染**：CPU 深度缓冲 + 重心坐标三角形光栅化 + 正交相机 + 内置 5×7 位图
   字体，PNG 由标准库 `image/png` 编码（`internal/render`）。

## 输出

运行 `demo` 后在输出目录生成：

- `01_raw_overlay.png`：原始错位叠合图（橙色扫描点 vs 灰色 BIM）。
- `02_registered_overlay.png`：修正后叠合图，点按置信度红→黄→绿着色。
- `03_error_map.png`：俯视误差图，蓝（负偏差）→白（零）→红（正偏差），
  色带尺度默认取偏差绝对值的 95 分位数。
- `scan_raw.xyz` / `scan_registered.xyz`：配准前后点云（`x y z r g b`）。
- `metrics.json`：偏航/平移恢复误差、配准前后 RMSE、内点比例、地面倾角、
  管道弯曲度（后两者由约束恒为 0）及完整残差收敛历史。

## 用法

```bash
go run ./cmd/regtool demo -out output
go test ./...
```

常用参数：`-seed`、`-noise`、`-yaw/-tx/-ty/-tz`（合成错位真值）、
`-width/-height`、`-dev-scale`（0 表示按 95 分位数自动定标）。

## 代码结构

- `internal/geom`：三维向量与 4 自由度刚性变换。
- `internal/bim`：BIM 参数化实体（盒体、圆柱）、最近点查询与三角面网格。
- `internal/cloud`：点云、XYZ 读写、均匀哈希网格邻域索引。
- `internal/reg`：粗配准、ICP、偏差评估、置信度。
- `internal/render`：帧缓冲、相机、光栅化、颜色映射、字体、PNG。
- `internal/scene`：合成设备间（楼板、墙体、泵壳、管道）与带噪扫描生成。
- `cmd/regtool`：命令行入口。
