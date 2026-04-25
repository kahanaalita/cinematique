#!/bin/bash

# Скрипт для запуска load тестов Cinematique
# Использование: ./run-load-tests.sh [test-type] [service]
# Примеры:
#   ./run-load-tests.sh smoke          # Запустить smoke test
#   ./run-load-tests.sh load           # Запустить load test
#   ./run-load-tests.sh service auth   # Запустить тест auth-service

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Проверка установки k6
check_k6() {
    if ! command -v k6 &> /dev/null; then
        echo -e "${RED}❌ k6 не установлен${NC}"
        echo -e "${YELLOW}Установите k6:${NC}"
        echo "  macOS: brew install k6"
        echo "  Linux: https://k6.io/docs/getting-started/installation/"
        exit 1
    fi
    echo -e "${GREEN}✅ k6 установлен: $(k6 version)${NC}"
}

# Проверка запущенных сервисов
check_services() {
    echo -e "${BLUE}🔍 Проверка доступности сервисов...${NC}"
    
    if curl -s http://localhost:8080/health > /dev/null 2>&1; then
        echo -e "${GREEN}✅ API Gateway доступен${NC}"
    else
        echo -e "${RED}❌ API Gateway недоступен на http://localhost:8080${NC}"
        echo -e "${YELLOW}Запустите сервисы: docker-compose up -d${NC}"
        exit 1
    fi
}

# Создание директории для результатов
setup_results_dir() {
    RESULTS_DIR="results/$(date +%Y%m%d-%H%M%S)"
    mkdir -p "$RESULTS_DIR"
    echo -e "${GREEN}📁 Результаты будут сохранены в: $RESULTS_DIR${NC}"
}

# Запуск smoke test
run_smoke() {
    echo -e "${BLUE}🔥 Запуск Smoke Test...${NC}"
    k6 run --out json="$RESULTS_DIR/smoke.json" scenarios/smoke.js
}

# Запуск load test
run_load() {
    echo -e "${BLUE}⚡ Запуск Load Test...${NC}"
    k6 run --out json="$RESULTS_DIR/load.json" scenarios/load.js
}

# Запуск stress test
run_stress() {
    echo -e "${BLUE}💪 Запуск Stress Test...${NC}"
    k6 run --out json="$RESULTS_DIR/stress.json" scenarios/stress.js
}

# Запуск spike test
run_spike() {
    echo -e "${BLUE}📈 Запуск Spike Test...${NC}"
    k6 run --out json="$RESULTS_DIR/spike.json" scenarios/spike.js
}

# Запуск soak test
run_soak() {
    echo -e "${BLUE}🕐 Запуск Soak Test (длительный)...${NC}"
    echo -e "${YELLOW}⚠️  Этот тест займет более 1 часа${NC}"
    read -p "Продолжить? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        k6 run --out json="$RESULTS_DIR/soak.json" scenarios/soak.js
    else
        echo -e "${YELLOW}Soak test пропущен${NC}"
    fi
}

# Запуск теста для конкретного сервиса
run_service_test() {
    local service=$1
    echo -e "${BLUE}🎯 Запуск теста для $service...${NC}"
    
    case $service in
        auth)
            k6 run --out json="$RESULTS_DIR/auth-service.json" services/auth-service.js
            ;;
        user)
            k6 run --out json="$RESULTS_DIR/user-service.json" services/user-service.js
            ;;
        movie)
            k6 run --out json="$RESULTS_DIR/movie-service.json" services/movie-service.js
            ;;
        actor)
            k6 run --out json="$RESULTS_DIR/actor-service.json" services/actor-service.js
            ;;
        search)
            k6 run --out json="$RESULTS_DIR/search-service.json" services/search-service.js
            ;;
        analytics)
            k6 run --out json="$RESULTS_DIR/analytics-service.json" services/analytics-service.js
            ;;
        all)
            echo -e "${BLUE}🚀 Запуск тестов для всех сервисов...${NC}"
            run_service_test auth
            run_service_test user
            run_service_test movie
            run_service_test actor
            run_service_test search
            run_service_test analytics
            ;;
        *)
            echo -e "${RED}❌ Неизвестный сервис: $service${NC}"
            echo "Доступные сервисы: auth, user, movie, actor, search, analytics, all"
            exit 1
            ;;
    esac
}

# Запуск всех сценариев
run_all_scenarios() {
    echo -e "${BLUE}🚀 Запуск всех сценариев тестирования...${NC}"
    run_smoke
    echo -e "${GREEN}✅ Smoke test завершен${NC}\n"
    
    run_load
    echo -e "${GREEN}✅ Load test завершен${NC}\n"
    
    run_stress
    echo -e "${GREEN}✅ Stress test завершен${NC}\n"
    
    run_spike
    echo -e "${GREEN}✅ Spike test завершен${NC}\n"
    
    # Soak test опционально
    run_soak
}

# Показать помощь
show_help() {
    echo "Использование: ./run-load-tests.sh [command] [options]"
    echo ""
    echo "Команды:"
    echo "  smoke              Запустить smoke test (минимальная нагрузка)"
    echo "  load               Запустить load test (средняя нагрузка)"
    echo "  stress             Запустить stress test (высокая нагрузка)"
    echo "  spike              Запустить spike test (резкие скачки)"
    echo "  soak               Запустить soak test (длительная нагрузка)"
    echo "  service <name>     Запустить тест для конкретного сервиса"
    echo "  all                Запустить все сценарии"
    echo "  help               Показать эту справку"
    echo ""
    echo "Сервисы:"
    echo "  auth               Auth Service"
    echo "  user               User Service"
    echo "  movie              Movie Service"
    echo "  actor              Actor Service"
    echo "  search             Search Service"
    echo "  analytics          Analytics Service"
    echo "  all                Все сервисы"
    echo ""
    echo "Примеры:"
    echo "  ./run-load-tests.sh smoke"
    echo "  ./run-load-tests.sh load"
    echo "  ./run-load-tests.sh service auth"
    echo "  ./run-load-tests.sh service all"
    echo "  ./run-load-tests.sh all"
}

# Главная функция
main() {
    echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
    echo -e "${BLUE}║   Cinematique Load Testing Suite      ║${NC}"
    echo -e "${BLUE}╚════════════════════════════════════════╝${NC}\n"
    
    check_k6
    check_services
    setup_results_dir
    
    case ${1:-help} in
        smoke)
            run_smoke
            ;;
        load)
            run_load
            ;;
        stress)
            run_stress
            ;;
        spike)
            run_spike
            ;;
        soak)
            run_soak
            ;;
        service)
            if [ -z "$2" ]; then
                echo -e "${RED}❌ Укажите имя сервиса${NC}"
                show_help
                exit 1
            fi
            run_service_test "$2"
            ;;
        all)
            run_all_scenarios
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            echo -e "${RED}❌ Неизвестная команда: $1${NC}\n"
            show_help
            exit 1
            ;;
    esac
    
    echo -e "\n${GREEN}╔════════════════════════════════════════╗${NC}"
    echo -e "${GREEN}║   Тестирование завершено успешно! ✅   ║${NC}"
    echo -e "${GREEN}╚════════════════════════════════════════╝${NC}"
    echo -e "${BLUE}📊 Результаты сохранены в: $RESULTS_DIR${NC}"
}

# Запуск
main "$@"
