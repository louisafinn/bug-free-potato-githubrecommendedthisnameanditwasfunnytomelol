BINARY := label
LABEL_DIR := $(HOME)/label/labels

.PHONY: build run test install clean

build:
	go build -o $(BINARY) .
	mkdir -p $(LABEL_DIR)

run: build
	./$(BINARY) $(ARGS)

test:
	go test ./...

install:
	go install .
	mkdir -p $(LABEL_DIR)

clean:
	rm -f $(BINARY)
