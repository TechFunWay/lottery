package rules

import "encoding/json"

// 胆拖号码结构与旧单式/复式号码分开解析，避免改变既有 JSON 行为。
type ssqDanTuoZoneNumbers struct {
	Red []int `json:"red"`
}

type ssqDanTuoNumbers struct {
	Red  []int                 `json:"red"`
	Blue []int                 `json:"blue"`
	Dan  *ssqDanTuoZoneNumbers `json:"dan"`
	Tuo  *ssqDanTuoZoneNumbers `json:"tuo"`
}

type dltDanTuoZoneNumbers struct {
	Front []int `json:"front"`
	Back  []int `json:"back"`
}

type dltDanTuoNumbers struct {
	Front []int                 `json:"front"`
	Back  []int                 `json:"back"`
	Dan   *dltDanTuoZoneNumbers `json:"dan"`
	Tuo   *dltDanTuoZoneNumbers `json:"tuo"`
}

type qlcDanTuoZoneNumbers struct {
	Main []int `json:"main"`
}

type qlcDanTuoNumbers struct {
	Main    []int                 `json:"main"`
	Special []int                 `json:"special"`
	Dan     *qlcDanTuoZoneNumbers `json:"dan"`
	Tuo     *qlcDanTuoZoneNumbers `json:"tuo"`
}

// hasDanTuoFields 只判断新字段是否存在；字段存在但内容非法时由胆拖算奖返回未中奖，
// 不能静默退回旧复式逻辑，否则会漏算胆码约束或产生错误奖金。
func hasDanTuoFields(numbersJSON string) bool {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(numbersJSON), &fields); err != nil {
		return false
	}
	_, hasDan := fields["dan"]
	_, hasTuo := fields["tuo"]
	return hasDan || hasTuo
}

type danTuoZoneRule struct {
	size      int
	minDan    int
	maxDan    int
	minTotal  int
	minNumber int
	maxNumber int
}

// expandDanTuoZone 校验胆码/拖码并展开固定胆码后的全部组合。
func expandDanTuoZone(all, dan, tuo []int, rule danTuoZoneRule) ([][]int, bool) {
	if len(all) < rule.size || len(all) < rule.minTotal ||
		len(dan) < rule.minDan || len(dan) > rule.maxDan ||
		len(all) != len(dan)+len(tuo) ||
		!validUniqueRange(all, rule.minNumber, rule.maxNumber) ||
		!validUniqueRange(dan, rule.minNumber, rule.maxNumber) ||
		!validUniqueRange(tuo, rule.minNumber, rule.maxNumber) {
		return nil, false
	}

	// all 必须恰好是胆码与拖码的并集，且胆拖不能重叠。
	for _, n := range dan {
		if !containsInt(all, n) || containsInt(tuo, n) {
			return nil, false
		}
	}
	for _, n := range tuo {
		if !containsInt(all, n) {
			return nil, false
		}
	}

	pick := rule.size - len(dan)
	if pick < 0 || len(tuo) < pick {
		return nil, false
	}

	tuoCombinations := combinations(tuo, pick)
	result := make([][]int, 0, len(tuoCombinations))
	for _, tuoCombination := range tuoCombinations {
		combination := make([]int, 0, rule.size)
		combination = append(combination, dan...)
		combination = append(combination, tuoCombination...)
		result = append(result, combination)
	}
	return result, true
}

// regularZoneCombinations 保留旧复式展开方式，供仅一个区为胆拖的大乐透使用。
func regularZoneCombinations(numbers []int, size, minNumber, maxNumber int) ([][]int, bool) {
	if len(numbers) < size || !validUniqueRange(numbers, minNumber, maxNumber) {
		return nil, false
	}
	if len(numbers) == size {
		return [][]int{numbers}, true
	}
	return combinations(numbers, size), true
}

func validUniqueRange(numbers []int, minNumber, maxNumber int) bool {
	seen := make(map[int]struct{}, len(numbers))
	for _, n := range numbers {
		if n < minNumber || n > maxNumber {
			return false
		}
		if _, exists := seen[n]; exists {
			return false
		}
		seen[n] = struct{}{}
	}
	return true
}

type danTuoPrizeTotals struct {
	bestLevel   int
	bestName    string
	totalAmount float64
}

func (p *danTuoPrizeTotals) add(level int, name string, amount float64) {
	p.totalAmount += amount
	if p.bestLevel == 0 || level < p.bestLevel {
		p.bestLevel = level
		p.bestName = name
	}
}

func (p *danTuoPrizeTotals) result() (int, string, float64) {
	if p.bestLevel == 0 {
		return 0, "未中奖", 0
	}
	return p.bestLevel, p.bestName, p.totalAmount
}

func calculateShuangSeQiuDanTuo(purchaseJSON, drawJSON string, multiple int, fuYun bool) (int, string, float64) {
	var purchase ssqDanTuoNumbers
	var draw ShuangSeQiuNumbers
	if err := json.Unmarshal([]byte(purchaseJSON), &purchase); err != nil {
		return 0, "未中奖", 0
	}
	if err := json.Unmarshal([]byte(drawJSON), &draw); err != nil {
		return 0, "未中奖", 0
	}
	if purchase.Dan == nil || purchase.Tuo == nil {
		return 0, "未中奖", 0
	}

	redCombinations, ok := expandDanTuoZone(purchase.Red, purchase.Dan.Red, purchase.Tuo.Red, danTuoZoneRule{
		size: 6, minDan: 1, maxDan: 5, minTotal: 7, minNumber: 1, maxNumber: 33,
	})
	if !ok || len(purchase.Blue) == 0 || !validUniqueRange(purchase.Blue, 1, 16) {
		return 0, "未中奖", 0
	}

	blueCombinations := make([][]int, len(purchase.Blue))
	for i, blue := range purchase.Blue {
		blueCombinations[i] = []int{blue}
	}

	prizes := ssqPrizeTable(fuYun)
	totals := danTuoPrizeTotals{}
	for _, reds := range redCombinations {
		for _, blues := range blueCombinations {
			redMatch := countMatch(reds, draw.Red)
			blueMatch := 0
			if len(blues) > 0 && len(draw.Blue) > 0 && blues[0] == draw.Blue[0] {
				blueMatch = 1
			}
			if prize, exists := prizes[formatKey(redMatch, blueMatch)]; exists {
				totals.add(prize.Level, prize.Name, prize.Amount*float64(multiple))
			}
		}
	}
	return totals.result()
}

func calculateDaLeTouDanTuo(purchaseJSON, drawJSON string, multiple int, appendPrize bool) (int, string, float64) {
	var purchase dltDanTuoNumbers
	var draw DaLeTouNumbers
	if err := json.Unmarshal([]byte(purchaseJSON), &purchase); err != nil {
		return 0, "未中奖", 0
	}
	if err := json.Unmarshal([]byte(drawJSON), &draw); err != nil {
		return 0, "未中奖", 0
	}

	var frontDan, frontTuo, backDan, backTuo []int
	if purchase.Dan != nil {
		frontDan = purchase.Dan.Front
		backDan = purchase.Dan.Back
	}
	if purchase.Tuo != nil {
		frontTuo = purchase.Tuo.Front
		backTuo = purchase.Tuo.Back
	}

	// 空数组表示该区不是胆拖区，兼容前区胆拖/后区胆拖/双区胆拖三种格式。
	frontIsDanTuo := len(frontDan) > 0 || len(frontTuo) > 0
	backIsDanTuo := len(backDan) > 0 || len(backTuo) > 0
	if !frontIsDanTuo && !backIsDanTuo {
		return 0, "未中奖", 0
	}

	var frontCombinations, backCombinations [][]int
	var ok bool
	if frontIsDanTuo {
		frontCombinations, ok = expandDanTuoZone(purchase.Front, frontDan, frontTuo, danTuoZoneRule{
			size: 5, minDan: 1, maxDan: 4, minTotal: 6, minNumber: 1, maxNumber: 35,
		})
	} else {
		frontCombinations, ok = regularZoneCombinations(purchase.Front, 5, 1, 35)
	}
	if !ok {
		return 0, "未中奖", 0
	}

	if backIsDanTuo {
		backCombinations, ok = expandDanTuoZone(purchase.Back, backDan, backTuo, danTuoZoneRule{
			size: 2, minDan: 0, maxDan: 1, minTotal: 3, minNumber: 1, maxNumber: 12,
		})
	} else {
		backCombinations, ok = regularZoneCombinations(purchase.Back, 2, 1, 12)
	}
	if !ok {
		return 0, "未中奖", 0
	}

	totals := danTuoPrizeTotals{}
	for _, fronts := range frontCombinations {
		for _, backs := range backCombinations {
			frontMatch := countMatch(fronts, draw.Front)
			backMatch := countMatch(backs, draw.Back)
			for _, prize := range daLeTouPrizes {
				if frontMatch != prize.front || backMatch != prize.back {
					continue
				}
				amount := prize.amount * float64(multiple)
				if appendPrize && prize.level <= 3 {
					amount *= 1.6
				}
				totals.add(prize.level, prize.name, amount)
				break
			}
		}
	}
	return totals.result()
}

func calculateQiLeCaiDanTuo(purchaseJSON, drawJSON string, multiple int) (int, string, float64) {
	var purchase qlcDanTuoNumbers
	var draw QiLeCaiNumbers
	if err := json.Unmarshal([]byte(purchaseJSON), &purchase); err != nil {
		return 0, "未中奖", 0
	}
	if err := json.Unmarshal([]byte(drawJSON), &draw); err != nil {
		return 0, "未中奖", 0
	}
	if purchase.Dan == nil || purchase.Tuo == nil {
		return 0, "未中奖", 0
	}

	mainCombinations, ok := expandDanTuoZone(purchase.Main, purchase.Dan.Main, purchase.Tuo.Main, danTuoZoneRule{
		size: 7, minDan: 1, maxDan: 6, minTotal: 8, minNumber: 1, maxNumber: 30,
	})
	if !ok || len(purchase.Special) > 1 || (len(purchase.Special) == 1 && !validUniqueRange(purchase.Special, 1, 30)) {
		return 0, "未中奖", 0
	}

	totals := danTuoPrizeTotals{}
	for _, mains := range mainCombinations {
		mainMatch := countMatch(mains, draw.Main)
		specialMatch := 0
		if len(purchase.Special) > 0 && len(draw.Special) > 0 && purchase.Special[0] == draw.Special[0] {
			specialMatch = 1
		}
		for _, prize := range qiLeCaiPrizes {
			if mainMatch == prize.main && specialMatch == prize.special {
				totals.add(prize.level, prize.name, prize.amount*float64(multiple))
				break
			}
		}
	}
	return totals.result()
}
