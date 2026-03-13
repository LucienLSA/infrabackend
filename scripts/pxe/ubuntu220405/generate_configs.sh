#!/bin/bash

# 修改配置文件脚本
# 用法: ./modify_configs.sh --ip=192.168.110.141 --password=mypassword

# 默认值 - 所有参数都需要通过输入参数写入
IP="" #PXE服务端IP
TIMEZONE=""
SOURCE_ID=""
DRIVERS_INSTALL=""
KERNEL_PACKAGE=""
HOSTNAME=""
USERNAME=""
PASSWORD=""
NTP_SERVERS=""
TFTPBOOT_DIR=""
WWW_DIR=""
DNSMASQ_CONF_DIR=""
# 新增参数
PXE_INTERFACE="" # 网络接口名称
NETWORK="" # 网段

# 解析命令行参数
for arg in "$@"; do
    case $arg in
        --ip=*)
            IP="${arg#*=}"
            ;;
        --timezone=*)
            TIMEZONE="${arg#*=}"
            ;;
        --source-id=*)
            SOURCE_ID="${arg#*=}"
            ;;
        --drivers-install=*)
            DRIVERS_INSTALL="${arg#*=}"
            ;;
        --kernel-package=*)
            KERNEL_PACKAGE="${arg#*=}"
            ;;
        --hostname=*)
            HOSTNAME="${arg#*=}"
            ;;
        --username=*)
            USERNAME="${arg#*=}"
            ;;
        --password=*)
            PASSWORD="${arg#*=}"
            ;;
        --ntp-servers=*)
            NTP_SERVERS="${arg#*=}"
            ;;
        --tftpboot-dir=*)
            TFTPBOOT_DIR="${arg#*=}"
            ;;
        --dnsmasq-conf-dir=*)
            DNSMASQ_CONF_DIR="${arg#*=}"
            ;;
        --www-dir=*)
            WWW_DIR="${arg#*=}"
            ;;
        --pxe-interface=*)
            PXE_INTERFACE="${arg#*=}"
            ;;
        --network=*)
            NETWORK="${arg#*=}"
            ;;
        *)
            echo "未知参数: $arg"
            exit 1
            ;;
    esac
done

# 验证必填参数
if [ -z "$IP" ]; then
    echo "错误: --ip 参数是必填的"
    exit 1
fi

if [ -z "$PASSWORD" ]; then
    echo "错误: --password 参数是必填的"
    exit 1
fi

if [ -z "$TFTPBOOT_DIR" ]; then
    echo "错误: --tftpboot-dir 参数是必填的"
    exit 1
fi

if [ -z "$WWW_DIR" ]; then
    echo "错误: --www-dir 参数是必填的"
    exit 1
fi



if [ -z "$USERNAME" ]; then
    echo "错误: --username 参数是必填的"
    exit 1
fi

if [ -z "$NTP_SERVERS" ]; then
    echo "错误: --ntp-servers 参数是必填的"
    exit 1
fi



# 加密密码
ENPASSWORD=$(mkpasswd -m sha-512 "$PASSWORD")

# 确保目录存在
ensure_dir() {
    local dir=$1
    mkdir -p "$dir"
}

# 修改 grub.cfg 文件
modify_grub_cfg() {
    local path=$1
    local ip=$2
    
    # 检查文件是否存在
    if [ ! -f "$path" ]; then
        echo "错误: 文件 $path 不存在"
        exit 1
    fi
    
    # 修改文件内容
    # 替换 default 值
    sed -i "s|set default=.*|set default=\"0\"|g" "$path"
    
    # 替换 timeout 值
    sed -i "s|set timeout=.*|set timeout=5|g" "$path"
    
    # 替换 Ubuntu 菜单中的 IP
    sed -i "s|http://[0-9.]\+/iso-ubuntu220405/new-ubuntu.iso|http://$ip/iso-ubuntu220405/new-ubuntu.iso|g" "$path"
    sed -i "s|http://[0-9.]\+/autoinstall/ubuntu220405/|http://$ip/autoinstall/ubuntu220405/|g" "$path"
    
    echo "修改: $path"
}

# 修改 user-data 文件
modify_user_data() {
    local path="$1"
    local ip="$2"
    local timezone="$3"
    local source_id="$4"
    local drivers_install="$5"
    local kernel_package="$6"
    local hostname="$7"
    local username="${8}"
    local password="${9}"
    
    # 检查文件是否存在
    if [ ! -f "$path" ]; then
        echo "错误: 文件 $path 不存在"
        exit 1
    fi
    
    # 修改文件内容
    # 替换时区
    sed -i "s|timezone: .*|timezone: $timezone|g" "$path"
    
    # 替换 source id
    sed -i "s|id: SOURCE_ID_PLACEHOLDER|id: $source_id|g" "$path"
    
    # 替换 drivers install
    sed -i "s|install: DRIVERS_INSTALL_PLACEHOLDER|install: $drivers_install|g" "$path"
    
    # 替换 kernel package
    sed -i "s|package: KERNEL_PACKAGE_PLACEHOLDER|package: $kernel_package|g" "$path"
    
    # 替换主机名
    sed -i "s|hostname: HOSTNAME_PLACEHOLDER|hostname: $hostname|g" "$path"
    
    # 替换用户名
    sed -i "s|username: USERNAME_PLACEHOLDER|username: $username|g" "$path"
    
    # 替换密码
    sed -i "s|password: 'PASSWORD_PLACEHOLDER'|password: '$password'|g" "$path"
    
    # 替换 IP 地址
    sed -i "s|http://IP_PLACEHOLDER/|http://$ip/|g" "$path"
    
    echo "修改: $path"
}

# 修改 chrony.conf 文件
modify_chrony_conf() {
    local path=$1
    local ntp_servers=$2
    
    # 检查文件是否存在
    if [ ! -f "$path" ]; then
        echo "错误: 文件 $path 不存在"
        exit 1
    fi
    
    # 备份原文件
    cp "$path" "$path.bak"
    
    # 清空文件内容
    > "$path"
    
    # 分割 NTP 服务器列表
    IFS=',' read -ra servers <<< "$ntp_servers"
    
    local i=0
    for server in "${servers[@]}"; do
        server=$(echo "$server" | xargs)  # 去除空格
        if [ $i -eq 0 ]; then
            echo "server {{ $server }} iburst prefer" >> "$path"
        else
            echo "server {{ $server }} iburst " >> "$path"
        fi
        i=$((i+1))
    done
    
    echo "修改: $path"
}

# 主函数
main() {
    # 检查共享目录是否存在
    check_shared_directories() {
        if [ ! -d "$TFTPBOOT_DIR" ]; then
            echo "错误: 共享目录 $TFTPBOOT_DIR 不存在"
            echo "请确保指定的 tftpboot 目录存在"
            exit 1
        fi
        
        if [ ! -d "$WWW_DIR" ]; then
            echo "错误: 共享目录 $WWW_DIR 不存在"
            echo "请确保指定的 www 目录存在"
            exit 1
        fi
        
        echo "✓ 共享目录检查通过"
    }
    
    # 检查是否安装了 docker
    check_docker_installed() {
        if ! command -v docker &> /dev/null; then
            echo "错误: docker 软件未安装"
            exit 1
        fi
        
        echo "✓ Docker 检查通过"
    }
    
    # 检查并处理 PXE 容器
    handle_pxe_container() {
        local container_name="pxe-server"
        
        # 检查容器是否存在
        if docker ps -a | grep -q "$container_name"; then
            echo "✓ 发现存在的 PXE 容器: $container_name"
        else
            echo "✗ 未发现 PXE 容器: $container_name"
        fi
    }
    
    # 执行检查
    check_shared_directories
    check_docker_installed
    
    # 配置文件路径
    GRUB_CFG_PATH="$TFTPBOOT_DIR/grub/grub.cfg"
    USER_DATA_PATH="$WWW_DIR/autoinstall/ubuntu220405/user-data"
    CHRONY_CONF_PATH="$WWW_DIR/configs/ubuntu220405/chrony.conf"
    
    # 确保目录存在
    ensure_dir "$(dirname "$GRUB_CFG_PATH")"
    ensure_dir "$(dirname "$USER_DATA_PATH")"
    ensure_dir "$(dirname "$CHRONY_CONF_PATH")"
    
    # 修改文件
    modify_grub_cfg "$GRUB_CFG_PATH" "$IP"
    modify_user_data "$USER_DATA_PATH" "$IP" "$TIMEZONE" "$SOURCE_ID" "$DRIVERS_INSTALL" "$KERNEL_PACKAGE" "$HOSTNAME" "$USERNAME" "$ENPASSWORD"
    modify_chrony_conf "$CHRONY_CONF_PATH" "$NTP_SERVERS"
    
    # 启动或重启 PXE 容器
    handle_pxe_container
    
    echo "所有操作完成！"
}

# 执行主函数
main
