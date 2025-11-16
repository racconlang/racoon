test:
	go test -v ./...

run:
	go run main.go

build:
	go build -o come main.go

clean:
	rm -f come
