package main

import "fmt"

type boardActor struct {
	Label string
	Role  string
	X     int
	Y     int
	W     int
	H     int
	Key   bool
	Back  bool
}

type mapActor struct {
	Label string
	Role  string
	X     int
	Y     int
}

type shot struct {
	Number          int
	Code            string
	Title           string
	English         string
	Description     string
	Duration        string
	Timecode        string
	Lens            string
	Camera          string
	Setup           string
	Movement        string
	MoveGlyph       string
	Direction       string
	AxisEntry       string
	AxisExit        string
	Continuity      string
	ContinuityTone  string
	OcclusionTitle  string
	OcclusionDetail string
	OcclusionBadge  string
	FocusNote       string
	BoardActors     []boardActor
	MapActors       []mapActor
	PathD           string
	FovD            string
	StartX          int
	StartY          int
	EndX            int
	EndY            int
	PathLabelX      int
	PathLabelY      int
	PathLabel       string
	FramePathD      string
	FrameLabelX     int
	FrameLabelY     int
	FrameLabel      string
	FrameGuide      string
}

type scene struct {
	ID          string
	Title       string
	Location    string
	Director    string
	DOP         string
	ShootDay    string
	TotalTime   string
	Revision    string
	SyncStatus  string
	Shots       []shot
	MotionTicks []motionTick
}

type motionTick struct {
	Code      string
	Glyph     string
	Direction string
	Detail    string
	Tone      string
}

func buildScene() scene {
	shots := []shot{
		{
			Number: 1, Code: "S01", Title: "雾中靠岸", English: "OUT OF THE FOG",
			Description: "系缆柱先入画，人物从雾里显形。摄影机沿码头缓慢推进，保持桅杆与仓库的纵深关系。",
			Duration:    "4.4s", Timecode: "00:00:00:00", Lens: "35mm", Camera: "CAM A", Setup: "A-012A",
			Movement: "Dolly in / 缓慢推进", MoveGlyph: "→", Direction: "向心推入",
			AxisEntry: "左岸 ←", AxisExit: "中轴 →", Continuity: "建立轴线", ContinuityTone: "neutral",
			OcclusionTitle: "前景系缆柱", OcclusionDetail: "遮挡 C1 右肩 18%，随推进释放", OcclusionBadge: "18%",
			FocusNote: "C1 左眼合焦 · T2.8",
			BoardActors: []boardActor{
				{Label: "C1", Role: "阿岚", X: 146, Y: 116, W: 52, H: 118, Key: true},
				{Label: "C2", Role: "码头工", X: 238, Y: 126, W: 46, H: 108, Back: true},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 206, Y: 157}, {Label: "C2", Role: "码头工", X: 286, Y: 178}},
			PathD:     "M 404 236 C 388 220 360 200 334 184", FovD: "334,184 265,133 260,178 314,211",
			StartX: 404, StartY: 236, EndX: 334, EndY: 184, PathLabelX: 381, PathLabelY: 218,
			PathLabel: "PUSH IN", FramePathD: "M 58 232 C 138 208 218 182 312 151",
			FrameLabelX: 96, FrameLabelY: 216, FrameLabel: "CAM A · PUSH 35mm", FrameGuide: "wide",
		},
		{
			Number: 2, Code: "S02", Title: "擦肩而过", English: "THE PASS",
			Description: "两角色在画框中段交错。机位横移跟随 C1，保留 C2 的遮挡切换，不切断视线关系。",
			Duration:    "3.2s", Timecode: "00:00:04:10", Lens: "50mm", Camera: "CAM A", Setup: "A-014C",
			Movement: "Truck right / 横向跟随", MoveGlyph: "→", Direction: "横向右移",
			AxisEntry: "中轴 →", AxisExit: "右轴 →", Continuity: "同轴连续", ContinuityTone: "good",
			OcclusionTitle: "角色互相遮挡", OcclusionDetail: "C2 在 01:12 完全遮挡 C1，01:19 释放", OcclusionBadge: "58%",
			FocusNote: "跟焦 C1 · 视线锁定",
			BoardActors: []boardActor{
				{Label: "C1", Role: "阿岚", X: 164, Y: 120, W: 50, H: 115, Key: true},
				{Label: "C2", Role: "码头工", X: 246, Y: 116, W: 54, H: 120},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 236, Y: 158}, {Label: "C2", Role: "码头工", X: 292, Y: 160}},
			PathD:     "M 306 238 C 342 234 374 226 416 218", FovD: "416,218 342,182 344,229 390,241",
			StartX: 306, StartY: 238, EndX: 416, EndY: 218, PathLabelX: 354, PathLabelY: 243,
			PathLabel: "TRUCK →", FramePathD: "M 52 226 L 420 218",
			FrameLabelX: 66, FrameLabelY: 213, FrameLabel: "CAM A · TRUCK →", FrameGuide: "medium",
		},
		{
			Number: 3, Code: "S03", Title: "越过肩线", English: "OVER THE SHOULDER",
			Description: "越过 C2 肩线观察 C1。摄影机沿弧线绕到人物另一侧，轨迹在最终机位中保持顺时针。",
			Duration:    "5.6s", Timecode: "00:00:07:18", Lens: "75mm", Camera: "CAM B", Setup: "B-003A",
			Movement: "Arc right / 弧形环绕", MoveGlyph: "↷", Direction: "顺时针弧移",
			AxisEntry: "右轴 →", AxisExit: "上轴 ↑", Continuity: "轴向转折", ContinuityTone: "turn",
			OcclusionTitle: "过肩遮挡", OcclusionDetail: "C2 前景肩部占左侧 26%，承担视线引导", OcclusionBadge: "26%",
			FocusNote: "C1 面部合焦 · C2 虚化",
			BoardActors: []boardActor{
				{Label: "C2", Role: "码头工 · 前景", X: 96, Y: 94, W: 100, H: 174, Key: true},
				{Label: "C1", Role: "阿岚", X: 252, Y: 118, W: 54, H: 122},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 246, Y: 160}, {Label: "C2", Role: "码头工", X: 320, Y: 176}},
			PathD:     "M 386 82 C 402 108 380 130 346 132", FovD: "346,132 252,110 248,171 307,187",
			StartX: 386, StartY: 82, EndX: 346, EndY: 132, PathLabelX: 388, PathLabelY: 96,
			PathLabel: "ARC ↷", FramePathD: "M 72 214 C 172 236 306 208 397 105",
			FrameLabelX: 86, FrameLabelY: 201, FrameLabel: "CAM B · ARC ↷", FrameGuide: "ots",
		},
		{
			Number: 4, Code: "S04", Title: "抬头望塔", English: "TOWER LOOK",
			Description: "C1 抬头，摄影机由胸口高度垂直上升。保持人物脚部出画的连续势能，接入下一镜后撤。",
			Duration:    "2.8s", Timecode: "00:00:13:04", Lens: "24mm", Camera: "CAM B", Setup: "B-006B",
			Movement: "Crane up / 垂直上升", MoveGlyph: "↑", Direction: "垂直上升",
			AxisEntry: "上轴 ↑", AxisExit: "上轴 ↑", Continuity: "垂直延续", ContinuityTone: "good",
			OcclusionTitle: "塔架切割画面", OcclusionDetail: "塔架与 C1 交叠 9%，上升后形成负空间", OcclusionBadge: "9%",
			FocusNote: "广角深焦 · T5.6",
			BoardActors: []boardActor{
				{Label: "C1", Role: "阿岚", X: 152, Y: 120, W: 46, H: 112, Key: true},
				{Label: "C2", Role: "码头工", X: 298, Y: 132, W: 42, H: 100, Back: true},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 224, Y: 180}, {Label: "C2", Role: "码头工", X: 312, Y: 168}},
			PathD:     "M 412 184 C 420 160 414 126 398 98", FovD: "398,98 312,114 300,167 358,194",
			StartX: 412, StartY: 184, EndX: 398, EndY: 98, PathLabelX: 426, PathLabelY: 142,
			PathLabel: "CRANE ↑", FramePathD: "M 330 235 L 330 54",
			FrameLabelX: 342, FrameLabelY: 222, FrameLabel: "CAM B · CRANE ↑", FrameGuide: "low",
		},
		{
			Number: 5, Code: "S05", Title: "退入雾中", English: "INTO THE MIST",
			Description: "摄影机后撤，码头结构逐渐吞没人物。轨迹反向回到左轴，为终镜留出静止空间。",
			Duration:    "6.3s", Timecode: "00:00:15:12", Lens: "40mm", Camera: "CAM C", Setup: "C-001D",
			Movement: "Dolly out / 后撤", MoveGlyph: "←", Direction: "反向撤离",
			AxisEntry: "上轴 ↑", AxisExit: "左轴 ←", Continuity: "反向回撤", ContinuityTone: "reverse",
			OcclusionTitle: "雾层吞没", OcclusionDetail: "雾片自右向左覆盖，C1 能见度降至 32%", OcclusionBadge: "32%",
			FocusNote: "拉焦至仓库 · T4.0",
			BoardActors: []boardActor{
				{Label: "C1", Role: "阿岚", X: 184, Y: 126, W: 42, H: 103, Key: true},
				{Label: "C2", Role: "码头工", X: 276, Y: 136, W: 40, H: 96, Back: true},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 210, Y: 162}, {Label: "C2", Role: "码头工", X: 294, Y: 180}},
			PathD:     "M 334 182 C 365 202 402 224 438 246", FovD: "438,246 378,159 329,168 334,182",
			StartX: 334, StartY: 182, EndX: 438, EndY: 246, PathLabelX: 382, PathLabelY: 226,
			PathLabel: "PULL OUT ←", FramePathD: "M 306 146 C 352 178 400 213 440 244",
			FrameLabelX: 285, FrameLabelY: 132, FrameLabel: "CAM C · PULL OUT ←", FrameGuide: "wide",
		},
		{
			Number: 6, Code: "S06", Title: "灯灭之前", English: "BEFORE DARK",
			Description: "最终机位锁定，构图给雾留出上方空间。仅做 12 厘米微推，等待灯塔熄灭。",
			Duration:    "3.4s", Timecode: "00:00:21:15", Lens: "85mm", Camera: "CAM C", Setup: "C-004A",
			Movement: "Static / 静止微推", MoveGlyph: "•", Direction: "静止定帧",
			AxisEntry: "左轴 ←", AxisExit: "左轴 ←", Continuity: "收束定帧", ContinuityTone: "neutral",
			OcclusionTitle: "前景绳索", OcclusionDetail: "左下绳索压角 7%，不遮挡人物视线", OcclusionBadge: "7%",
			FocusNote: "C1 眼平 · 呼吸跟焦",
			BoardActors: []boardActor{
				{Label: "C1", Role: "阿岚", X: 200, Y: 120, W: 48, H: 116, Key: true},
			},
			MapActors: []mapActor{{Label: "C1", Role: "阿岚", X: 216, Y: 160}},
			PathD:     "M 354 190 C 350 187 347 183 345 180", FovD: "345,180 252,140 248,196 312,201",
			StartX: 354, StartY: 190, EndX: 345, EndY: 180, PathLabelX: 366, PathLabelY: 194,
			PathLabel: "HOLD •", FramePathD: "M 326 186 C 330 184 333 182 336 180",
			FrameLabelX: 284, FrameLabelY: 170, FrameLabel: "CAM C · HOLD •", FrameGuide: "close",
		},
	}

	return scene{
		ID: "SCENE 12", Title: "雾港 · 3 号码头", Location: "外景 / 码头东侧",
		Director: "林知远", DOP: "陈未", ShootDay: "DAY 07", TotalTime: "25:42",
		Revision: "REV 04", SyncStatus: "6 / 6 已同步",
		Shots: shots,
		MotionTicks: []motionTick{
			{Code: "S01", Glyph: "→", Direction: "向心推入", Detail: "建立轴线", Tone: "neutral"},
			{Code: "S02", Glyph: "→", Direction: "横向右移", Detail: "同轴连续", Tone: "good"},
			{Code: "S03", Glyph: "↷", Direction: "顺时针弧移", Detail: "轴向转折", Tone: "turn"},
			{Code: "S04", Glyph: "↑", Direction: "垂直上升", Detail: "垂直延续", Tone: "good"},
			{Code: "S05", Glyph: "←", Direction: "反向撤离", Detail: "反向回撤", Tone: "reverse"},
			{Code: "S06", Glyph: "•", Direction: "静止定帧", Detail: "收束定帧", Tone: "neutral"},
		},
	}
}

func validateScene(s scene) error {
	for i, sh := range s.Shots {
		if sh.Number != i+1 {
			return fmt.Errorf("shot %d is out of order: number=%d", i+1, sh.Number)
		}
		if sh.Code != fmt.Sprintf("S%02d", sh.Number) {
			return fmt.Errorf("shot %d has mismatched code %q", sh.Number, sh.Code)
		}
		if len(s.MotionTicks) != len(s.Shots) {
			return fmt.Errorf("motion tick count %d does not match shots %d", len(s.MotionTicks), len(s.Shots))
		}
		if s.MotionTicks[i].Code != sh.Code {
			return fmt.Errorf("motion tick %d is %q, want %q", i+1, s.MotionTicks[i].Code, sh.Code)
		}
	}
	return nil
}
