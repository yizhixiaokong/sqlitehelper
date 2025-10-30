#!/bin/bash

# SQLite Helper 服务器管理脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 应用配置
APP_NAME="sqlitehelper"
DEFAULT_APP_PATH="./sqlitehelper"
APP_PATH="$DEFAULT_APP_PATH"
LOG_FILE="./${APP_NAME}.log"
PID_FILE="./${APP_NAME}.pid"
DEFAULT_PORT="8080"
PORT="$DEFAULT_PORT"

# 函数：打印带颜色的信息
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 显示帮助信息
show_help() {
    echo "SQLite Helper 服务器管理脚本"
    echo ""
    echo "用法: $0 [命令] [选项]"
    echo ""
    echo "命令:"
    echo "  start       启动服务器"
    echo "  stop        停止服务器"
    echo "  status      查看服务器状态"
    echo "  restart     重启服务器"
    echo "  help        显示此帮助信息"
    echo ""
    echo "选项:"
    echo "  -p, --port PORT  指定服务器端口 (默认: $DEFAULT_PORT)"
    echo "  -a, --app PATH   指定应用程序路径 (默认: $DEFAULT_APP_PATH)"
    echo ""
    echo "示例:"
    echo "  $0 start"
    echo "  $0 start -p 8080"
    echo "  $0 start -a ./bin/sqlitehelper"
    echo "  $0 restart -p 9090 -a /usr/local/bin/sqlitehelper"
    echo "  $0 status"
}

# 启动服务器
start_server() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE")
        if ps -p "$pid" > /dev/null; then
            print_warning "服务 $APP_NAME 已经在运行 (PID: $pid)"
            return 1
        fi
    fi

    print_info "启动 $APP_NAME 服务... (端口: $PORT)"
    
    if [ ! -f "$APP_PATH" ]; then
        print_error "可执行文件不存在: $APP_PATH"
        print_info "请确保可执行文件在正确位置"
        exit 1
    fi
    
    nohup "$APP_PATH" server -p "$PORT" > "$LOG_FILE" 2>&1 &
    echo $! > "$PID_FILE"
    
    print_success "服务已启动，PID: $(cat "$PID_FILE")，监听端口: $PORT"
    print_info "日志输出: $LOG_FILE"
    print_info "健康检查: http://localhost:$PORT/health"
}

# 停止服务器
stop_server() {
    if [ ! -f "$PID_FILE" ]; then
        print_warning "PID 文件不存在，服务可能未运行"
        return 1
    fi

    pid=$(cat "$PID_FILE")
    print_info "停止 $APP_NAME 服务 (PID: $pid)..."
    
    if ps -p "$pid" > /dev/null; then
        kill "$pid"
        sleep 2
        if ps -p "$pid" > /dev/null; then
            print_warning "强制终止进程..."
            kill -9 "$pid"
        fi
    fi

    rm -f "$PID_FILE"
    print_success "服务已停止"
}

# 查看服务器状态
check_status() {
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE")
        if ps -p "$pid" > /dev/null; then
            print_success "服务 $APP_NAME 正在运行 (PID: $pid)"
            return 0
        else
            print_warning "PID 文件存在但服务未运行"
            return 1
        fi
    else
        print_info "服务 $APP_NAME 未运行"
        return 3
    fi
}

# 重启服务器
restart_server() {
    print_info "重启 $APP_NAME 服务..."
    stop_server
    sleep 2
    start_server
}

# 解析命令行参数
ACTION=""
while [[ $# -gt 0 ]]; do
    case $1 in
        -p|--port)
            PORT="$2"
            shift 2
            ;;
        -a|--app)
            APP_PATH="$2"
            shift 2
            ;;
        start|stop|status|restart)
            ACTION="$1"
            shift
            ;;
        help|--help|-h)
            ACTION="help"
            shift
            ;;
        *)
            if [ -z "$ACTION" ]; then
                ACTION="$1"
            fi
            shift
            ;;
    esac
done

# 如果没有指定动作，显示帮助信息
if [ -z "$ACTION" ]; then
    show_help
    exit 1
fi

# 主逻辑
case "$ACTION" in
    "start")
        start_server
        ;;
    "stop")
        stop_server
        ;;
    "status")
        check_status
        ;;
    "restart")
        restart_server
        ;;
    "help")
        show_help
        ;;
    *)
        print_error "未知命令: $ACTION"
        show_help
        exit 1
        ;;
esac

exit 0
