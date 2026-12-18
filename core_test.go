package main

import "testing"

func TestDemo(t *testing.T) {
	res, err := planBrunch(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if res.EggsTotal != 12 || res.EggsToBuy != 14 {
		t.Errorf("eggs: %+v", res)
	}
	if res.CoffeeML != 2160 || res.CoffeeBeansG != 129.6 {
		t.Errorf("coffee: %+v", res)
	}
	if res.JuiceML != 900 || res.BreadSlices != 9 || res.FruitG != 480 {
		t.Errorf("sides: %+v", res)
	}
	if res.PrepMin != 33 || res.PanBatches != 2 {
		t.Errorf("timing: %+v", res)
	}
	if len(res.Warnings) != 1 || res.Warnings[0] != "egg_safety" {
		t.Errorf("warnings: %v", res.Warnings)
	}
}

func TestMenusAndWarnings(t *testing.T) {
	res, _ := planBrunch(BrunchInput{Guests: 20, Menu: "pancakes", EggsPerGuest: 1, CoffeeCupsPerGuest: 4})
	found := map[string]bool{}
	for _, w := range res.Warnings {
		found[w] = true
	}
	if !found["lots_coffee"] || !found["big_group"] {
		t.Errorf("warnings: %v", res.Warnings)
	}
	if res.PrepMin != 62 { // 12 + 2.5*20
		t.Errorf("prep = %v, want 62", res.PrepMin)
	}
	noEggs, _ := planBrunch(BrunchInput{Guests: 4, Menu: "smoothie_bowls", EggsPerGuest: 0, CoffeeCupsPerGuest: 0})
	if noEggs.EggsTotal != 0 || noEggs.PanBatches != 0 || len(noEggs.Warnings) != 0 {
		t.Errorf("smoothie: %+v", noEggs)
	}
	if noEggs.FruitG != 880 {
		t.Errorf("fruit = %v, want 880", noEggs.FruitG)
	}
}

func TestValidation(t *testing.T) {
	for _, in := range []BrunchInput{
		{Guests: 0, Menu: "pancakes"},
		{Guests: 2.5, Menu: "pancakes"},
		{Guests: 4, Menu: "full_english"},
		{Guests: 4, Menu: "pancakes", EggsPerGuest: 9},
		{Guests: 4, Menu: "pancakes", CoffeeCupsPerGuest: -1},
	} {
		if _, err := planBrunch(in); err == nil {
			t.Errorf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Fatal("grafico not deterministic")
	}
}
