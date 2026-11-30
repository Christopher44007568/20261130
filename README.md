# roomcheck — 家具布置门扇与走道校核器

纯 Go（仅标准库，无任何图形 SDK / 第三方依赖）实现的二维平面布置校核工具。
它读取房间、门和家具的 JSON 描述，完成：

- 二维平面占地：家具 OBB 占地、家具间 SAT 碰撞、家具是否越出房间外轮廓。
- 三维门扇扫掠：按 0.5° 步进采样门铰链旋转过程，区分
  - 三维体积碰撞（门扇与家具 Z 区间重叠，阻断项），
  - 二维平面冲突（净高足够、仅平面相交，警告项）。
- 走道净宽：沿通行动态路径采样，计算每点“可通过圆盘”的实际直径并与要求值比较。
- 自动修复：只平移/旋转可移动家具，绝不修改房间外轮廓，并以轮廓哈希佐证。
- 渲染：俯视图、每个门口的放大图、冲突高亮，输出 SVG 与终端 ASCII，外加 HTML 索引和 JSON 报告。

## 目录结构

```
cmd/roomcheck/        CLI 入口与 HTML/JSON 报告编排
internal/geom/        向量、OBB、多边形、SAT、扇形、点到图元距离
internal/layout/      场景/房间/门/家具领域模型与门扇几何
internal/check/       全部校核规则、违规类型、房间轮廓指纹
internal/repair/      局部搜索式碰撞修复（不动外墙）
internal/render/      纯字符串 SVG 与 ASCII 渲染
testdata/             四个示例场景
```

## 用法

```bash
go run ./cmd/roomcheck -scene testdata/conflict_room.json -out out/conflict
```

参数：

- `-scene`：场景 JSON 路径（必填）。
- `-out`：输出目录，默认 `out`。
- `-no-repair`：只校核不修复。
- `-ascii-cell`：终端俯视图每个字符对应的米数，默认 0.25。

每次运行在输出目录生成：

- `topview-before.svg` / `topview-after.svg`：带扫掠扇形、走道、冲突高亮的俯视图。
- `door-<id>.svg`：每个门口的放大图，含逐角度叶片轨迹与相邻冲突。
- `plan-before.txt` / `plan-after.txt`：终端 ASCII 平面。
- `report.json`：机器可读的全部违规、修复移动与房间轮廓指纹。
- `index.html`：汇总视图，可直接用浏览器打开。

退出码：场景结构错误或工具失败返回非零；存在阻断冲突时摘要会打印，但
报告文件仍完整生成，便于查看。

## 场景 JSON 字段

- `room.polygon`：闭合外轮廓顶点（不重复首尾点），单位米；`room.height` 层高。
- `doors[]`：
  - `hinge` 铰链坐标，`width/thickness/height` 门扇尺寸。
  - `closedAngle/openAngle` 关门/开门的世界绝对角（度）。
  - `swingCCW` 旋转方向，缺省为逆时针；扫掠幅度不超过 180°。
  - `requiredOpenAngle` 要求可达到的开启角，缺省取全开角。
- `furniture[]`：矩形 `center/width/depth/height/rotDeg`，
  `floorClearance` 为离地净高（用于判断高柜/吊柜），`fixed` 为 true 时修复器不移动。
- `routes[]`：通行动画路径 `points` 与 `requiredWidth` 要求净圆盘直径。

## 校核规则与判定

| 违规 kind | 严重度 | 含义 |
| --- | --- | --- |
| `furniture_overlap` | block | 两个家具 OBB 二维占地相交（SAT） |
| `furniture_outside_room` | block | 家具角点越出房间外轮廓 |
| `door_sweep_3d` | block | 某开启角门扇与家具平面相交且 Z 区间重叠 |
| `door_sweep_2d` | warn | 平面相交但家具净空高于门扇顶（如吊柜） |
| `door_swing_outside_room` | block | 门扇中心线扫到房间外（门朝外开的配置错误） |
| `route_clearance` | block | 路径上某处净圆盘直径低于 `requiredWidth` |

关键设计：

- 门扇以 0.5° 步进采样，弧长误差约 8mm，足以避免小家具被“跨过”。
- 是否摆入室内用零厚度的门扇中心线判定，避免门框嵌墙被误判；
  真正朝外开的门仍会在越过一个门扇厚度容差后被报出。
- 三维判定同时比较平面 SAT 与 `ZSpan` 重叠，净高足够的吊柜只产生 2D 警告。
- 走道净宽取路径点到所有家具 OBB、所有门扫掠扇形距离的最小值的两倍。

## 修复不变量

修复器对每个阻断冲突生成平移/旋转候选，只接受同时满足以下条件的移动：

1. 移动后家具四角仍在房间多边形内；
2. 不与任何其它家具相交；
3. 目标冲突确实消失（针对该冲突重新做 SAT / 全角度扫掠验证）。

房间多边形在整个过程中只读，绝不改写。`report.json` 中
`roomFingerprint`（前后两次 SHA-256 截断哈希）与 `roomChanged` 字段
用于程序化验证外轮廓未变；`fixed` 家具同样不会被移动。
无法在迭代预算内解决的冲突（如门本身朝外开、走道被固定结构压窄）会
保留在 `unresolved` 中而不是强行破墙。

## 示例场景

- `testdata/clean_room.json`：无冲突，应 0 block / 0 warn。
- `testdata/repairable_room.json`：家具重叠，一步平移修复。
- `testdata/door_block_room.json`：柜子挡住门扫掠，自动移出扇形。
- `testdata/conflict_room.json`：同时覆盖家具重叠、门三维碰撞、
  吊柜二维警告、门朝外开、走道净宽不足五类情况。

## 测试

```bash
go vet ./...
go test ./...
```

