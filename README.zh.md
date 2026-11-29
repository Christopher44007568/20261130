# siteanim：施工阶段动画（Go 标准库实现）

从施工进度表生成“地基 → 封顶”的等距施工动画。程序只使用 Go
标准库（`image`、`image/png`、`image/gif`、`encoding/csv`、`embed`），
不接入任何图形 SDK，所有投影、光栅化、调色板量化与抖动均为手写实现。

## 进度表即唯一事实来源

每个构件占 CSV 一行，带全局 `sequence` 序号。构件只能在序号到达时出现，
因此动画中构件出现顺序与进度表严格一致。

```
id,type,floor,batch,phase,sequence,x,y,z,dx,dy,dz
FT-0-0,FOOTING,F0,F0-01,FOUNDATION,1,-0.7,-0.7,0,1.4,1.4,0.5
```

加载时强制校验：

- 序号必须是连续的 `1..N`，且 ID、序号均不重复。
- 阶段顺序只能沿 `FOUNDATION → SUBSTRUCTURE → SUPERSTRUCTURE → TOPPING`
  前进，不允许回退。
- 楼层、类型、吊装批次和几何尺寸必须完整且为正值。

## 四条渲染不变量

1. **顺序一致**：第 N 帧恰好安装进度表前 N 个构件，见
   `engine/engine.go` 的 `JumpTo`。
2. **已装不消失**：引擎只向活动集合写入、从不删除；单测
   `TestInstalledComponentsNeverDisappear` 逐帧校验可见集合单调增长。
3. **未装不投影**：阴影输入只来自当前帧的 `ShadowCasters`，
   未安装构件根本不进入该列表；空场地像素测试保证零阴影。
4. **过滤不改变安装进度**：楼层 / 构件 / 吊装批次过滤只影响显示子集，
   `Installed` 计数仍等于已到达的序号。

## 过滤维度

| 维度 | 标志 | 示例 |
| --- | --- | --- |
| 楼层 | `-floor` | `-floor F1,F2` |
| 构件类型 | `-type` | `-type COLUMN,SLAB` |
| 吊装批次 | `-batch` | `-batch F1-02` |

标志可重复或逗号分隔，可组合使用；未知值在引擎初始化时直接报错。

## 输出物

- `output/animation.gif`：全部安装帧组成的循环 GIF（自建中位切分
  调色板 + Floyd–Steinberg 抖动）。
- `output/frames/frame_XXXX.png`：PNG 序列，抽样步长由 `-png-every` 控制。
- `output/phases.png`：四阶段（地基、下部结构、上部结构、封顶）
  2×2 缩略图，附阶段色块图例；构件面颜色即其所属阶段。

## 使用方式

```bash
# 生成默认示例进度表（也可自行编写同结构 CSV）
go run ./cmd/genschedule -o my_schedule.csv

# 使用内嵌示例，输出全部产物
go run ./cmd/siteanim -out output

# 自定义进度表 + 过滤 + 尺寸
go run ./cmd/siteanim \
  -schedule my_schedule.csv \
  -floor F1,F2 -type COLUMN,SLAB -batch F1-01,F2-03 \
  -width 640 -height 480 -png-every 10 -delay 6
```

主要标志：`-schedule`、`-out`、`-width`、`-height`、`-margin`、
`-gif`、`-sheet`、`-png-every`、`-delay`。

## 目录结构

```
schedule/   CSV 解析、连续性与阶段顺序校验、过滤器
engine/     帧推进、安装集合、四阶段末帧
render/     等距投影、扫描线光栅、透明阴影、点阵字、PNG/GIF、拼图
cmd/genschedule  默认 4x3 柱网三层楼示例进度表生成器
cmd/siteanim     CLI 入口，默认进度表通过 go:embed 打包
testdata/        默认 CSV 副本
```

## 测试

```bash
go test ./...
```

测试覆盖进度表校验、出现顺序、构件不回退、未装无阴影、三类过滤、
四阶段缩略图布局以及 PNG/GIF 编码有效性。
