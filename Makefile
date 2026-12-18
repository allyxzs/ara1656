.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1656-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1656 demo
grafico:
	./bin/ara1656 grafico assets/grafico.svg
serve:
	./bin/ara1656 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1656 grafico .check-grafico.svg
	diff assets/grafico.svg .check-grafico.svg
	rm -f .check-grafico.svg
	./bin/ara1656 demo > /dev/null
	./bin/ara1656 cross exemplo/cruzamento.json > /dev/null
clean:
	rm -rf target __pycache__ node_modules bin/.ara1656-bin .check-grafico.svg
	find . -name __pycache__ -type d -prune -exec rm -rf {} + 2>/dev/null || true
