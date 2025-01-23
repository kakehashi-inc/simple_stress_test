EXECUTABLE=simple_stress_test
WINDOWS_AMD64=$(EXECUTABLE)_windows_amd64.exe
WINDOWS_ARM64=$(EXECUTABLE)_windows_arm64.exe
LINUX_AMD64=$(EXECUTABLE)_linux_amd64
LINUX_ARM64=$(EXECUTABLE)_linux_arm64
DARWIN_AMD64=$(EXECUTABLE)_macos_amd64
DARWIN_ARM64=$(EXECUTABLE)_macos_arm64
VERSION=v1.0.0
#VERSION=$(shell git describe --tags --always --long --dirty)

.PHONY: all test clean

all: build

build: windows linux darwin

windows: $(WINDOWS_AMD64) $(WINDOWS_ARM64)

linux: $(LINUX_AMD64) $(LINUX_ARM64)

darwin: $(DARWIN_AMD64) $(DARWIN_ARM64)

$(WINDOWS_AMD64):
	env GOOS=windows GOARCH=amd64 go build -o bin/$(WINDOWS_AMD64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

$(WINDOWS_ARM64):
	env GOOS=windows GOARCH=arm64 go build -o bin/$(WINDOWS_ARM64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

$(LINUX_AMD64):
	env GOOS=linux GOARCH=amd64 go build -o bin/$(LINUX_AMD64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

$(LINUX_ARM64):
	env GOOS=linux GOARCH=arm64 go build -o bin/$(LINUX_ARM64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

$(DARWIN_AMD64):
	env GOOS=darwin GOARCH=amd64 go build -o bin/$(DARWIN_AMD64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

$(DARWIN_ARM64):
	env GOOS=darwin GOARCH=arm64 go build -o bin/$(DARWIN_ARM64) -ldflags="-s -w -X main.version=$(VERSION)" main.go

clean:
	rm -f bin/$(WINDOWS_AMD64) bin/$(WINDOWS_ARM64) bin/$(LINUX_AMD64) bin/$(LINUX_ARM64) bin/$(DARWIN_AMD64) bin/$(DARWIN_ARM64)
