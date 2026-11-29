# 声呐点云结构重建与切片渲染

零第三方依赖的 Go 工具，用于把扇扫声呐的斜距采样恢复为三维点云，并输出三张可直接查看的 PNG：

- `00_raw_points.png`：原始点云，颜色表示回波强度。
- `01_structure.png`：结构着色，色相表示局部表面朝向，亮度表示回波，透明度表示置信度。
- `02_planar_slices.png`：XY、XZ、YZ 三个真实厚度切片，不做深度插值。

未测到回波的位置保持背景空白；航迹附近的低平面度碎片不会参与覆盖目标轮廓。

## 运行

```bash
go run ./cmd/sonarviz
```

默认生成可复现的合成扇扫场景到 `out/`，同时导出 `out/demo_sonar.csv`，便于检查输入链路。

读取自己的数据：

```bash
go run ./cmd/sonarviz \
  -input survey.csv \
  -out out/survey \
  -angle-unit auto \
  -hull-radius 1.25 \
  -hull-planarity 0.72 \
  -slice-thickness 0.9
```

运行测试：

```bash
go test ./...
go vet ./...
```

## CSV 格式

必需列：

| 列名 | 含义 |
| --- | --- |
| `range` | 斜距，米 |
| `azimuth` | 波束水平角 |
| `elevation` | 波束俯仰角 |
| `intensity` | 回波强度、幅值或 dB 值 |

可选列：

| 列名 | 含义 |
| --- | --- |
| `time` | 时间戳或 ping 时间 |
| `sensor_x`, `sensor_y`, `sensor_z` | 换能器世界坐标，默认 0 |
| `heading` | 换能器艏向，默认 0 |

支持逗号、分号或制表符分隔，也支持常见别名，例如 `slant_range`、`beam_angle`、`echo`、`backscatter`、`yaw_deg`。

角度默认按度解释。`-angle-unit auto` 会识别 `azimuth_rad`、`elevation_rad`、`heading_rad` 等列名；也可强制指定 `deg` 或 `rad`。

## 处理方式

坐标约定为 `+x` 前向、`+y` 左舷、`+z` 向上。斜距反演为：

```text
lx = range * cos(elevation) * cos(azimuth)
ly = range * cos(elevation) * sin(azimuth)
lz = range * sin(elevation)
```

再按 `heading` 旋转并加上换能器位置。船体姿态变化可由每行的 `sensor_*` 与 `heading` 表达。

回波先按 2% 到 98% 分位数做稳健拉伸，避免单个强反射点吃掉整条色带。低置信度点不会被删除或插值，而是降低透明度；弱回波若周围有连续结构支撑，仍会保留。

结构色不使用高度。每个点通过局部邻域协方差和 Jacobi 特征分解估计法向，再分类为水平、斜面、垂直或粗糙边缘。因此同高度的甲板、舷侧和突出物仍有不同颜色。

航迹掩膜只作用于轨迹附近同时满足以下任一条件的点：

- 置信度低于 `-hull-confidence`；
- 局部平面度低于 `-hull-planarity`；
- 被分类为粗糙边缘；
- 有效邻域点少于 6 个。

连续、高置信度的目标表面会保留。绘制顺序为低置信度点、目标点、最后是结构轮廓，因此近航迹噪声不能盖住目标外缘。

## 输出与统计

每张图都带有输入点数、弱回波数和航迹掩膜数。`manifest.json` 记录输入、参数、筛选统计和坐标约定。

如需完全关闭航迹掩膜，可设置 `-hull-radius 0`。当回波覆盖不足时，图中会保留空白而不是推测表面，这是刻意行为。

常用参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-min-range` / `-max-range` | `0.25` / `250` | 有效斜距范围，米 |
| `-hull-radius` | `1.25` | 航迹杂波走廊半径，米 |
| `-hull-confidence` | `0.55` | 走廊内最低置信度 |
| `-hull-planarity` | `0.72` | 走廊内最低局部平面度 |
| `-slice-thickness` | `0.9` | 切片总厚度，米 |
| `-width` / `-height` | `1720` / `980` | 输出像素尺寸 |

## 目录

```text
cmd/sonarviz/          命令行入口、CSV/演示数据写出、manifest
internal/sonar/        坐标反演、CSV、回波归一化、法向与置信度
internal/render/       标准库栅格化、点云图、结构图和切片图
internal/demo/         确定性扇扫场景与航迹杂波
```
