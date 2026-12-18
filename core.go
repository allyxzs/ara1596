package main

import "strings"

type Term struct {
	EN string `json:"en"`; PT string `json:"pt"`; ES string `json:"es"`; Category string `json:"category"`
	DefEN string `json:"def_en"`; DefPT string `json:"def_pt"`; DefES string `json:"def_es"`; Definition string `json:"definition"`
}
type Query struct { Query string `json:"query"`; Category string `json:"category"`; Lang string `json:"lang"` }
type Result struct {
	Total int `json:"total"`; Matches []Term `json:"matches"`; MatchCount int `json:"match_count"`
	Categories map[string]int `json:"categories"`; Query string `json:"query"`; Lang string `json:"lang"`
}
var Terms = []Term{{EN:"contract",PT:"contrato",ES:"contrato",Category:"civil",DefEN:"A binding agreement between parties.",DefPT:"Acordo vinculante entre partes.",DefES:"Acuerdo vinculante entre partes."},
{EN:"appeal",PT:"recurso",ES:"apelación",Category:"procedure",DefEN:"Asking a higher court to review a decision.",DefPT:"Pedido a tribunal superior para rever decisão.",DefES:"Solicitud a un tribunal superior para revisar una decisión."},
{EN:"evidence",PT:"prova",ES:"prueba",Category:"procedure",DefEN:"Facts or objects used to prove something.",DefPT:"Fatos ou objetos usados para provar algo.",DefES:"Hechos u objetos usados para probar algo."},
{EN:"witness",PT:"testemunha",ES:"testigo",Category:"procedure",DefEN:"A person who saw or knows relevant facts.",DefPT:"Pessoa que viu ou conhece fatos relevantes.",DefES:"Persona que vio o conoce hechos relevantes."},
{EN:"deadline",PT:"prazo",ES:"plazo",Category:"procedure",DefEN:"The last date or time to do something.",DefPT:"Data ou hora limite para fazer algo.",DefES:"Fecha u hora límite para hacer algo."},
{EN:"jurisdiction",PT:"jurisdição",ES:"jurisdicción",Category:"courts",DefEN:"A court's authority over a place or subject.",DefPT:"Autoridade de um tribunal sobre lugar ou tema.",DefES:"Autoridad de un tribunal sobre un lugar o tema."},
{EN:"liability",PT:"responsabilidade",ES:"responsabilidad",Category:"civil",DefEN:"Legal responsibility for harm or debt.",DefPT:"Responsabilidade legal por dano ou dívida.",DefES:"Responsabilidad legal por daño o deuda."},
{EN:"injunction",PT:"liminar",ES:"medida cautelar",Category:"courts",DefEN:"A court order to do or stop something.",DefPT:"Ordem judicial para fazer ou parar algo.",DefES:"Orden judicial de hacer o detener algo."},
{EN:"arbitration",PT:"arbitragem",ES:"arbitraje",Category:"disputes",DefEN:"Private dispute resolution by an arbitrator.",DefPT:"Resolução privada de disputa por árbitro.",DefES:"Resolución privada de disputas por un árbitro."},
{EN:"mediation",PT:"mediação",ES:"mediación",Category:"disputes",DefEN:"Negotiation helped by a neutral mediator.",DefPT:"Negociação ajudada por mediador neutro.",DefES:"Negociación ayudada por un mediador neutral."},
{EN:"plaintiff",PT:"autor",ES:"demandante",Category:"procedure",DefEN:"The party who starts a lawsuit.",DefPT:"Parte que inicia uma ação judicial.",DefES:"Parte que inicia una demanda."},
{EN:"defendant",PT:"réu",ES:"demandado",Category:"procedure",DefEN:"The party sued or accused.",DefPT:"Parte processada ou acusada.",DefES:"Parte demandada o acusada."},
{EN:"statute",PT:"lei",ES:"ley",Category:"sources",DefEN:"A written law passed by a legislature.",DefPT:"Lei escrita aprovada pelo legislativo.",DefES:"Ley escrita aprobada por el legislativo."},
{EN:"precedent",PT:"precedente",ES:"precedente",Category:"sources",DefEN:"An earlier decision guiding later cases.",DefPT:"Decisão anterior que orienta casos futuros.",DefES:"Decisión anterior que orienta casos futuros."},
{EN:"damages",PT:"indenização",ES:"indemnización",Category:"civil",DefEN:"Money awarded for loss or injury.",DefPT:"Dinheiro concedido por perda ou lesão.",DefES:"Dinero concedido por pérdida o lesión."},
{EN:"consent",PT:"consentimento",ES:"consentimiento",Category:"civil",DefEN:"Free and informed agreement.",DefPT:"Acordo livre e informado.",DefES:"Acuerdo libre e informado."},
{EN:"custody",PT:"guarda",ES:"custodia",Category:"family",DefEN:"Legal care and control of a child.",DefPT:"Cuidado e controle legal de uma criança.",DefES:"Cuidado y control legal de un menor."},
{EN:"due process",PT:"devido processo legal",ES:"debido proceso",Category:"rights",DefEN:"Fair procedures before the state acts.",DefPT:"Procedimentos justos antes de ação do Estado.",DefES:"Procedimientos justos antes de la acción estatal."}}
var DemoQuery = Query{Query: "contract", Lang: "en"}
func Search(q Query) Result {
	lang := q.Lang; if lang != "pt" && lang != "es" { lang = "en" }
	needle := strings.ToLower(strings.TrimSpace(q.Query)); cats := map[string]int{}; matches := []Term{}
	for _, t := range Terms {
		cats[t.Category]++
		if q.Category != "" && t.Category != q.Category { continue }
		hay := strings.ToLower(t.EN + " " + t.PT + " " + t.ES + " " + t.DefEN + " " + t.DefPT + " " + t.DefES)
		if needle != "" && !strings.Contains(hay, needle) { continue }
		t.Definition = t.DefEN; if lang == "pt" { t.Definition = t.DefPT }; if lang == "es" { t.Definition = t.DefES }
		matches = append(matches, t)
	}
	return Result{Total: len(Terms), Matches: matches, MatchCount: len(matches), Categories: cats, Query: q.Query, Lang: lang}
}
func Metrics(r Result) [][2]interface{} { return [][2]interface{}{{"terms", r.Total}, {"matches", r.MatchCount}, {"categories", len(r.Categories)}} }
