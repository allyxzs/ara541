.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara541-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara541 demo

grafico:
	./bin/ara541 grafico assets/grafico.svg

serve:
	./bin/ara541 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara541 grafico /tmp/ara541-grafico-check.svg
	diff assets/grafico.svg /tmp/ara541-grafico-check.svg
	./bin/ara541 demo > /dev/null
	./bin/ara541 comparar exemplo/ofertas.csv > /dev/null

clean:
	rm -f bin/.ara541-bin
