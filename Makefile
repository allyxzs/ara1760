.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1760-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1760 demo
grafico:
	./bin/ara1760 grafico assets/grafico.svg
serve:
	./bin/ara1760 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1760 grafico /tmp/ara1760-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1760-grafico-check.svg
	./bin/ara1760 demo > /dev/null
	./bin/ara1760 plan exemplo/bjj.json > /dev/null
clean:
	rm -f bin/.ara1760-bin
