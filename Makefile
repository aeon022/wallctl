BIN   := $(HOME)/.local/bin
SAVER := $(HOME)/Library/Screen Savers/Wallctl.saver
AGENT := $(HOME)/Library/LaunchAgents/at.abteilung83.wallctl.plist
UID   := $(shell id -u)

build:
	mkdir -p build/Wallctl.saver/Contents/MacOS
	go build -o build/wallctl .
	swiftc -O -parse-as-library -o build/wallctl-player mac/Shared.swift mac/Still.swift mac/Player.swift
	swiftc -O -emit-library -Xlinker -bundle -module-name Wallctl -o build/Wallctl.saver/Contents/MacOS/Wallctl mac/Shared.swift mac/Saver.swift -framework ScreenSaver
	cp mac/Info.plist build/Wallctl.saver/Contents/
	mkdir -p build/Wallctl.saver/Contents/Resources
	cp mac/thumbnail.png mac/thumbnail@2x.png build/Wallctl.saver/Contents/Resources/
	codesign --force --sign - build/Wallctl.saver

test:
	go vet ./... && go test ./...

install: build
	mkdir -p "$(BIN)" "$(HOME)/Library/Screen Savers" "$(HOME)/Library/LaunchAgents" "$(HOME)/.config/wallctl"
	install -m 755 build/wallctl build/wallctl-player "$(BIN)/"
	rm -rf "$(SAVER)" && cp -R build/Wallctl.saver "$(SAVER)"
	sed -e "s|@BIN@|$(BIN)|" -e "s|@HOME@|$(HOME)|" mac/agent.plist > "$(AGENT)"
	-launchctl bootout gui/$(UID)/at.abteilung83.wallctl 2>/dev/null
	sleep 1 && launchctl bootstrap gui/$(UID) "$(AGENT)"

uninstall:
	-launchctl bootout gui/$(UID)/at.abteilung83.wallctl
	-"$(BIN)/wallctl-player" --restore
	rm -rf "$(SAVER)"
	rm -f "$(AGENT)" "$(BIN)/wallctl" "$(BIN)/wallctl-player"
	@echo "Settings and video copies stay in ~/.config/wallctl"

.PHONY: build test install uninstall
