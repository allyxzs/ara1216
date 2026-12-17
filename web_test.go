package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1216"`) || !strings.Contains(rec.Body.String(), `"porta":12160`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndDiagnose(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Last mile") || !strings.Contains(rec.Body.String(), `"critical"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"stages":[{"id":"dock","stage":"Loading dock","waitH":7.5,"transitH":0.6,"volume":1180,"capacity":1000,"delayRate":0.32,"cost":6800}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diagnose", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"high"`) || !strings.Contains(rec.Body.String(), `"add_capacity"`) {
		t.Fatal(rec.Body.String())
	}
	// bare array also accepted
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diagnose", strings.NewReader(`[{"stage":"X","capacity":10,"volume":5}]`)))
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/diagnose", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/diagnose", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET diagnose should 405")
	}
}

func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(pageHTML, "\n"+lang+":{")
	if start < 0 {
		t.Fatalf("dictionary %s not found", lang)
	}
	rest := pageHTML[start:]
	end := strings.Index(rest, "}")
	if end < 0 {
		t.Fatalf("dictionary %s not closed", lang)
	}
	re := regexp.MustCompile(`([a-z_]+):"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(rest[:end], -1) {
		keys = append(keys, m[1])
	}
	sort.Strings(keys)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 25 {
		t.Fatalf("too few i18n keys: %v", en)
	}
	if strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("key sets differ\nen=%v\npt=%v\nes=%v", en, pt, es)
	}
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara1216-lang", `lang="en"`, "#fb7185", "Logistics Consultant", "Consultor de Logística"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %q", want)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
