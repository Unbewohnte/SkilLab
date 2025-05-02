all: clean
	mkdir -p bin && \
	 cd ../cmd && CGO_ENABLED=0 go build && mv SkilLab* scripts/bin && \
	 cp -r web scripts/bin

portable: clean all
	cd bin/ && cp ../COPYING . && cp ../README.md . && zip -r SkilLab.zip * && mv SkilLab.zip ..

cross: clean
	mkdir -p bin
	mkdir -p bin/SkilLab_linux_x64
	mkdir -p bin/SkilLab_linux_x32
	mkdir -p bin/SkilLab_windows_x64
	mkdir -p bin/SkilLab_windows_arm64
	mkdir -p bin/SkilLab_darwin_x64
	mkdir -p bin/SkilLab_darwin_arm64
	mkdir -p bin/SkilLab_freebsd_x64
	mkdir -p bin/SkilLab_freebsd_arm64



	cd src && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build && mv SkilLab ../bin/SkilLab_linux_x64
	cd src && CGO_ENABLED=0 GOOS=linux GOARCH=386 go build && mv SkilLab ../bin/SkilLab_linux_x32
	cd src && CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build && mv SkilLab.exe ../bin/SkilLab_windows_x64
	cd src && CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build && mv SkilLab.exe ../bin/SkilLab_windows_arm64
	cd src && CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build && mv SkilLab ../bin/SkilLab_darwin_x64
	cd src && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build && mv SkilLab ../bin/SkilLab_darwin_arm64
	cd src && CGO_ENABLED=0 GOOS=openbsd GOARCH=amd64 go build && mv SkilLab ../bin/SkilLab_freebsd_x64
	cd src && CGO_ENABLED=0 GOOS=openbsd GOARCH=arm64 go build && mv SkilLab ../bin/SkilLab_freebsd_arm64
	

	mkdir -p bin/includes

	cp -r pages bin/includes
	cp -r scripts bin/includes
	cp -r static bin/includes
	cp COPYING bin/includes
	cp LICENSE* bin/includes
	cp README.md bin/includes


clean:
	rm -rf ../bin
	