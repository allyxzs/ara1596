package main

import ("encoding/json"; "fmt"; "net/http"; "os")
func main() {
	args := []string{}; for _, x := range os.Args[1:] { if len(x) < 7 || x[:7] != "--lang=" { args = append(args, x) } }
	if len(args) == 0 { fmt.Println("usage: ara1596 demo|search <file.json>|grafico [path]|serve|--version"); return }
	switch args[0] {
	case "--version": fmt.Println("ara1596 1.0.0")
	case "demo": b, _ := json.MarshalIndent(Search(DemoQuery), "", "  "); fmt.Println(string(b))
	case "search": data, err := os.ReadFile(args[1]); if err != nil { panic(err) }; var q Query; json.Unmarshal(data, &q); b, _ := json.MarshalIndent(Search(q), "", "  "); fmt.Println(string(b))
	case "grafico": s := Grafico(Search(DemoQuery)); if len(args) > 1 { os.WriteFile(args[1], []byte(s), 0644) } else { fmt.Print(s) }
	case "serve": fmt.Println("ARA 1596 http://127.0.0.1:15960"); http.ListenAndServe("127.0.0.1:15960", handler())
	default: fmt.Fprintln(os.Stderr, "unknown command"); os.Exit(2)
	}
}
