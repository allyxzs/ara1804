.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1804-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1804 demo
grafico:
	./bin/ara1804 grafico assets/grafico.svg
serve:
	./bin/ara1804 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1804 grafico /tmp/ara1804-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1804-grafico-check.svg
	./bin/ara1804 demo > /dev/null
	./bin/ara1804 compare exemplo/commute.json > /dev/null
clean:
	rm -f bin/.ara1804-bin
