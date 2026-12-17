.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1220-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1220 demo
grafico:
	./bin/ara1220 grafico assets/grafico.svg
serve:
	./bin/ara1220 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1220 grafico /tmp/ara1220-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1220-grafico-check.svg
	./bin/ara1220 demo > /dev/null
	./bin/ara1220 report exemplo/entregas.json > /dev/null
clean:
	rm -f bin/.ara1220-bin
