.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara600-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara600 demo

grafico:
	./bin/ara600 grafico assets/grafico.svg

serve:
	./bin/ara600 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara600 grafico /tmp/ara600-grafico-check.svg
	diff assets/grafico.svg /tmp/ara600-grafico-check.svg
	./bin/ara600 demo > /dev/null
	./bin/ara600 validar exemplo/workflow-exemplo.json > /dev/null
	./bin/ara600 executar exemplo/workflow-exemplo.json > /dev/null

clean:
	rm -f bin/.ara600-bin
