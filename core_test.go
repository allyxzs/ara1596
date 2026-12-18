package main

import ("encoding/json"; "os"; "regexp"; "strings"; "testing")
func TestSearchEN(t *testing.T) { r := Search(Query{Query: "contract"}); if r.MatchCount != 1 || r.Matches[0].EN != "contract" { t.Fatal(r) } }
func TestSearchPT(t *testing.T) { r := Search(Query{Query: "testemunha", Lang: "pt"}); if r.MatchCount != 1 || r.Matches[0].Definition == "" { t.Fatal(r) } }
func TestSearchESCategory(t *testing.T) { r := Search(Query{Category: "procedure", Lang: "es"}); if r.MatchCount < 5 { t.Fatal(r) } }
func TestAllTermsTrilingual(t *testing.T) { for _, term := range Terms { if term.EN == "" || term.PT == "" || term.ES == "" || term.DefEN == "" || term.DefPT == "" || term.DefES == "" { t.Fatal(term) } } }
func TestGraficoDeterministic(t *testing.T) { if Grafico(Search(DemoQuery)) != Grafico(Search(DemoQuery)) { t.Fatal("grafico") } }
func TestI18n(t *testing.T) {
	for _, s := range []string{`data-l="en"`, `data-l="pt"`, `data-l="es"`, "localStorage"} { if !strings.Contains(Pagina, s) { t.Fatal(s) } }
	m := regexp.MustCompile(`(?s)const I18N=(\{.*?\});\nlet lang`).FindStringSubmatch(Pagina)
	var d map[string]map[string]string; if err := json.Unmarshal([]byte(m[1]), &d); err != nil { t.Fatal(err) }
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) { t.Fatal(d) }
	for k := range d["en"] { if _, ok := d["pt"][k]; !ok { t.Fatal(k) }; if _, ok := d["es"][k]; !ok { t.Fatal(k) } }
}
func TestReadmes(t *testing.T) { for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} { b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }; for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "demo.gif"} { if !strings.Contains(string(b), link) { t.Fatal(f, link) } } } }
