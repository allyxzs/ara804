.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara804-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara804 demo

grafico:
	./bin/ara804 grafico assets/grafico.svg

serve:
	./bin/ara804 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara804 grafico /tmp/ara804-grafico-check.svg
	diff assets/grafico.svg /tmp/ara804-grafico-check.svg
	./bin/ara804 demo > /dev/null

clean:
	rm -f bin/.ara804-bin
