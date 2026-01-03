all: clean admin_cli_tool
	mkdir -p bin
	go build -o bin/SkilLab ../cmd
	cp -r ../web bin
	cp -r ../configs bin

clean:
	rm -rf bin

admin_cli_tool:
	go build -o bin/admin_tool ../cmd/admin

docker:
	@echo "Building Docker images..."
	docker build -t skillab-golang:latest -f ../docker/golang/Dockerfile ../docker/golang
	docker build -t skillab-python:latest -f ../docker/python/Dockerfile ../docker/python
	docker build -t skillab-cpp:latest -f ../docker/cpp/Dockerfile ../docker/cpp
	docker build -t skillab-nodejs:latest -f ../docker/nodejs/Dockerfile ../docker/nodejs
	docker build -t skillab-java:latest -f ../docker/java/Dockerfile ../docker/java
