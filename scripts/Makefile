all: clean
	mkdir -p bin
	go build -o bin/SkilLab ../cmd
	cp -r ../web bin
	cp -r ../configs bin

clean:
	rm -rf bin
	

docker:
	@echo "Building Docker images..."
	docker build -t skillab-golang:latest -f ../docker/golang/Dockerfile ../docker/golang
	docker build -t skillab-python:latest -f ../docker/python/Dockerfile ../docker/python