#!/bin/bash

# Скрипт для установки ngrok
echo "🔧 Установка ngrok для создания публичных туннелей..."

# Определяем операционную систему
OS=$(uname -s)
ARCH=$(uname -m)

case $OS in
    "Darwin")
        if command -v brew >/dev/null 2>&1; then
            echo "📦 Установка через Homebrew..."
            brew install ngrok/ngrok/ngrok
        else
            echo "📦 Установка через curl..."
            if [ "$ARCH" = "arm64" ]; then
                curl -s https://bin.equinox.io/c/bNyj1mQVY4c/ngrok-v3-stable-darwin-arm64.tgz | tar xz -C /usr/local/bin
            else
                curl -s https://bin.equinox.io/c/bNyj1mQVY4c/ngrok-v3-stable-darwin-amd64.tgz | tar xz -C /usr/local/bin
            fi
        fi
        ;;
    "Linux")
        echo "📦 Установка для Linux..."
        if [ "$ARCH" = "x86_64" ]; then
            curl -s https://bin.equinox.io/c/bNyj1mQVY4c/ngrok-v3-stable-linux-amd64.tgz | tar xz -C /usr/local/bin
        else
            curl -s https://bin.equinox.io/c/bNyj1mQVY4c/ngrok-v3-stable-linux-arm64.tgz | tar xz -C /usr/local/bin
        fi
        ;;
    *)
        echo "❌ Неподдерживаемая операционная система: $OS"
        echo "Пожалуйста, установите ngrok вручную с https://ngrok.com/download"
        exit 1
        ;;
esac

# Проверяем установку
if command -v ngrok >/dev/null 2>&1; then
    echo "✅ ngrok успешно установлен!"
    echo ""
    echo "🔑 Для использования ngrok вам нужно:"
    echo "1. Зарегистрироваться на https://ngrok.com"
    echo "2. Получить токен авторизации"
    echo "3. Выполнить команду: ngrok config add-authtoken YOUR_TOKEN"
    echo ""
    echo "После этого SmallTalk будет автоматически создавать публичные туннели!"
else
    echo "❌ Ошибка установки ngrok"
    exit 1
fi
