.PHONY: all clean admin_cli_tool docker codemirror-bundle

all: clean admin_cli_tool
	mkdir -p bin
	go build -o bin/SkilLab ../cmd
	cp -r ../web bin
	cp -r ../configs bin
	@if [ ! -f bin/configs/config.yaml ]; then \
		echo "NOTE: bin/configs/config.yaml was not created from the example."; \
		echo "      Copy configs/config.example.yaml to configs/config.yaml and fill it in."; \
	fi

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



# CodeMirror 6 Bundle Build
.PHONY: codemirror-bundle
codemirror-bundle:
	@echo "Building CodeMirror 6 bundle..."
	@mkdir -p ../web/static/scripts/codemirror/src
	@cd ../web/static/scripts/codemirror && \
	npm init -y && \
	npm install --save \
		codemirror \
		@codemirror/view \
		@codemirror/state \
		@codemirror/autocomplete \
		@codemirror/commands \
		@codemirror/lang-go \
		@codemirror/lang-python \
		@codemirror/lang-javascript \
		@codemirror/lang-java \
		@codemirror/lang-cpp \
		@codemirror/theme-one-dark && \
	echo "Bundling JS..." && \
	npx esbuild src/index.js \
		--bundle \
		--minify \
		--sourcemap \
		--outfile=codemirror-bundle.js && \
	echo "Cleaning up..." && \
	rm -rf node_modules package.json package-lock.json
	@echo "✓ CodeMirror bundle ready at web/static/scripts/codemirror/"