#!/bin/bash

# Скрипт для запуска E2E тестов
# Использование: ./run_tests.sh [options]

set -e

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # Без цвета

# Функция для вывода сообщений
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Проверка доступности сервисов
check_services() {
    log_info "Checking service availability..."
    
    local max_retries=30
    local retry_delay=2
    local api_gateway_url="${API_GATEWAY_URL:-http://localhost:8080}"
    
    for i in $(seq 1 $max_retries); do
        if curl -f -s "${api_gateway_url}/health" > /dev/null 2>&1; then
            log_info "✓ API Gateway is available"
            return 0
        fi
        
        if [ $i -eq $max_retries ]; then
            log_error "API Gateway is not available after ${max_retries} retries"
            log_error "Please start the services first:"
            log_error "  cd ../.. && docker-compose up -d"
            return 1
        fi
        
        log_warn "Waiting for API Gateway... (attempt $i/$max_retries)"
        sleep $retry_delay
    done
}

# Запуск тестов
run_tests() {
    local test_type="${1:-smoke}"
    
    log_info "Running E2E tests: $test_type"
    
    case $test_type in
        all|smoke)
            go test -v -timeout 10m
            ;;
        short)
            go test -v -short -timeout 5m
            ;;
        *)
            log_error "Unknown test type: $test_type"
            log_info "Available types: smoke, all, short"
            return 1
            ;;
    esac
}

# Запуск с docker-compose
run_with_docker() {
    log_info "Starting services with docker-compose..."
    
    cd ../..
    docker-compose up -d
    cd tests/e2e
    
    log_info "Waiting for services to be ready..."
    sleep 30
    
    if check_services; then
        run_tests "${1:-all}"
        local test_result=$?
        
        log_info "Stopping services..."
        cd ../..
        docker-compose down
        cd tests/e2e
        
        return $test_result
    else
        log_error "Services failed to start"
        cd ../..
        docker-compose down
        cd tests/e2e
        return 1
    fi
}

# Показать помощь
show_help() {
    cat << EOF
Usage: ./run_tests.sh [OPTIONS] [TEST_TYPE]

OPTIONS:
    -h, --help          Show this help message
    -d, --docker        Run with docker-compose
    -k, --k8s           Run in Kubernetes (with port-forward)
    -c, --check-only    Only check service availability
    -s, --skip-check    Skip service availability check

TEST_TYPE:
    smoke               Run supported smoke flow (default)
    all                 Alias for smoke
    short               Run smoke flow in short mode

ENVIRONMENT VARIABLES:
    API_GATEWAY_URL     API Gateway URL (default: http://localhost:8080)

EXAMPLES:
    ./run_tests.sh                      # Run smoke flow
    ./run_tests.sh short                # Run smoke flow in short mode
    ./run_tests.sh smoke                # Run smoke flow
    ./run_tests.sh -d                   # Run with docker-compose
    ./run_tests.sh -d smoke             # Run smoke flow with docker
    ./run_tests.sh -c                   # Only check services
    API_GATEWAY_URL=http://api.local ./run_tests.sh  # Custom URL

EOF
}

# Главная функция
main() {
    local use_docker=false
    local use_k8s=false
    local check_only=false
    local skip_check=false
    local test_type="smoke"
    
    # Парсинг аргументов
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                show_help
                exit 0
                ;;
            -d|--docker)
                use_docker=true
                shift
                ;;
            -k|--k8s)
                use_k8s=true
                shift
                ;;
            -c|--check-only)
                check_only=true
                shift
                ;;
            -s|--skip-check)
                skip_check=true
                shift
                ;;
            *)
                test_type="$1"
                shift
                ;;
        esac
    done
    
    # Установка зависимостей
    if [ ! -f "go.sum" ]; then
        log_info "Installing dependencies..."
        go mod download
        go mod tidy
    fi
    
    # Только проверка сервисов
    if [ "$check_only" = true ]; then
        check_services
        exit $?
    fi
    
    # Запуск с docker-compose
    if [ "$use_docker" = true ]; then
        run_with_docker "$test_type"
        exit $?
    fi
    
    # Запуск в Kubernetes
    if [ "$use_k8s" = true ]; then
        log_info "Setting up port-forward to API Gateway..."
        kubectl port-forward svc/api-gateway 8080:8080 > /dev/null 2>&1 &
        local pf_pid=$!
        
        log_info "Waiting for port-forward..."
        sleep 5
        
        if check_services; then
            run_tests "$test_type"
            local test_result=$?
            
            log_info "Stopping port-forward..."
            kill $pf_pid 2>/dev/null || true
            
            exit $test_result
        else
            kill $pf_pid 2>/dev/null || true
            exit 1
        fi
    fi
    
    # Обычный запуск
    if [ "$skip_check" = false ]; then
        if ! check_services; then
            exit 1
        fi
    fi
    
    run_tests "$test_type"
}

# Запуск
main "$@"
