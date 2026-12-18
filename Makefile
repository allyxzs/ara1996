.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1996-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1996 demo
grafico:
	./bin/ara1996 grafico assets/grafico.svg
serve:
	./bin/ara1996 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1996 grafico /tmp/ara1996-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1996-grafico-check.svg
	./bin/ara1996 demo > /dev/null
	./bin/ara1996 brunch exemplo/brunch.json > /dev/null
clean:
	rm -rf target node_modules dist __pycache__ tools/__pycache__ bin/.ara*-bin
	find . -name __pycache__ -type d -prune -exec rm -rf {} +
