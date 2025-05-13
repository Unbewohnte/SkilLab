all: clean
	mkdir -p bin
	go build -o bin/SkilLab ../cmd
	cp -r ../web bin
	cp -r ../configs bin
	cp -r ../migrations bin

clean:
	rm -rf bin
	