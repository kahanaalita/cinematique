#!/bin/bash

# Скрипт для тестирования отказа базы данных
# Использование: ./run-db-chaos.sh <db-type>
# db-type: postgres, redis, kafka, elasticsearch, clickhouse

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

DB_TYPE=${1:-postgres}
NAMESPACE=${NAMESPACE:-cinematique}

echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   Database Chaos Experiment            ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"

echo -e "${YELLOW}🎯 Цель: Проверить устойчивость к отказу БД${NC}"
echo -e "${YELLOW}💾 База данных: $DB_TYPE${NC}"
echo -e "${YELLOW}🏷️  Namespace: $NAMESPACE${NC}\n"

# Определить имя пода в зависимости от типа БД
case $DB_TYPE in
    postgres)
        POD_LABEL="app=postgres"
        POD_NAME="postgres-0"
        ;;
    redis)
        POD_LABEL="app=redis"
        POD_NAME="redis-0"
        ;;
    kafka)
        POD_LABEL="app=kafka"
        POD_NAME="kafka-0"
        ;;
    elasticsearch)
        POD_LABEL="app=elasticsearch"
        POD_NAME="elasticsearch-0"
        ;;
    clickhouse)
        POD_LABEL="app=clickhouse"
        POD_NAME="clickhouse-0"
        ;;
    *)
        echo -e "${RED}❌ Неизвестный тип БД: $DB_TYPE${NC}"
        echo "Доступные типы: postgres, redis, kafka, elasticsearch, clickhouse"
        exit 1
        ;;
esac

# Проверка текущего состояния
echo -e "${BLUE}1️⃣  Проверка текущего состояния БД...${NC}"
if kubectl get pod -n $NAMESPACE $POD_NAME > /dev/null 2>&1; then
    POD_STATUS=$(kubectl get pod -n $NAMESPACE $POD_NAME -o jsonpath='{.status.phase}')
    echo -e "${GREEN}   ✅ Под $POD_NAME найден (статус: $POD_STATUS)${NC}"
else
    echo -e "${RED}   ❌ Под $POD_NAME не найден${NC}"
    exit 1
fi

# Проверка зависимых сервисов
echo -e "\n${BLUE}2️⃣  Проверка зависимых сервисов...${NC}"
case $DB_TYPE in
    postgres)
        SERVICES="auth-service user-service movie-service actor-service"
        ;;
    redis)
        SERVICES="movie-service search-service"
        ;;
    kafka)
        SERVICES="auth-service user-service analytics-service"
        ;;
    elasticsearch)
        SERVICES="search-service"
        ;;
    clickhouse)
        SERVICES="analytics-service"
        ;;
esac

echo -e "${GREEN}   Зависимые сервисы: $SERVICES${NC}"

# Baseline проверка
echo -e "\n${BLUE}3️⃣  Baseline проверка доступности...${NC}"
for service in $SERVICES; do
    PODS=$(kubectl get pods -n $NAMESPACE -l app=$service --field-selector=status.phase=Running --no-headers | wc -l)
    echo -e "${GREEN}   $service: $PODS подов${NC}"
done

# Подтверждение
echo -e "\n${RED}⚠️  ВНИМАНИЕ: База данных будет остановлена!${NC}"
echo -e "${RED}   Это может привести к ошибкам в зависимых сервисах${NC}"
read -p "Продолжить? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo -e "${YELLOW}Эксперимент отменен${NC}"
    exit 0
fi

# Удалить под БД
echo -e "\n${BLUE}4️⃣  Удаление пода БД...${NC}"
kubectl delete pod -n $NAMESPACE $POD_NAME --force --grace-period=0
echo -e "${GREEN}   ✅ Под удален${NC}"

# Проверка поведения сервисов
echo -e "\n${BLUE}5️⃣  Проверка поведения сервисов без БД...${NC}"
echo -e "${YELLOW}   Ожидание 10 секунд...${NC}"
sleep 10

# Попытка выполнить запросы
echo -e "\n${BLUE}6️⃣  Тестирование запросов...${NC}"
case $DB_TYPE in
    postgres)
        echo -e "${YELLOW}   Попытка логина (должна упасть)...${NC}"
        if curl -s -X POST http://localhost:8080/api/v1/auth/login \
            -H "Content-Type: application/json" \
            -d '{"username":"test","password":"test"}' > /dev/null 2>&1; then
            echo -e "${RED}   ⚠️  Запрос прошел (неожиданно)${NC}"
        else
            echo -e "${GREEN}   ✅ Запрос упал (ожидаемо)${NC}"
        fi
        ;;
    redis)
        echo -e "${YELLOW}   Попытка получить фильмы (может работать из БД)...${NC}"
        if curl -s http://localhost:8080/api/v1/movies > /dev/null 2>&1; then
            echo -e "${GREEN}   ✅ Запрос прошел (fallback на БД)${NC}"
        else
            echo -e "${RED}   ❌ Запрос упал${NC}"
        fi
        ;;
esac

# Наблюдать за восстановлением
echo -e "\n${BLUE}7️⃣  Наблюдение за восстановлением БД...${NC}"
echo -e "${YELLOW}   Ожидание восстановления (60 секунд)...${NC}"

for i in {1..60}; do
    POD_STATUS=$(kubectl get pod -n $NAMESPACE $POD_NAME -o jsonpath='{.status.phase}' 2>/dev/null || echo "NotFound")
    echo -ne "${YELLOW}   Прогресс: $i/60 сек | Статус: $POD_STATUS\r${NC}"
    
    if [ "$POD_STATUS" == "Running" ]; then
        echo -e "\n${GREEN}   ✅ Под восстановлен за $i секунд${NC}"
        break
    fi
    sleep 1
done
echo

# Дополнительное время на инициализацию
echo -e "${YELLOW}   Ожидание инициализации БД (20 секунд)...${NC}"
sleep 20

# Проверка восстановления сервисов
echo -e "\n${BLUE}8️⃣  Проверка восстановления сервисов...${NC}"
sleep 5

case $DB_TYPE in
    postgres)
        echo -e "${YELLOW}   Попытка логина (должна работать)...${NC}"
        if curl -s -X POST http://localhost:8080/api/v1/auth/login \
            -H "Content-Type: application/json" \
            -d '{"username":"testuser","password":"Test123!"}' | grep -q "access_token"; then
            echo -e "${GREEN}   ✅ Логин работает${NC}"
        else
            echo -e "${RED}   ❌ Логин не работает${NC}"
        fi
        ;;
    redis)
        echo -e "${YELLOW}   Проверка кэша...${NC}"
        if curl -s http://localhost:8080/api/v1/movies > /dev/null 2>&1; then
            echo -e "${GREEN}   ✅ Запросы работают${NC}"
        else
            echo -e "${RED}   ❌ Запросы не работают${NC}"
        fi
        ;;
esac

# Проверка логов
echo -e "\n${BLUE}9️⃣  Логи восстановленного пода:${NC}"
kubectl logs -n $NAMESPACE $POD_NAME --tail=15

# Результаты
echo -e "\n${GREEN}╔════════════════════════════════════════╗${NC}"
echo -e "${GREEN}║   Эксперимент завершен                 ║${NC}"
echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"

echo -e "\n${BLUE}📊 Результаты:${NC}"
echo -e "   База данных: $DB_TYPE"
echo -e "   Под: $POD_NAME"
echo -e "   Статус: $(kubectl get pod -n $NAMESPACE $POD_NAME -o jsonpath='{.status.phase}')"

echo -e "\n${YELLOW}💡 Рекомендации:${NC}"
echo "   - Проверьте логи зависимых сервисов"
echo "   - Проверьте метрики connection pool"
echo "   - Проверьте, были ли потери данных"
echo "   - Убедитесь, что транзакции откатились корректно"
echo "   - Проверьте время восстановления"
