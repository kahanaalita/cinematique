#!/bin/bash

# Скрипт для обхода сетевых проблем при go mod tidy

export GOPROXY="https://goproxy.io,https://goproxy.cn,direct"
export GOSUMDB="off"
export GO111MODULE="on"

echo "Настройки Go:"
echo "GOPROXY=$GOPROXY"
echo "GOSUMDB=$GOSUMDB"
echo ""

cd "$(dirname "$0")"

echo "Запуск go mod tidy..."
go mod tidy

if [ $? -eq 0 ]; then
    echo "✓ go mod tidy выполнен успешно"
else
    echo "✗ Ошибка при выполнении go mod tidy"
    echo ""
    echo "Попытка с отключенной проверкой сумм..."
    GOSUMDB=off go mod tidy
fi
