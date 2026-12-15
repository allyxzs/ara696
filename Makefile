.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara696-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara696 demo
grafico:
	./bin/ara696 grafico assets/grafico.svg
serve:
	./bin/ara696 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara696 demo > /dev/null
	./bin/ara696 agenda exemplo/contatos.json > /dev/null
	./bin/ara696 grafico /tmp/ara696-grafico-check.svg
	diff assets/grafico.svg /tmp/ara696-grafico-check.svg
clean:
	rm -f bin/.ara696-bin
