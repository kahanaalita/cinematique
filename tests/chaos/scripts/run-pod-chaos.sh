#!/bin/bash

# Скрипт для тестирования отказа подов
# Использование: ./run-pod-chaos.sh <service-name>

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

SERVICE=${1:-auth-service}
NAMESPACE=${NAMESPACE:-cinematique}

echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   Pod Chaos Experiment                 ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"

echo -e "${YELLOW}🎯 Цель: Проверить устойчивость к отказу пода${NC}"
echo -e "${YELLOW}📦 Сервис: $SERVICE${NC}"
echo -e "${YELLOW}🏷️  Namespace: $NAMESPACE${NC}\n"

# Проверка текущего состояния
echo -e "${BLUE}1️⃣  Проверка текущего состояния...${NC}"
INITIAL_PODS=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE --no-headers | wc -l)
echo -e "${GREEN}   Количество подов: $INITIAL_PODS${NC}"

if [ "$INITIAL_PODS" -eq 0 ]; then
    echo -e "${RED}❌ Поды не найдены для сервиса $SERVICE${NC}"
    exit 1
fi

# Получить baseline метрики
echo -e "\n${BLUE}2️⃣  Сбор baseline метрик...${NC}"
echo -e "${GREEN}   Проверка доступности сервиса...${NC}"
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo -e "${GREEN}   ✅ Сервис доступен${NC}"
else
    echo -e "${RED}   ❌ Сервис недоступен${NC}"
fi

# Выбрать случайный под для удаления
echo -e "\n${BLUE}3️⃣  Выбор пода для удаления...${NC}"
POD_NAME=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE -o jsonpath='{.items[0].metadata.name}')
echo -e "${YELLOW}   Выбран под: $POD_NAME${NC}"

# Подтверждение
echo -e "\n${RED}⚠️  ВНИМАНИЕ: Под будет удален!${NC}"
read -p "Продолжить? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${YELLOW}Эксперимент отменен${NC}"
    exit 0
fi

# Удалить под
echo -e "\n${BLUE}4️⃣  Удаление пода...${NC}"
kubectl delete pod -n $NAMESPACE $POD_NAME --force --grace-period=0
echo -e "${GREEN}   ✅ Под удален${NC}"

# Наблюдать за восстановлением
echo -e "\n${BLUE}5️⃣  Наблюдение за восстановлением...${NC}"
echo -e "${YELLOW}   Ожидание создания нового пода (30 секунд)...${NC}"

for i in {1..30}; do
    CURRENT_PODS=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE --field-selector=status.phase=Running --no-headers | wc -l)
    echo -ne "${YELLOW}   Прогресс: $i/30 сек | Запущенных подов: $CURRENT_PODS/$INITIAL_PODS\r${NC}"
    sleep 1
done
echo

# Проверка восстановления
echo -e "\n${BLUE}6️⃣  Проверка восстановления...${NC}"
FINAL_PODS=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE --field-selector=status.phase=Running --no-headers | wc -l)

if [ "$FINAL_PODS" -ge "$INITIAL_PODS" ]; then
    echo -e "${GREEN}   ✅ Система восстановлена: $FINAL_PODS/$INITIAL_PODS подов${NC}"
else
    echo -e "${RED}   ❌ Система не полностью восстановлена: $FINAL_PODS/$INITIAL_PODS подов${NC}"
fi

# Проверка доступности сервиса
echo -e "\n${BLUE}7️⃣  Проверка доступности сервиса...${NC}"
sleep 5  # Дать время на прогрев
if curl -s http://localhost:8080/health > /dev/null 2>&1; then
    echo -e "${GREEN}   ✅ Сервис доступен${NC}"
else
    echo -e "${RED}   ❌ Сервис недоступен${NC}"
fi

# Показать логи нового пода
echo -e "\n${BLUE}8️⃣  Логи нового пода:${NC}"
NEW_POD=$(kubectl get pods -n $NAMESPACE -l app=$SERVICE -o jsonpath='{.items[0].metadata.name}')
kubectl logs -n $NAMESPACE $NEW_POD --tail=10

# Результаты
echo -e "\n${GREEN}╔════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║   Эксперимент завершен                 ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"

echo -e "\n${BLUE}📊 Результаты:${NC}"
echo -e "   Начальное количество подов: $INITIAL_PODS"
echo -e "   Конечное количество подов: $FINAL_PODS"
echo -e "   Удаленный под: $POD_NAME"
echo -e "   Новый под: $NEW_POD"

echo -e "\n${YELLOW}💡 Рекомендации:${NC}"
echo "   - Проверьте метрики в Grafana"
echo "   - Проверьте логи в Loki"
echo "   - Проверьте traces в Jaeger"
echo "   - Проанализируйте error rate во время эксперимента"
