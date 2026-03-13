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
        --www-dir=*)
            WWW_DIR="${arg#*=}"
            ;;
        --pxe-interface=*)
            PXE_INTERFACE="${arg#*=}"
            ;;
        --network=*)
            NETWORK="${arg#*=}"
            ;;
        --dnsmasq-conf-dir=*)
            DNSMASQ_CONF_DIR="${arg#*=}"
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

if [ -z "$DNSMASQ_CONF_DIR" ]; then
    echo "错误: --dnsmasq-conf-dir 参数是必填的"
    exit 1
fi

if [ -z "$WWW_DIR" ]; then
    echo "错误: --www-dir 参数是必填的"
    exit 1
fi



if [ -z "$TIMEZONE" ]; then
    echo "错误: --timezone 参数是必填的"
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
ENPASSWORD=$(openssl passwd -1 "$PASSWORD")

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
    sed -i "s|set default=.*|set default=\"1\"|g" "$path"
    
    # 替换 timeout 值
    sed -i "s|set timeout=.*|set timeout=5|g" "$path"
    
    # 替换 CentOS 菜单中的 IP
    sed -i "s|http://[0-9.]\+/iso-centos79|http://$ip/iso-centos79|g" "$path"
    sed -i "s|http://[0-9.]\+/kickstart/ks79.cfg|http://$ip/kickstart/ks79.cfg|g" "$path"
        
    echo "修改: $path"
}

# 修改 kickstart 文件
modify_kickstart() {
    local path="$1"
    local ip="$2"
    local timezone="$3"
    local username="${4}"
    
    # 检查文件是否存在
    if [ ! -f "$path" ]; then
        echo "错误: 文件 $path 不存在"
        exit 1
    fi
    
    # 修改文件内容
    # 替换 root 密码
    sed -i "s|rootpw --iscrypted.*|rootpw --iscrypted $ENPASSWORD|g" "$path"
    
    # 替换时区
    sed -i "s|timezone .*|timezone $timezone|g" "$path"
    
    # 替换网络安装 URL
    sed -i "s|url --url=\"http://[0-9.]\+/iso-centos79\"|url --url=\"http://$ip/iso-centos79\"|g" "$path"

    
    # 替换用户创建部分
    sed -i "s|useradd .*|useradd $username|g" "$path"
    sed -i "s|echo '.*:' .* | chpasswd -e|echo '$username:$ENPASSWORD' | chpasswd -e|g" "$path"
    
    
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
        
        if [ ! -d "$DNSMASQ_CONF_DIR" ]; then
            echo "错误: 共享目录 $DNSMASQ_CONF_DIR 不存在"
            echo "请确保指定的 dnsmasq 配置目录存在"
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
        local container_name="pxe-server-all"
        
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
    KICKSTART_PATH="$WWW_DIR/kickstart/ks79.cfg"
    CHRONY_CONF_PATH="$WWW_DIR/configs/centos79/chrony.conf"
    
    # 确保目录存在
    ensure_dir "$(dirname "$GRUB_CFG_PATH")"
    ensure_dir "$(dirname "$KICKSTART_PATH")"
    ensure_dir "$(dirname "$CHRONY_CONF_PATH")"
    
    # 修改文件
    modify_grub_cfg "$GRUB_CFG_PATH" "$IP"
    modify_kickstart "$KICKSTART_PATH" "$IP" "$TIMEZONE"  "$USERNAME" 
    modify_chrony_conf "$CHRONY_CONF_PATH" "$NTP_SERVERS"
    
    # 启动或重启 PXE 容器
    handle_pxe_container
    
    echo "所有操作完成！"
}

# 执行主函数
main
