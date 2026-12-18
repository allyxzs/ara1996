package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthDemoPost(t *testing.T) {
	srv := httptest.NewServer(handler(19960))
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1996" || health["porta"] != float64(19960) {
		t.Errorf("health: %v", health)
	}
	resp, err = http.Post(srv.URL+"/api/brunch", "application/json",
		strings.NewReader(`{"guests":4,"menu":"shakshuka","eggs_per_guest":2,"coffee_cups_per_guest":1}`))
	if err != nil {
		t.Fatal(err)
	}
	var res BrunchResult
	json.NewDecoder(resp.Body).Decode(&res)
	resp.Body.Close()
	if res.EggsTotal != 8 || res.CoffeeML != 960 {
		t.Errorf("post result: %+v", res)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), `"cooked_breakfast"`) {
		t.Errorf("demo body: %s", body)
	}
}

func TestI18nParity(t *testing.T) {
	raw := strings.SplitN(paginaHTML, "var I18N=", 2)[1]
	raw = strings.SplitN(raw, ";\nvar FIELDS", 2)[0]
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(raw), &i18n); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"en", "pt", "es"} {
		if len(i18n[lang]) != len(i18n["en"]) {
			t.Errorf("%s keys %d != en %d", lang, len(i18n[lang]), len(i18n["en"]))
		}
		for k := range i18n["en"] {
			if _, ok := i18n[lang][k]; !ok {
				t.Errorf("%s missing key %s", lang, k)
			}
		}
	}
	if !strings.Contains(paginaHTML, "localStorage") {
		t.Error("page must save language in localStorage")
	}
	for _, lab := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(paginaHTML, lab) {
			t.Errorf("missing selector %s", lab)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Errorf("%s does not link %s", name, other)
			}
		}
	}
}
