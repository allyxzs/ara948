.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara948-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara948 demo

grafico:
	./bin/ara948 grafico assets/grafico.svg

serve:
	./bin/ara948 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara948 grafico /tmp/ara948-grafico-check.svg
	diff assets/grafico.svg /tmp/ara948-grafico-check.svg
	./bin/ara948 demo > /dev/null
	./bin/ara948 treinar exemplo/colmeia.json > /dev/null

clean:
	rm -f bin/.ara948-bin
