.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1596-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara1596 demo
grafico:
	./bin/ara1596 grafico assets/grafico.svg
serve:
	./bin/ara1596 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1596 grafico /tmp/ara1596-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1596-grafico-check.svg
	./bin/ara1596 demo > /dev/null
	./bin/ara1596 search exemplo/dados.json > /dev/null
clean:
	rm -f bin/.ara1596-bin
