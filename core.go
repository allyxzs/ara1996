package main

import (
	"fmt"
	"math"
)

// Breakfast and brunch planner: eggs, coffee, bread, fruit and timing.
type menuSpec struct {
	prepBase float64 // minutes before guests scale it
	prepPer  float64 // extra minutes per guest
	breadPer float64 // slices per guest
	fruitPer float64 // grams per guest
	juicePer float64 // ml per guest
}

var menus = map[string]menuSpec{
	"continental":      {10, 1, 2, 120, 200},
	"cooked_breakfast": {15, 3, 1.5, 80, 150},
	"pancakes":         {12, 2.5, 0.5, 100, 150},
	"shakshuka":        {14, 2, 2, 60, 120},
	"smoothie_bowls":   {8, 1.5, 0.5, 220, 100},
}

type BrunchInput struct {
	Guests             float64 `json:"guests"`
	Menu               string  `json:"menu"`
	EggsPerGuest       float64 `json:"eggs_per_guest"`
	CoffeeCupsPerGuest float64 `json:"coffee_cups_per_guest"`
}

type BrunchResult struct {
	Menu         string   `json:"menu"`
	Guests       int      `json:"guests"`
	EggsTotal    int      `json:"eggs_total"`
	EggsToBuy    int      `json:"eggs_to_buy"`
	CoffeeML     float64  `json:"coffee_ml"`
	CoffeeBeansG float64  `json:"coffee_beans_g"`
	JuiceML      float64  `json:"juice_ml"`
	BreadSlices  int      `json:"bread_slices"`
	FruitG       float64  `json:"fruit_g"`
	PrepMin      float64  `json:"prep_min"`
	PanBatches   int      `json:"pan_batches"`
	Warnings     []string `json:"warnings"`
}

func demoInput() BrunchInput {
	return BrunchInput{Guests: 6, Menu: "cooked_breakfast", EggsPerGuest: 2, CoffeeCupsPerGuest: 1.5}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func planBrunch(in BrunchInput) (BrunchResult, error) {
	spec, ok := menus[in.Menu]
	if !ok {
		return BrunchResult{}, fmt.Errorf("unknown menu: %s", in.Menu)
	}
	if in.Guests != math.Trunc(in.Guests) || in.Guests < 1 || in.Guests > 100 {
		return BrunchResult{}, fmt.Errorf("guests must be an integer in [1, 100]")
	}
	if in.EggsPerGuest < 0 || in.EggsPerGuest > 6 {
		return BrunchResult{}, fmt.Errorf("eggs_per_guest must be in [0, 6]")
	}
	if in.CoffeeCupsPerGuest < 0 || in.CoffeeCupsPerGuest > 6 {
		return BrunchResult{}, fmt.Errorf("coffee_cups_per_guest must be in [0, 6]")
	}
	guests := int(in.Guests)
	eggs := int(math.Ceil(float64(guests) * in.EggsPerGuest))
	coffeeML := round1(float64(guests) * in.CoffeeCupsPerGuest * 240)
	warnings := []string{}
	if eggs > 0 {
		warnings = append(warnings, "egg_safety")
	}
	if in.CoffeeCupsPerGuest > 3 {
		warnings = append(warnings, "lots_coffee")
	}
	if guests > 12 {
		warnings = append(warnings, "big_group")
	}
	batches := 0
	if eggs > 0 {
		batches = int(math.Ceil(float64(eggs) / 6))
	}
	return BrunchResult{
		Menu: in.Menu, Guests: guests,
		EggsTotal: eggs, EggsToBuy: int(math.Ceil(float64(eggs) * 1.1)),
		CoffeeML: coffeeML, CoffeeBeansG: round1(coffeeML * 0.06),
		JuiceML:     round1(float64(guests) * spec.juicePer),
		BreadSlices: int(math.Ceil(float64(guests) * spec.breadPer)),
		FruitG:      round1(float64(guests) * spec.fruitPer),
		PrepMin:     round1(spec.prepBase + spec.prepPer*float64(guests)),
		PanBatches:  batches, Warnings: warnings,
	}, nil
}
