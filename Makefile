.PHONY: all build build-linux build-windows deb rpm clean

BINARY_NAME=daedalus
VERSION=1.0.0

all: build

build:
	@echo "Building Daedalus native binary..."
	go build -o $(BINARY_NAME) ./cmd/

build-linux:
	@echo "Building Daedalus for Linux amd64..."
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 ./cmd/

build-windows:
	@echo "Building Daedalus for Windows (.exe)..."
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME).exe ./cmd/

deb: build
	@echo "Building .deb package with nfpm..."
	@which nfpm > /dev/null || (echo "Installing nfpm via go install..." && go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest)
	nfpm package --config ./packaging/nfpm.yaml --packager deb --target ./packaging/daedalus_$(VERSION)_amd64.deb

rpm: build
	@echo "Building .rpm package with nfpm..."
	@which nfpm > /dev/null || (echo "Installing nfpm via go install..." && go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest)
	nfpm package --config ./packaging/nfpm.yaml --packager rpm --target ./packaging/daedalus-$(VERSION)-1.x86_64.rpm

clean:
	rm -f $(BINARY_NAME) $(BINARY_NAME).exe $(BINARY_NAME)-linux-amd64 ./packaging/*.deb ./packaging/*.rpm
