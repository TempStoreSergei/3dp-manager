.PHONY: build clean run test build-release

build:
	CGO_ENABLED=1 go build -o bin/3dp-manager cmd/main.go

build-release:
	CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o bin/3dp-manager cmd/main.go

run:
	DB_PATH=./data/3dp.db WEB_PATH=./web DEBUG=true go run cmd/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

install:
	cp bin/3dp-manager /usr/local/bin/
	cp scripts/3dp-manager.service /etc/systemd/system/
	systemctl daemon-reload
	systemctl enable 3dp-manager
	systemctl start 3dp-manager
