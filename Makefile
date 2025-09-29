.PHONY: deps gui cli

APP_NAME=iridium-exif-cleaner
DOTAPP=Iridium EXIF Cleaner.app
BUILD_DIR=build

deps:
	go mod tidy

gui: deps
	rm -rf $(BUILD_DIR)
	mkdir -p $(BUILD_DIR)
	fyne package --src cmd/gui --name $(APP_NAME)
	mv $(APP_NAME).app "$(BUILD_DIR)/${DOTAPP}"

cli: deps
	go build -o $(BUILD_DIR)/$(APP_NAME)-cli ./cmd/cli
