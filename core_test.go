package main

import (
	"math"
	"testing"
)

func TestDemoNumbers(t *testing.T) {
	res, err := Compute(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Modes) != 6 {
		t.Fatalf("want 6 modes, got %d", len(res.Modes))
	}
	car := res.Modes[0]
	if math.Abs(car.MonthlyCost-466.40) > 0.01 {
		t.Fatalf("car monthly = %.2f, want 466.40", car.MonthlyCost)
	}
	if res.Cheapest != "walk" || res.Fastest != "metro" {
		t.Fatalf("cheapest=%s fastest=%s", res.Cheapest, res.Fastest)
	}
	metro := res.Modes[2]
	if math.Abs(metro.MonthlyCost-220) > 0.01 || math.Abs(metro.SavingsVsCar-246.40) > 0.01 {
		t.Fatalf("metro = %+v", metro)
	}
}

func TestValidation(t *testing.T) {
	if _, err := Compute(Input{DistanceKm: 0, DaysPerMonth: 22}); err == nil {
		t.Fatal("zero distance must fail")
	}
	if _, err := Compute(Input{DistanceKm: 10, DaysPerMonth: 40}); err == nil {
		t.Fatal("40 days must fail")
	}
}

func TestRideshareMinimum(t *testing.T) {
	res, _ := Compute(Input{DistanceKm: 2, DaysPerMonth: 10})
	ride := res.Modes[5]
	if math.Abs(ride.MonthlyCost-240) > 0.01 { // 10 days x 2 trips x $12 minimum
		t.Fatalf("rideshare monthly = %.2f, want 240", ride.MonthlyCost)
	}
}
