ANDROID_DIR := $(CURDIR)
.PHONY: build debug install clean
build:
	gradle --no-daemon assembleRelease
debug: build
	@echo "Debug target retained as a compatibility alias; app-release.apk was built."
install:
	gradle --no-daemon installRelease
clean:
	gradle --no-daemon clean
