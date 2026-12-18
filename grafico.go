package main

import "fmt"
func Grafico(r Result) string {
	metrics := Metrics(r); mx := 1
	for _, m := range metrics { if m[1].(int) > mx { mx = m[1].(int) } }
	s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"760\" height=\"%d\" viewBox=\"0 0 760 %d\"><rect width=\"100%%\" height=\"100%%\" fill=\"#0b1120\"/><text x=\"30\" y=\"40\" fill=\"#fff\" font-size=\"22\" font-family=\"sans-serif\">ARA 1596 — Legal Glossary Trilingual</text>\n", 110+len(metrics)*52, 110+len(metrics)*52)
	for i, m := range metrics { v := m[1].(int); w := 420 * v / mx; y := 70 + i*52
		s += fmt.Sprintf("<text x=\"30\" y=\"%d\" fill=\"#e2e8f0\" font-size=\"15\">%s</text><rect x=\"230\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"13\" fill=\"#fde68a\"/><text x=\"%d\" y=\"%d\" fill=\"#fff\" font-size=\"15\">%d</text>\n", y+18, m[0], y, w, 245+w, y+18, v) }
	return s + "</svg>\n"
}
