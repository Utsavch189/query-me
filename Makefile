run:
	go	run	./cmd/main.go

run-with-race:
	go run -race ./cmd/main.go

build:
	go build -o ./bin ./cmd/main.go

clean:
	rm -rf ./bin