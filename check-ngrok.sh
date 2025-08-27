#!/bin/bash

echo "🔍 Проверка состояния ngrok..."

# Проверяем, установлен ли ngrok
if ! command -v ngrok >/dev/null 2>&1; then
    echo "❌ ngrok не установлен"
    echo "📥 Для установки запустите: ./install-ngrok.sh"
    exit 1
fi

echo "✅ ngrok установлен: $(ngrok version)"

# Проверяем конфигурацию
if ngrok config check >/dev/null 2>&1; then
    echo "✅ ngrok настроен и готов к использованию"
    echo ""
    echo "🚀 Вы можете запускать SmallTalk с публичными туннелями:"
    echo "   ./bin/smalltalk"
else
    echo "⚠️  ngrok установлен, но не настроен"
    echo ""
    echo "🔑 Для настройки выполните следующие шаги:"
    echo "1. Зарегистрируйтесь на https://ngrok.com"
    echo "2. Получите токен на https://dashboard.ngrok.com/get-started/your-authtoken"
    echo "3. Выполните команду: ngrok config add-authtoken YOUR_TOKEN"
    echo ""
    echo "После настройки SmallTalk будет автоматически создавать публичные туннели!"
fi
