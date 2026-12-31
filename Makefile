# Сборка игры «Зигзаг».
#
#   make          — собрать версии для Windows и Linux в папку dist
#   make windows  — только Windows (dist/zigzag.exe)
#   make linux    — только Linux   (dist/zigzag)
#   make run      — запустить игру без сборки в dist
#   make test     — проверить код и выполнить тесты
#   make icon     — обновить иконку .exe после замены assets/icon.png
#   make clean    — удалить папку dist
#
# Компилятор C не нужен (CGO выключен), поэтому обе версии собираются
# на любой системе: Linux-версия — прямо из Windows и наоборот.
#
# Другая архитектура процессора:  make linux ARCH=arm64

NAME := zigzag
DIST := dist
ARCH ?= amd64

# -s -w убирают отладочные данные (файл меньше), -trimpath — пути вашего диска.
FLAGS := -trimpath -ldflags "-s -w"
# -H=windowsgui: Windows не открывает рядом с игрой чёрное окно консоли.
WINFLAGS := -trimpath -ldflags "-s -w -H=windowsgui"

# Команда удаления папки зависит от системы, на которой запущен make.
ifeq ($(OS),Windows_NT)
SHELL := cmd.exe
CLEAN := if exist $(DIST) rmdir /s /q $(DIST)
else
CLEAN := rm -rf $(DIST)
endif

.PHONY: all windows linux run test icon clean

all: windows linux

# Переменные ниже действуют только внутри своей цели.
windows: export GOOS := windows
windows: export GOARCH := $(ARCH)
windows: export CGO_ENABLED := 0
windows:
	go build $(WINFLAGS) -o $(DIST)/$(NAME).exe .

linux: export GOOS := linux
linux: export GOARCH := $(ARCH)
linux: export CGO_ENABLED := 0
linux:
	go build $(FLAGS) -o $(DIST)/$(NAME) .

run:
	go run .

test:
	go vet ./...
	go test ./...

# Создаёт файлы rsrc_windows_*.syso с иконкой и описанием программы.
# Компилятор Go сам вкладывает их в .exe; для Linux они не используются.
# Файлы хранятся вместе с кодом, поэтому обычной сборке эта цель не нужна.
icon:
	go run github.com/tc-hib/go-winres@v0.3.3 simply --arch amd64,arm64 --icon assets/icon.png --manifest gui --product-name Zigzag --file-description Zigzag --original-filename $(NAME).exe --product-version 1.0.0.0 --file-version 1.0.0.0

clean:
	$(CLEAN)
