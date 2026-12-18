.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1848-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1848 demo
grafico:
	./bin/ara1848 grafico assets/grafico.svg
serve:
	./bin/ara1848 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1848 grafico /tmp/ara1848-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1848-grafico-check.svg
	./bin/ara1848 demo > /dev/null
	./bin/ara1848 estimate exemplo/options.json > /dev/null
clean:
	rm -f bin/.ara1848-bin
