package main

import (
	"fmt"
	"math"
	"sort"
)

// Commute Cost Calculator core: six modes priced side by side.
// Fares, per-km costs, speeds and comfort are fixed planning estimates.

type Input struct {
	DistanceKm   float64 `json:"distance_km"`
	DaysPerMonth float64 `json:"days_per_month"`
}

type Mode struct {
	Mode          string  `json:"mode"`
	MonthlyCost   float64 `json:"monthly_cost"`
	YearlyCost    float64 `json:"yearly_cost"`
	OneWayMin     float64 `json:"one_way_min"`
	MonthlyHours  float64 `json:"monthly_hours"`
	Comfort       float64 `json:"comfort"`
	MonthlyCO2Kg  float64 `json:"monthly_co2_kg"`
	ValueScore    float64 `json:"value_score"`
	SavingsVsCar  float64 `json:"savings_vs_car"`
}

type Result struct {
	DistanceKm   float64 `json:"distance_km"`
	DaysPerMonth float64 `json:"days_per_month"`
	Modes        []Mode  `json:"modes"`
	Cheapest     string  `json:"cheapest"`
	Fastest      string  `json:"fastest"`
	BestValue    string  `json:"best_value"`
}

type modeSpec struct {
	name     string
	speedKmh float64
	waitMin  float64
	comfort  float64
	co2PerKm float64
	cost     func(distKm, days float64) float64
}

var specs = []modeSpec{
	{"car", 32, 3, 9, 0.192, func(d, days float64) float64 { return days * (2*d*0.55 + 8) }},
	{"bus", 18, 7, 6, 0.041, func(d, days float64) float64 { return days * 2 * 4.50 }},
	{"metro", 38, 5, 7, 0.029, func(d, days float64) float64 { return days * 2 * 5.00 }},
	{"bike", 16, 2, 5, 0, func(d, days float64) float64 { return days * 2 * d * 0.05 }},
	{"walk", 5, 0, 4, 0, func(d, days float64) float64 { return 0 }},
	{"rideshare", 30, 4, 8, 0.192, func(d, days float64) float64 {
		trip := math.Max(12, d*2.20)
		return days * 2 * trip
	}},
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Compute(in Input) (Result, error) {
	if in.DistanceKm <= 0 || in.DistanceKm > 500 {
		return Result{}, fmt.Errorf("distance_km must be between 0 and 500")
	}
	if in.DaysPerMonth <= 0 || in.DaysPerMonth > 31 {
		return Result{}, fmt.Errorf("days_per_month must be between 0 and 31")
	}
	modes := make([]Mode, 0, len(specs))
	maxCost, maxTime := 0.0, 0.0
	for _, s := range specs {
		monthly := s.cost(in.DistanceKm, in.DaysPerMonth)
		oneWay := in.DistanceKm/s.speedKmh*60 + s.waitMin
		if monthly > maxCost {
			maxCost = monthly
		}
		if oneWay > maxTime {
			maxTime = oneWay
		}
		modes = append(modes, Mode{
			Mode: s.name, MonthlyCost: round2(monthly), YearlyCost: round2(monthly * 12),
			OneWayMin: round2(oneWay), MonthlyHours: round2(oneWay * 2 * in.DaysPerMonth / 60),
			Comfort: s.comfort,
			MonthlyCO2Kg: round2(s.co2PerKm * in.DistanceKm * 2 * in.DaysPerMonth),
		})
	}
	carCost := modes[0].MonthlyCost
	_ = maxCost
	_ = maxTime
	for i := range modes {
		modes[i].SavingsVsCar = round2(carCost - modes[i].MonthlyCost)
		// Value: savings vs car and comfort, minus a capped time penalty.
		timePenalty := math.Min(40, math.Max(0, modes[i].OneWayMin-25)*1.2)
		score := 50 + modes[i].SavingsVsCar/12 + modes[i].Comfort*1.5 - timePenalty
		modes[i].ValueScore = round2(math.Max(0, math.Min(100, score)))
	}
	by := func(less func(a, b Mode) bool) string {
		cp := append([]Mode{}, modes...)
		sort.Slice(cp, func(i, j int) bool { return less(cp[i], cp[j]) })
		return cp[0].Mode
	}
	return Result{
		DistanceKm: in.DistanceKm, DaysPerMonth: in.DaysPerMonth, Modes: modes,
		Cheapest:  by(func(a, b Mode) bool { return a.MonthlyCost < b.MonthlyCost }),
		Fastest:   by(func(a, b Mode) bool { return a.OneWayMin < b.OneWayMin }),
		BestValue: by(func(a, b Mode) bool { return a.ValueScore > b.ValueScore }),
	}, nil
}

func DemoInput() Input { return Input{DistanceKm: 12, DaysPerMonth: 22} }

func DemoText(lang string) string {
	headers := map[string]string{
		"en": "ARA 1804 Commute Cost Calculator — demo (12 km, 22 days/month)",
		"pt": "ARA 1804 Commute Cost Calculator — demo (12 km, 22 dias/mês)",
		"es": "ARA 1804 Commute Cost Calculator — demo (12 km, 22 días/mes)",
	}
	res, _ := Compute(DemoInput())
	out := headers[lang] + "\n"
	for _, m := range res.Modes {
		out += fmt.Sprintf("%-10s $%8.2f/month  %5.1f min one-way  comfort %.0f/10  score %.0f\n",
			m.Mode, m.MonthlyCost, m.OneWayMin, m.Comfort, m.ValueScore)
	}
	out += fmt.Sprintf("cheapest=%s fastest=%s best_value=%s\n", res.Cheapest, res.Fastest, res.BestValue)
	return out
}

func ChartBars() []Bar {
	res, _ := Compute(DemoInput())
	bars := []Bar{}
	for _, m := range res.Modes {
		bars = append(bars, Bar{Label: m.Mode, Value: m.MonthlyCost,
			Display: fmt.Sprintf("$%.0f", m.MonthlyCost)})
	}
	return bars
}
