.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1216-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1216 demo
grafico:
	./bin/ara1216 grafico assets/grafico.svg
serve:
	./bin/ara1216 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1216 grafico /tmp/ara1216-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1216-grafico-check.svg
	./bin/ara1216 demo > /dev/null
	./bin/ara1216 demo --json > /dev/null
	./bin/ara1216 diagnose exemplo/etapas.json > /dev/null
clean:
	rm -f bin/.ara1216-bin
