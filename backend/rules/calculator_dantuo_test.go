package rules

import "testing"

func TestExpandDanTuoZoneCombinationCount(t *testing.T) {
	tests := []struct {
		name string
		all  []int
		dan  []int
		tuo  []int
		rule danTuoZoneRule
		want int
	}{
		{
			name: "双色球红球",
			all:  []int{1, 2, 3, 4, 5, 6, 7},
			dan:  []int{1, 2},
			tuo:  []int{3, 4, 5, 6, 7},
			rule: danTuoZoneRule{size: 6, minDan: 1, maxDan: 5, minTotal: 7, minNumber: 1, maxNumber: 33},
			want: 5,
		},
		{
			name: "双色球红球五胆边界",
			all:  []int{1, 2, 3, 4, 5, 6, 7},
			dan:  []int{1, 2, 3, 4, 5},
			tuo:  []int{6, 7},
			rule: danTuoZoneRule{size: 6, minDan: 1, maxDan: 5, minTotal: 7, minNumber: 1, maxNumber: 33},
			want: 2,
		},
		{
			name: "大乐透前区",
			all:  []int{1, 2, 3, 4, 5, 6},
			dan:  []int{1, 2},
			tuo:  []int{3, 4, 5, 6},
			rule: danTuoZoneRule{size: 5, minDan: 1, maxDan: 4, minTotal: 6, minNumber: 1, maxNumber: 35},
			want: 4,
		},
		{
			name: "大乐透前区四胆边界",
			all:  []int{1, 2, 3, 4, 5, 6},
			dan:  []int{1, 2, 3, 4},
			tuo:  []int{5, 6},
			rule: danTuoZoneRule{size: 5, minDan: 1, maxDan: 4, minTotal: 6, minNumber: 1, maxNumber: 35},
			want: 2,
		},
		{
			name: "大乐透后区",
			all:  []int{7, 8, 9},
			dan:  []int{7},
			tuo:  []int{8, 9},
			rule: danTuoZoneRule{size: 2, minDan: 0, maxDan: 1, minTotal: 3, minNumber: 1, maxNumber: 12},
			want: 2,
		},
		{
			name: "七乐彩主号",
			all:  []int{1, 2, 3, 4, 5, 6, 7, 8},
			dan:  []int{1, 2},
			tuo:  []int{3, 4, 5, 6, 7, 8},
			rule: danTuoZoneRule{size: 7, minDan: 1, maxDan: 6, minTotal: 8, minNumber: 1, maxNumber: 30},
			want: 6,
		},
		{
			name: "七乐彩主号六胆边界",
			all:  []int{1, 2, 3, 4, 5, 6, 7, 8},
			dan:  []int{1, 2, 3, 4, 5, 6},
			tuo:  []int{7, 8},
			rule: danTuoZoneRule{size: 7, minDan: 1, maxDan: 6, minTotal: 8, minNumber: 1, maxNumber: 30},
			want: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := expandDanTuoZone(tt.all, tt.dan, tt.tuo, tt.rule)
			if !ok {
				t.Fatal("expandDanTuoZone 返回非法")
			}
			if len(got) != tt.want {
				t.Fatalf("组合数=%d， want %d", len(got), tt.want)
			}
			for i, combination := range got {
				if len(combination) != tt.rule.size {
					t.Fatalf("第 %d 个组合长度=%d， want %d", i, len(combination), tt.rule.size)
				}
				for _, danNumber := range tt.dan {
					if !containsInt(combination, danNumber) {
						t.Fatalf("第 %d 个组合丢失胆码 %d: %v", i, danNumber, combination)
					}
				}
			}
		})
	}
}

func TestShuangSeQiuDanTuo(t *testing.T) {
	draw := `{"red":[1,2,3,4,5,6],"blue":[8]}`
	tests := []struct {
		name       string
		purchase   string
		multiple   int
		wantLevel  int
		wantName   string
		wantAmount float64
	}{
		{
			name:       "胆拖命中并倍投",
			purchase:   `{"red":[1,2,3,4,5,6,7],"blue":[8],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6,7]}}`,
			multiple:   2,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 10024000,
		},
		{
			name:       "蓝球复式展开",
			purchase:   `{"red":[1,2,3,4,5,6,7],"blue":[8,9],"dan":{"red":[1,2,3]},"tuo":{"red":[4,5,6,7]}}`,
			multiple:   1,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 5209600,
		},
		{
			name:       "完全未命中",
			purchase:   `{"red":[1,2,3,4,5,6,7],"blue":[8],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6,7]}}`,
			multiple:   1,
			wantLevel:  0,
			wantName:   "未中奖",
			wantAmount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useDraw := draw
			if tt.name == "完全未命中" {
				useDraw = `{"red":[20,21,22,23,24,25],"blue":[16]}`
			}
			level, name, amount := CalculateShuangSeQiu(tt.purchase, useDraw, tt.multiple, false)
			if level != tt.wantLevel || name != tt.wantName || amount != tt.wantAmount {
				t.Fatalf("got level=%d name=%s amount=%.0f, want level=%d name=%s amount=%.0f", level, name, amount, tt.wantLevel, tt.wantName, tt.wantAmount)
			}
		})
	}
}

func TestShuangSeQiuDanTuoFuYunAward(t *testing.T) {
	purchase := `{"red":[1,2,3,20,21,22,23],"blue":[15],"dan":{"red":[1,2,3]},"tuo":{"red":[20,21,22,23]}}`
	draw := `{"red":[1,2,3,30,31,32],"blue":[16]}`

	level, _, amount := CalculateShuangSeQiu(purchase, draw, 1, false)
	if level != 0 || amount != 0 {
		t.Fatalf("非活动期应不中奖, got level=%d amount=%.0f", level, amount)
	}
	level, name, amount := CalculateShuangSeQiu(purchase, draw, 2, true)
	if level != 7 || name != "福运奖" || amount != 40 {
		t.Fatalf("活动期4注各中5元并倍投, got level=%d name=%s amount=%.0f", level, name, amount)
	}
}

func TestShuangSeQiuDanTuoInvalid(t *testing.T) {
	draw := `{"red":[1,2,3,4,5,6],"blue":[8]}`
	tests := []struct {
		name     string
		purchase string
	}{
		{"胆码为空", `{"red":[1,2,3,4,5,6,7],"blue":[8],"dan":{"red":[]},"tuo":{"red":[1,2,3,4,5,6,7]}}`},
		{"胆码超过5个", `{"red":[1,2,3,4,5,6,7],"blue":[8],"dan":{"red":[1,2,3,4,5,6]},"tuo":{"red":[7]}}`},
		{"胆拖总数不足7", `{"red":[1,2,3,4,5,6],"blue":[8],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6]}}`},
		{"总号码与胆拖不一致", `{"red":[1,2,3,4,5,6,7,8],"blue":[8],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6,7]}}`},
		{"胆拖重叠", `{"red":[1,2,3,4,5,6,7],"blue":[8],"dan":{"red":[1,2]},"tuo":{"red":[2,3,4,5,6,7]}}`},
		{"蓝球为空", `{"red":[1,2,3,4,5,6,7],"blue":[],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6,7]}}`},
		{"蓝球重复", `{"red":[1,2,3,4,5,6,7],"blue":[8,8],"dan":{"red":[1,2]},"tuo":{"red":[3,4,5,6,7]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, name, amount := CalculateShuangSeQiu(tt.purchase, draw, 1, false)
			if level != 0 || name != "未中奖" || amount != 0 {
				t.Fatalf("非法胆拖应不中奖, got level=%d name=%s amount=%.0f", level, name, amount)
			}
		})
	}
}

func TestDaLeTouDanTuo(t *testing.T) {
	draw := `{"front":[1,2,3,4,5],"back":[7,8]}`
	tests := []struct {
		name        string
		purchase    string
		multiple    int
		appendPrize bool
		wantLevel   int
		wantName    string
		wantAmount  float64
	}{
		{
			name:       "前区胆拖命中并倍投",
			purchase:   `{"front":[1,2,3,4,5,6],"back":[7,8],"dan":{"front":[1,2],"back":[]},"tuo":{"front":[3,4,5,6],"back":[]}}`,
			multiple:   2,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 20018000,
		},
		{
			name:       "前区胆拖加后区复式",
			purchase:   `{"front":[1,2,3,4,5,6],"back":[7,8,9],"dan":{"front":[1,2]},"tuo":{"front":[3,4,5,6]}}`,
			multiple:   1,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 11010800,
		},
		{
			name:       "仅后区胆拖",
			purchase:   `{"front":[1,2,3,4,5],"back":[7,8,9],"dan":{"front":[],"back":[7]},"tuo":{"front":[],"back":[8,9]}}`,
			multiple:   1,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 10500000,
		},
		{
			name:       "后区零胆拖码",
			purchase:   `{"front":[1,2,3,4,5],"back":[7,8,9],"dan":{"front":[],"back":[]},"tuo":{"front":[],"back":[7,8,9]}}`,
			multiple:   1,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 11000000,
		},
		{
			name:       "双区胆拖",
			purchase:   `{"front":[1,2,3,4,5,6],"back":[7,8,9],"dan":{"front":[1,2],"back":[7]},"tuo":{"front":[3,4,5,6],"back":[8,9]}}`,
			multiple:   1,
			wantLevel:  1,
			wantName:   "一等奖",
			wantAmount: 10509900,
		},
		{
			name:        "追加只放大高奖级",
			purchase:    `{"front":[1,2,3,4,5,6],"back":[7,8],"dan":{"front":[1,2]},"tuo":{"front":[3,4,5,6]}}`,
			multiple:    1,
			appendPrize: true,
			wantLevel:   1,
			wantName:    "一等奖",
			wantAmount:  16009000,
		},
		{
			name:       "完全未命中",
			purchase:   `{"front":[1,2,3,4,5,6],"back":[7,8],"dan":{"front":[1,2]},"tuo":{"front":[3,4,5,6]}}`,
			multiple:   1,
			wantLevel:  0,
			wantName:   "未中奖",
			wantAmount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useDraw := draw
			if tt.name == "完全未命中" {
				useDraw = `{"front":[20,21,22,23,24],"back":[11,12]}`
			}
			level, name, amount := CalculateDaLeTou(tt.purchase, useDraw, tt.multiple, tt.appendPrize)
			if level != tt.wantLevel || name != tt.wantName || amount != tt.wantAmount {
				t.Fatalf("got level=%d name=%s amount=%.0f, want level=%d name=%s amount=%.0f", level, name, amount, tt.wantLevel, tt.wantName, tt.wantAmount)
			}
		})
	}
}

func TestDaLeTouDanTuoInvalid(t *testing.T) {
	draw := `{"front":[1,2,3,4,5],"back":[7,8]}`
	tests := []struct {
		name     string
		purchase string
	}{
		{"前区胆码为空", `{"front":[1,2,3,4,5,6],"back":[7,8],"dan":{"front":[]},"tuo":{"front":[1,2,3,4,5,6]}}`},
		{"前区胆码超过4个", `{"front":[1,2,3,4,5,6],"back":[7,8],"dan":{"front":[1,2,3,4,5]},"tuo":{"front":[6]}}`},
		{"前区胆拖总数不足6", `{"front":[1,2,3,4,5],"back":[7,8],"dan":{"front":[1,2]},"tuo":{"front":[3,4,5]}}`},
		{"后区胆码超过1个", `{"front":[1,2,3,4,5],"back":[7,8,9],"dan":{"back":[7,8]},"tuo":{"back":[9]}}`},
		{"后区胆拖总数不足3", `{"front":[1,2,3,4,5],"back":[7,8],"dan":{"back":[7]},"tuo":{"back":[8]}}`},
		{"前区总号码与胆拖不一致", `{"front":[1,2,3,4,5,6,7],"back":[7,8],"dan":{"front":[1,2]},"tuo":{"front":[3,4,5,6]}}`},
		{"胆拖字段为空", `{"front":[1,2,3,4,5],"back":[7,8],"dan":{},"tuo":{}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, name, amount := CalculateDaLeTou(tt.purchase, draw, 1, false)
			if level != 0 || name != "未中奖" || amount != 0 {
				t.Fatalf("非法胆拖应不中奖, got level=%d name=%s amount=%.0f", level, name, amount)
			}
		})
	}
}

func TestQiLeCaiDanTuo(t *testing.T) {
	draw := `{"main":[1,2,3,4,5,6,7],"special":[8]}`
	purchase := `{"main":[1,2,3,4,5,6,7,8],"special":[9],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7,8]}}`

	level, name, amount := CalculateQiLeCai(purchase, draw, 2)
	if level != 1 || name != "一等奖" || amount != 10010000 {
		t.Fatalf("got level=%d name=%s amount=%.0f, want level=1 name=一等奖 amount=10010000", level, name, amount)
	}

	level, name, amount = CalculateQiLeCai(purchase, `{"main":[20,21,22,23,24,25,26],"special":[30]}`, 1)
	if level != 0 || name != "未中奖" || amount != 0 {
		t.Fatalf("完全未命中: got level=%d name=%s amount=%.0f", level, name, amount)
	}
}

func TestQiLeCaiDanTuoSpecialHit(t *testing.T) {
	purchase := `{"main":[1,2,3,4,5,6,7,8],"special":[8],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7,8]}}`
	draw := `{"main":[1,2,3,4,5,6,7],"special":[8]}`

	level, name, amount := CalculateQiLeCai(purchase, draw, 1)
	if level != 2 || name != "二等奖" || amount != 50000 {
		t.Fatalf("got level=%d name=%s amount=%.0f, want level=2 name=二等奖 amount=50000", level, name, amount)
	}
}

func TestQiLeCaiDanTuoWithoutSpecial(t *testing.T) {
	purchase := `{"main":[1,2,3,4,5,6,7,8],"special":[],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7,8]}}`
	draw := `{"main":[1,2,3,4,5,6,7],"special":[8]}`

	level, name, amount := CalculateQiLeCai(purchase, draw, 1)
	if level != 1 || name != "一等奖" || amount != 5005000 {
		t.Fatalf("got level=%d name=%s amount=%.0f, want level=1 name=一等奖 amount=5005000", level, name, amount)
	}
}

func TestQiLeCaiDanTuoInvalid(t *testing.T) {
	draw := `{"main":[1,2,3,4,5,6,7],"special":[8]}`
	tests := []struct {
		name     string
		purchase string
	}{
		{"胆码为空", `{"main":[1,2,3,4,5,6,7,8],"special":[9],"dan":{"main":[]},"tuo":{"main":[1,2,3,4,5,6,7,8]}}`},
		{"胆码超过6个", `{"main":[1,2,3,4,5,6,7,8],"special":[9],"dan":{"main":[1,2,3,4,5,6,7]},"tuo":{"main":[8]}}`},
		{"胆拖总数不足8", `{"main":[1,2,3,4,5,6,7],"special":[9],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7]}}`},
		{"总号码与胆拖不一致", `{"main":[1,2,3,4,5,6,7,8,9],"special":[10],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7,8]}}`},
		{"特别号数量不正确", `{"main":[1,2,3,4,5,6,7,8],"special":[9,10],"dan":{"main":[1,2]},"tuo":{"main":[3,4,5,6,7,8]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, name, amount := CalculateQiLeCai(tt.purchase, draw, 1)
			if level != 0 || name != "未中奖" || amount != 0 {
				t.Fatalf("非法胆拖应不中奖, got level=%d name=%s amount=%.0f", level, name, amount)
			}
		})
	}
}

func TestLegacyFormatsRemainUnchanged(t *testing.T) {
	t.Run("双色球单式", func(t *testing.T) {
		level, name, amount := CalculateShuangSeQiu(`{"red":[1,2,3,4,5,6],"blue":[7]}`, `{"red":[1,2,3,4,5,6],"blue":[7]}`, 1, false)
		if level != 1 || name != "一等奖" || amount != 5000000 {
			t.Fatalf("got level=%d name=%s amount=%.0f", level, name, amount)
		}
	})
	t.Run("双色球复式", func(t *testing.T) {
		level, name, amount := CalculateShuangSeQiu(`{"red":[1,2,3,4,5,6,7],"blue":[7,8]}`, `{"red":[1,2,3,4,5,6],"blue":[7]}`, 1, false)
		if level != 1 || name != "一等奖" || amount != 5219200 {
			t.Fatalf("got level=%d name=%s amount=%.0f", level, name, amount)
		}
	})
	t.Run("大乐透单式", func(t *testing.T) {
		level, name, amount := CalculateDaLeTou(`{"front":[1,2,3,4,5],"back":[7,8]}`, `{"front":[1,2,3,4,5],"back":[7,8]}`, 1, false)
		if level != 1 || name != "一等奖" || amount != 10000000 {
			t.Fatalf("got level=%d name=%s amount=%.0f", level, name, amount)
		}
	})
	t.Run("大乐透复式", func(t *testing.T) {
		level, name, amount := CalculateDaLeTou(`{"front":[1,2,3,4,5,6],"back":[7,8]}`, `{"front":[1,2,3,4,5],"back":[7,8]}`, 1, false)
		if level != 1 || name != "一等奖" || amount != 10015000 {
			t.Fatalf("got level=%d name=%s amount=%.0f", level, name, amount)
		}
	})
	t.Run("七乐彩旧格式", func(t *testing.T) {
		level, name, amount := CalculateQiLeCai(`{"main":[1,2,3,4,5,6,7],"special":[9]}`, `{"main":[1,2,3,4,5,6,7],"special":[8]}`, 1)
		if level != 1 || name != "一等奖" || amount != 5000000 {
			t.Fatalf("got level=%d name=%s amount=%.0f", level, name, amount)
		}
	})
}
