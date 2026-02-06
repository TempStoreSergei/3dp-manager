#!/usr/bin/env bash
set -euo pipefail

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

ERRORS=0
WARNINGS=0

print_header() {
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${BLUE}  3DP-MANAGER - Проверка системных требований${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
}

check_pass() { echo -e "[${GREEN}✓${NC}] $1"; }
check_fail() { echo -e "[${RED}✗${NC}] $1"; ((ERRORS++)); }
check_warn() { echo -e "[${YELLOW}⚠${NC}] $1"; ((WARNINGS++)); }

check_root() {
    echo "Проверка прав доступа..."
    if [[ $EUID -eq 0 ]]; then
        check_pass "Запущено от root"
    else
        check_fail "Скрипт должен быть запущен от root (используйте sudo)"
    fi
    echo ""
}

check_os() {
    echo "Проверка операционной системы..."
    if [[ -f /etc/os-release ]]; then
        . /etc/os-release
        if [[ "$ID" == "ubuntu" || "$ID" == "debian" ]]; then
            check_pass "OS: $PRETTY_NAME"
        else
            check_fail "OS: $PRETTY_NAME (Требуется Ubuntu или Debian)"
        fi
    else
        check_fail "Не удалось определить ОС"
    fi
    echo ""
}

check_node() {
    echo "Проверка Node.js..."
    if command -v node &> /dev/null; then
        NODE_VERSION=$(node -v | sed 's/v//')
        MAJOR_VERSION=$(echo "$NODE_VERSION" | cut -d. -f1)

        if [[ $MAJOR_VERSION -ge 18 ]]; then
            check_pass "Node.js v$NODE_VERSION установлен"
        else
            check_warn "Node.js v$NODE_VERSION (рекомендуется >= v18)"
        fi
    else
        check_warn "Node.js не установлен (опционально для разработки)"
    fi
    echo ""
}

check_docker() {
    echo "Проверка Docker..."
    if command -v docker &> /dev/null; then
        DOCKER_VERSION=$(docker --version | awk '{print $3}' | sed 's/,//')
        check_pass "Docker $DOCKER_VERSION установлен"

        if systemctl is-active --quiet docker 2>/dev/null; then
            check_pass "Docker daemon запущен"
        else
            check_fail "Docker daemon не запущен (запустите: systemctl start docker)"
        fi

        if docker compose version &> /dev/null; then
            COMPOSE_VERSION=$(docker compose version --short 2>/dev/null || echo "unknown")
            check_pass "Docker Compose v$COMPOSE_VERSION установлен"
        else
            check_fail "Docker Compose не установлен"
        fi
    else
        check_fail "Docker не установлен"
        echo "  Установите: curl -fsSL https://get.docker.com | sh"
    fi
    echo ""
}

check_postgres() {
    echo "Проверка PostgreSQL..."
    if command -v docker &> /dev/null; then
        if docker ps --format '{{.Names}}' 2>/dev/null | grep -q "3dp-postgres"; then
            check_pass "PostgreSQL контейнер запущен (3dp-postgres)"
        else
            check_warn "PostgreSQL контейнер не найден (будет создан при установке)"
        fi
    else
        check_warn "Docker не найден, пропуск проверки PostgreSQL"
    fi
    echo ""
}

check_ports() {
    echo "Проверка доступности портов..."

    PORTS_TO_CHECK=(80 443 3000 5432)
    for PORT in "${PORTS_TO_CHECK[@]}"; do
        if command -v ss &> /dev/null; then
            if ss -ltn 2>/dev/null | awk '{print $4}' | grep -q ":$PORT\$"; then
                PROCESS=$(ss -ltnp 2>/dev/null | grep ":$PORT " | awk '{print $6}' | head -1 || echo "unknown")
                check_warn "Порт $PORT занят ($PROCESS)"
            else
                check_pass "Порт $PORT свободен"
            fi
        elif command -v netstat &> /dev/null; then
            if netstat -ln 2>/dev/null | grep -q ":$PORT "; then
                check_warn "Порт $PORT занят"
            else
                check_pass "Порт $PORT свободен"
            fi
        else
            check_warn "Утилита ss/netstat не найдена, пропуск проверки порта $PORT"
            break
        fi
    done
    echo ""
}

check_memory() {
    echo "Проверка оперативной памяти..."

    if command -v free &> /dev/null; then
        TOTAL_MEM=$(free -m | grep Mem: | awk '{print $2}')
        AVAILABLE_MEM=$(free -m | grep Mem: | awk '{print $7}')
        SWAP=$(free -m | grep Swap: | awk '{print $2}')

        echo "  RAM: ${TOTAL_MEM}MB (доступно: ${AVAILABLE_MEM}MB)"
        echo "  Swap: ${SWAP}MB"

        if [[ $TOTAL_MEM -lt 1024 ]]; then
            if [[ $SWAP -eq 0 ]]; then
                check_fail "Мало RAM (<1GB) и нет Swap файла"
                echo "  Рекомендация: Создайте swap файл или увеличьте RAM"
            else
                check_warn "Мало RAM (<1GB), но есть Swap"
            fi
        elif [[ $TOTAL_MEM -lt 2048 ]]; then
            check_warn "RAM < 2GB (рекомендуется минимум 2GB)"
        else
            check_pass "RAM достаточно (${TOTAL_MEM}MB)"
        fi
    else
        check_warn "Команда free не найдена, пропуск проверки памяти"
    fi
    echo ""
}

check_disk() {
    echo "Проверка дискового пространства..."

    if command -v df &> /dev/null; then
        DISK_AVAILABLE=$(df -BG /opt 2>/dev/null | tail -1 | awk '{print $4}' | sed 's/G//' || echo "0")

        if [[ -z "$DISK_AVAILABLE" ]] || [[ "$DISK_AVAILABLE" == "0" ]]; then
            DISK_AVAILABLE=$(df -BG / 2>/dev/null | tail -1 | awk '{print $4}' | sed 's/G//' || echo "0")
        fi

        if [[ $DISK_AVAILABLE -lt 5 ]]; then
            check_fail "Мало места на диске (<5GB доступно)"
        elif [[ $DISK_AVAILABLE -lt 10 ]]; then
            check_warn "Мало места на диске (<10GB, рекомендуется >10GB)"
        else
            check_pass "Свободно ${DISK_AVAILABLE}GB"
        fi
    else
        check_warn "Команда df не найдена, пропуск проверки диска"
    fi
    echo ""
}

check_utilities() {
    echo "Проверка необходимых утилит..."

    UTILS=(curl jq openssl tar hostname)
    for UTIL in "${UTILS[@]}"; do
        if command -v "$UTIL" &> /dev/null; then
            check_pass "$UTIL установлен"
        else
            check_fail "$UTIL не установлен"
            echo "  Установите: apt-get install -y $UTIL"
        fi
    done

    # Проверка ss или netstat
    if command -v ss &> /dev/null; then
        check_pass "ss установлен"
    elif command -v netstat &> /dev/null; then
        check_pass "netstat установлен"
    else
        check_fail "ss или netstat не установлен"
        echo "  Установите: apt-get install -y iproute2 или net-tools"
    fi

    echo ""
}

check_network() {
    echo "Проверка сетевого подключения..."

    if ping -c 1 -W 2 8.8.8.8 &> /dev/null; then
        check_pass "Интернет соединение доступно"
    else
        check_fail "Нет подключения к интернету"
    fi

    if command -v curl &> /dev/null; then
        if curl -s --head --max-time 5 https://github.com 2>/dev/null | head -n 1 | grep -q "HTTP"; then
            check_pass "HTTPS соединение работает"
        else
            check_warn "Проблемы с HTTPS соединением"
        fi
    else
        check_warn "curl не найден, пропуск проверки HTTPS"
    fi
    echo ""
}

check_existing_installation() {
    echo "Проверка существующей установки..."

    if [[ -d "/opt/3dp-manager" ]]; then
        check_warn "Обнаружена существующая установка в /opt/3dp-manager"

        if [[ -f "/opt/3dp-manager/docker-compose.yml" ]]; then
            VERSION=$(grep 'image:.*3dp-manager' /opt/3dp-manager/docker-compose.yml 2>/dev/null | head -1 | awk -F: '{print $3}' || echo "unknown")
            echo "  Версия: $VERSION"
        fi
    else
        check_pass "Чистая система, готова к установке"
    fi
    echo ""
}

print_summary() {
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${BLUE}  Итоги проверки${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""

    if [[ $ERRORS -eq 0 && $WARNINGS -eq 0 ]]; then
        echo -e "${GREEN}✓ Все проверки пройдены! Система готова к установке.${NC}"
        echo ""
        echo "Для установки выполните:"
        echo "  sudo bash install.sh"
    elif [[ $ERRORS -eq 0 ]]; then
        echo -e "${YELLOW}⚠ Проверки пройдены с предупреждениями ($WARNINGS)${NC}"
        echo "  Установка возможна, но рекомендуется устранить предупреждения"
    else
        echo -e "${RED}✗ Обнаружено критических ошибок: $ERRORS${NC}"
        echo -e "${YELLOW}  Предупреждений: $WARNINGS${NC}"
        echo ""
        echo "Устраните ошибки перед установкой"
        exit 1
    fi
}

# Главная функция
main() {
    print_header

    check_root
    check_os
    check_docker
    check_postgres
    check_node
    check_memory
    check_disk
    check_ports
    check_utilities
    check_network
    check_existing_installation

    print_summary
}

main
