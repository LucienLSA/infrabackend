#!/bin/bash
# setup_pxe_ubuntu.sh - 修复版一键部署PXE安装服务器（全位置参数版）
# 用法: ./setup_pxe_ubuntu.sh <SERVER_IP> <SUBNET_BITS> <PXE_INTERFACE> <HOSTNAME> <USERNAME> <NTP_SERVER_IP> <PASSWORD> <ISO_PATH> <LOCALE> <TIMEZONE> <NETWORK_INTERFACE> <INSTALL_SOURCE> <INSTALL_DRIVERS> <KERNEL_PACKAGE> <DISK_PATH>
# 示例: ./setup_pxe_ubuntu.sh 192.168.100.1 24 eth0 ubuntu-server ubuntu 172.27.1.133 123456 /root/ubuntu-22.04.iso en_US.UTF-8 Asia/Shanghai ens33 ubuntu-server false linux-generic /dev/sda

set -e

# ========== 核心修改1：扩展位置参数至15个并校验 ==========
# 检查参数数量
if [ $# -ne 15 ]; then
    echo "错误：参数数量不正确！"
    echo "用法：$0 <服务器IP> <子网掩码位数> <PXE网卡接口> <主机名> <用户名> <NTP服务端IP> <明文密码> <ISO路径> <语言> <时区> <网络接口> <安装源> <是否安装驱动> <内核包> <磁盘路径> "
    echo "示例：$0 192.168.100.1 24 eth0 ubuntu-server ubuntu 172.27.1.133 123456 /root/ubuntu-22.04.iso en_US.UTF-8 Asia/Shanghai ens33 ubuntu-server false linux-generic /dev/sda"
    exit 1
fi

# 赋值位置参数到变量
SERVER_IP=$1          # 位置参数1：服务器IP
SUBNET_BITS=$2        # 位置参数2：子网掩码位数
PXE_INTERFACE=$3      # 位置参数3：PXE网卡接口
HOSTNAME=$4           # 位置参数4：目标机器主机名
USERNAME=$5           # 位置参数5：目标机器用户名
NTP_SERVER_IP=$6      # 位置参数6：NTP服务端IP
PASSWORD=$7           # 位置参数7：明文密码
ISO_PATH=$8           # 位置参数8：Ubuntu ISO镜像路径
LOCALE=$9             # 位置参数9：语言
TIMEZONE=${10}         # 位置参数10：时区
NETWORK_INTERFACE=${11} # 位置参数11：网络接口
INSTALL_SOURCE=${12}    # 位置参数12：安装源
INSTALL_DRIVERS=${13}   # 位置参数13：是否安装驱动
KERNEL_PACKAGE=${14}    # 位置参数14：内核包
DISK_PATH=${15}         # 位置参数15：磁盘路径

# 检查所有参数非空
if [ -z "$SERVER_IP" ] || [ -z "$SUBNET_BITS" ] || [ -z "$PXE_INTERFACE" ] || [ -z "$HOSTNAME" ] || [ -z "$USERNAME" ] || [ -z "$NTP_SERVER_IP" ] || [ -z "$PASSWORD" ] || [ -z "$ISO_PATH" ] || [ -z "$LOCALE" ] || [ -z "$TIMEZONE" ] || [ -z "$NETWORK_INTERFACE" ] || [ -z "$INSTALL_SOURCE" ] || [ -z "$INSTALL_DRIVERS" ] || [ -z "$KERNEL_PACKAGE" ] || [ -z "$DISK_PATH" ]; then  
    echo "错误：所有参数均不能为空！"
    exit 1
fi

# 校验ISO文件和PXE文件是否存在（替代原交互式输入的校验）
if [ ! -f "$ISO_PATH" ]; then
    echo "错误：ISO文件不存在: $ISO_PATH"
    exit 1
fi

# ========== 核心补充：从ISO_PATH提取ISO文件名 ==========
ISO_FILENAME=$(basename "$ISO_PATH")
# 验证提取结果非空（防止异常）
if [ -z "$ISO_FILENAME" ]; then
    echo "错误：无法从ISO路径 $ISO_PATH 提取文件名！"
    exit 1
fi

echo "=== Ubuntu PXE自动安装服务器部署 ==="
echo "📌 传入参数："
echo "  服务器IP: $SERVER_IP"
echo "  子网掩码: /$SUBNET_BITS"
echo "  PXE网卡: $PXE_INTERFACE"
echo "  目标主机名: $HOSTNAME"
echo "  目标用户名: $USERNAME"
echo "  ISO镜像路径: $ISO_PATH"
echo "  ISO镜像文件名: $ISO_FILENAME"  # 新增：打印提取的文件名
echo "  NTP服务端IP: $NTP_SERVER_IP"


# 函数：安全清理目录
safe_clean_dir() {
    local dir=$1
    if [ -d "$dir" ]; then
        echo "清理目录: $dir"
        sudo rm -rf "$dir"/*
        sudo rmdir "$dir" 2>/dev/null || true
        sudo mkdir -p "$dir"
    else
        sudo mkdir -p "$dir"
    fi
}

# 函数：检查并卸载挂载点
check_unmount() {
    local mount_point=$1
    if mount | grep -q "$mount_point"; then
        echo "发现 $mount_point 已挂载，正在卸载..."
        sudo umount "$mount_point" 2>/dev/null || true
        sudo umount -l "$mount_point" 2>/dev/null || true  # 懒卸载
    fi
}

# 1. 安装必要软件
echo "[1/8] 安装软件包..."
#sudo apt update
sudo apt install -y dnsmasq nginx syslinux wakeonlan p7zip-full rsync whois

# 设置加密密码
ENPASSWORD=$(mkpasswd -m sha-512 "$PASSWORD")

# 2. 配置网络
echo "跳过网络配置"
# echo "[2/8] 配置网络接口..."
# # 备份原有网络配置
# if [ -f /etc/netplan/00-pxe-config.yaml ]; then
#     sudo cp /etc/netplan/00-pxe-config.yaml /etc/netplan/00-pxe-config.yaml.bak
#     echo "已备份原有网络配置"
# fi

# sudo tee /etc/netplan/00-pxe-config.yaml > /dev/null << EOF
# network:
#   version: 2
#   ethernets:
#     ${PXE_INTERFACE}:
#       dhcp4: no
#       addresses: [${SERVER_IP}/${SUBNET_BITS}]
# EOF
# sudo netplan apply

# 4. 配置dnsmasq
echo "[4/8] 配置dnsmasq..."
NETWORK=$(echo $SERVER_IP | cut -d'.' -f1-3)

safe_clean_dir "/tftpboot"

# 备份原有配置
if [ -f /etc/dnsmasq.conf ]; then
    sudo cp /etc/dnsmasq.conf /etc/dnsmasq.conf.bak
    echo "已备份原有dnsmasq配置"
fi

sudo tee /etc/dnsmasq.conf > /dev/null << EOF
# PXE Ubuntu自动安装配置
# 生成时间: $(date)

# 禁用DNS，只启用DHCP+TFTP
port=0

# DHCP设置
interface=${PXE_INTERFACE}
bind-interfaces
dhcp-range=${NETWORK}.100,${NETWORK}.200,12h
dhcp-match=set:efi-x86_64,option:client-arch,7
dhcp-boot=tag:efi-x86_64,bootx64.efi

# TFTP设置
enable-tftp
tftp-root=/tftpboot

# 日志
log-dhcp
log-queries
log-facility=/var/log/dnsmasq.log   
EOF

sleep 2

echo "重启dnsmasq服务..."
systemctl restart dnsmasq

echo "检查是否重启dnsmasq服务..."
ss -unlp| grep -E '67|69'

# 3. 准备Ubuntu镜像（移除交互式read，直接使用位置参数）
echo "[3/8] 准备Ubuntu镜像..."
# 清理并创建目录
safe_clean_dir "/var/www/html/ubuntu"

# 确保挂载点存在且未挂载
sudo mkdir -p /mnt/ubuntu-iso
check_unmount "/mnt/ubuntu-iso"
check_unmount "$ISO_PATH"  # 有时ISO本身会被挂载


# 复制操作系统镜像到HTTP目录（使用提取的ISO_FILENAME）
echo "将ISO镜像 $ISO_PATH 复制到HTTP目录..."

sudo mkdir -p /var/www/html/iso/
sudo cp "$ISO_PATH" /var/www/html/iso/"$ISO_FILENAME"
sudo chmod 755 /var/www/html/iso/"$ISO_FILENAME"  # 单独给ISO文件加执行/读取权限

# 统一设置html目录权限
sudo chmod -R 755 /var/www/html/

# 挂载ISO镜像
echo "挂载ISO镜像"
sudo mount -o loop,ro /var/www/html/iso/"$ISO_FILENAME" /mnt/ubuntu-iso/

# 检查是否挂载成功
if ! mount | grep -q "/mnt/ubuntu-iso"; then
    echo "错误：ISO挂载失败"
    exit 1
fi

echo "挂载ISO镜像成功..."


echo "autoinstall 存放meta-data和user-data"

sudo mkdir -p /var/www/html/autoinstall/


# 写入user-data（使用位置参数的主机名、用户名、加密密码）
sudo tee /var/www/html/autoinstall/user-data > /dev/null << EOF
#cloud-config
autoinstall:
  version: 1
  # 设置语言
  locale: $LOCALE
  # 设置时区
  timezone: $TIMEZONE
  keyboard:
    layout: us
  # 安装ubuntu服务器版，最小化选择 ubuntu-mini
  source:
    id: $INSTALL_SOURCE
    search_drivers: false
  # 网络配置,根据具体接口名称修改。
  network:
    version: 2
    ethernets:
      $NETWORK_INTERFACE: {dhcp4: true}
  # 是否安装第三方驱动
  drivers:
    install: $INSTALL_DRIVERS
  # 内核安装，linux-generic 通用内核
  kernel:
    package: $KERNEL_PACKAGE
  # 设置存储库，这里使用阿里云
  apt:
    fallback: offline-install
    mirror-selection:
      primary:
      - arches: [amd64]
        uri: http://mirrors.aliyun.com/ubuntu/
      - arches: [arm64]
        uri: http://mirrors.aliyun.com/ubuntu-ports
    preserve_sources_list: false
  # 配置存储，分区
  storage:
    config:
    - {ptable: gpt, path: $DISK_PATH, wipe: superblock-recursive, preserve: false, name: '', grub_device: false, type: disk, id: disk-sda}
    - {device: disk-sda, size: 300M, wipe: superblock, flag: boot , number: 1, preserve: false, grub_device: true, type: partition, id: partition-0}
    - {device: disk-sda, size: 1024M, wipe: superblock, number: 2, preserve: false, type: partition, id: partition-1}
    - {device: disk-sda, size: -1 , wipe: superblock, number: 3, preserve: false, type: partition, id: partition-2}
    - {fstype: fat32, volume: partition-0, preserve: false, type: format, id: format-0}
    - {fstype: ext4, volume: partition-1, preserve: false, type: format, id: format-1}
    - {fstype: ext4, volume: partition-2, preserve: false, type: format, id: format-2}
    - {device: format-0, path: /boot/efi, type: mount, id: mount-0}
    - {device: format-1, path: /boot, type: mount, id: mount-1}
    - {device: format-2, path: /, type: mount, id: mount-2}
  # 配置账号信息
  identity:
    hostname: $HOSTNAME
    username: $USERNAME
    password: $ENPASSWORD 
  # ssg 配置
  ssh:
    allow-pw: true
    install-server: true
  # 软件安装
  packages:
    - vim
    - git
  late-commands:
    - curtin in-target --target=/target -- echo "vmd" >>  /etc/initramfs-tools/modules
    - curtin in-target --target=/target -- echo "nvme" >>  /etc/initramfs-tools/modules
    - curtin in-target --target=/target -- sudo update-initramfs -u
    - curtin in-target --target=/target -- sudo bash /cdrom/scripts/network_driver.sh
    - curtin in-target --target=/target -- sudo bash /cdrom/scripts/gpu_driver.sh
    - curtin in-target --target=/target -- sudo wget -r -np -nH http://$SERVER_IP/configs/ -P /tmp
    - curtin in-target --target=/target -- sudo wget -r -np -nH http://$SERVER_IP/scripts/ -P /tmp
    - curtin in-target --target=/target -- sudo cat /tmp/configs/sn_ip.txt
    - curtin in-target --target=/target -- sudo cat /tmp/configs/chrony.conf
    - curtin in-target --target=/target -- sudo bash /tmp/scripts/setup_boot.sh
    - curtin in-target --target=/target -- sudo bash /tmp/scripts/setup_chrony.sh
EOF

sudo touch /var/www/html/autoinstall/meta-data

echo "查看autoinstall目录"
cd /var/www/html/
ls -R autoinstall iso

echo "将UEFI引导文件、内核、镜像放到tftp工作目录下"
# sudo mount -o loop,ro /var/www/html/"$ISO_FILENAME" /mnt/ubuntu-iso/
sudo cp /mnt/ubuntu-iso/casper/{vmlinuz,initrd} /tftpboot/
ls /tftpboot/

echo "获取引导文件"
# sudo apt download shim-signed
# sudo dpkg -x shim-signed_*.deb shim
# cp shim/usr/lib/shim/shimx64.efi.signed.latest /tftpboot/bootx64.efi
# ls /tftpboot/

sudo cp /etc/resolv.conf /etc/resolv.conf.bak

echo "nameserver 8.8.8.8" | sudo tee -a /etc/resolv.conf

echo "nameserver 114.114.114.114" | sudo tee -a /etc/resolv.conf

cd /root/

sudo apt download shim-signed
dpkg-deb --fsys-tarfile shim-signed*deb | tar x ./usr/lib/shim/shimx64.efi.signed.latest -O | sudo tee /tftpboot/bootx64.efi >/dev/null

sudo apt download grub-efi-amd64-signed
dpkg-deb --fsys-tarfile grub-efi-amd64-signed*deb | tar x ./usr/lib/grub/x86_64-efi-signed/grubnetx64.efi.signed -O | sudo tee /tftpboot/grubx64.efi >/dev/null

sudo apt download grub-common
dpkg-deb --fsys-tarfile grub-common*deb | tar x ./usr/share/grub/unicode.pf2 -O | sudo tee /tftpboot/unicode.pf2 >/dev/null




ls /tftpboot/


sudo mkdir -p /tftpboot/grub/

sudo cp -r /mnt/ubuntu-iso/boot/grub/x86_64-efi/ /tftpboot/grub/


sudo cp -r /mnt/ubuntu-iso/boot/grub/grub.cfg /tftpboot/grub/grub.cfg.bak




sudo tee /tftpboot/grub/grub.cfg > /dev/null << EOF
set default="0"
set timeout=3

if loadfont unicode ; then
   set gfxmode=auto
   set locale_dir=\$prefix/locale
   set lang=en_US
fi
terminal_output gfxterm

set menu_color_normal=white/black
set menu_color_highlight=black/light-gray
if background_color 44,0,30; then
   clear
fi

function gfxmode {
   set gfxpayload="\${1}"
   if [ "\${1}" = "keep" ]; then
      set vt_handoff=vt.handoff=7
   else
      set vt_handoff=
   fi
}

set linux_gfx_mode=keep

export linux_gfx_mode

menuentry 'Ubuntu 22.04' {
   gfxmode \$linux_gfx_mode
   linux /vmlinuz \$vt_handoff quiet splash root=/dev/ram0  ip=dhcp ramdisk_size=3600000 url=http://$SERVER_IP/iso/new-ubuntu.iso autoinstall ds=nocloud-net\;s=http://$SERVER_IP/autoinstall/ cloud-config-url=/dev/null ---
   initrd /initrd
}
EOF

sudo chmod 755 /tftpboot -R


# 卸载ISO
sudo umount /mnt/ubuntu-iso
echo "ISO已卸载"




# 验证文件是否能够正常访问
echo "验证ISO和user-data可访问性..."
# 先等待Nginx配置生效（可选，防止网络延迟）
sleep 2
curl -s -I "http://${SERVER_IP}/iso/${ISO_FILENAME}"
curl -s -I "http://${SERVER_IP}/autoinstall/user-data"


# 设置权限
sudo chmod -R 755 /var/www/html/
# sudo chmod 644 /var/www/html/ubuntu/preseed.cfg
sudo chown -R www-data:www-data /var/www/html/  # 确保Nginx用户拥有目录权限

# 7. 配置并启动服务
# echo "[7/8] 配置并启动服务..."

# 停止可能冲突的服务
sudo systemctl stop systemd-resolved 2>/dev/null || true

# 配置Nginx（开启目录索引+修复权限）
echo "配置Nginx（开启目录索引+修复权限）..."
# 备份原有Nginx默认配置
if [ -f /etc/nginx/sites-available/default ]; then
    sudo cp /etc/nginx/sites-available/default /etc/nginx/sites-available/default.pxe.bak
    echo "已备份原有Nginx配置：/etc/nginx/sites-available/default.pxe.bak"
fi

# 重新生成Nginx默认配置（确保包含autoindex on）
sudo tee /etc/nginx/sites-available/default > /dev/null << EOF
##
# You should look at the following URL's in order to grasp a solid understanding
# of Nginx configuration files in order to fully unleash the power of Nginx.
# https://www.nginx.com/resources/wiki/start/
# https://www.nginx.com/resources/wiki/start/topics/tutorials/config_pitfalls/
# https://wiki.debian.org/Nginx/DirectoryStructure
#
# In most cases, administrators will remove this file from sites-enabled/ and
# leave it as reference inside sites-available where it will continue to be
# updated by the nginx packaging team.
#
# This file will automatically load configuration files provided by other
# applications, such as Drupal or Wordpress. These applications will be made
# available underneath a path with that package name, such as /drupal8.
#

# Default server configuration
#
server {
    listen 80 default_server;
    listen [::]:80 default_server;

    # SSL configuration
    #
    # listen 443 ssl default_server;
    # listen [::]:443 ssl default_server;
    #
    # Note: You should disable gzip for SSL traffic.
    # See: https://bugs.debian.org/773332
    #
    # Read up on ssl_ciphers to ensure a secure configuration.
    # See: https://bugs.debian.org/765782
    #
    # Self signed certs generated by the ssl-cert package
    # Don't use them in a production server!
    #
    # include snippets/snakeoil.conf;

    root /var/www/html;

    # Add index.php to the list if you are using PHP
    index index.html index.htm index.nginx-debian.html;

    server_name _;

    # 关键：开启目录索引（解决403 Forbidden）
    autoindex on;
    # 可选：显示文件大小/修改时间
    autoindex_exact_size on;
    autoindex_localtime on;
    allow all;

    location / {
        # First attempt to serve request as file, then
        # as directory, then fall back to displaying a 404.
        try_files \$uri \$uri/ =404;
    }

    # 优化大文件下载（ISO文件）
    location ~* \.iso$ {
        sendfile on;
        tcp_nopush on;
        tcp_nodelay on;
        keepalive_timeout 65;
        proxy_buffering off;
        client_max_body_size 0;
    }

    # pass PHP scripts to FastCGI server
    #
    #location ~ \.php$ {
    #    include snippets/fastcgi-php.conf;
    #
    #    # With php-fpm (or other unix sockets):
    #    fastcgi_pass unix:/run/php/php7.4-fpm.sock;
    #    # With php-cgi (or other tcp sockets):
    #    fastcgi_pass 127.0.0.1:9000;
    #}

    # deny access to .htaccess files, if Apache's document root
    # concurs with nginx's one
    #
    #location ~ /\.ht {
    #    deny all;
    #}
}

# Virtual Host configuration for example.com
#
# You can move that to a different file under sites-available/ and symlink that
# to sites-enabled/ to enable it.
#
#server {
#    listen 80;
#    listen [::]:80;
#
#    server_name example.com;
#
#    root /var/www/example.com;
#    index index.html;
#
#    location / {
#        try_files \$uri \$uri/ =404;
#    }
#}
EOF

# 测试Nginx配置语法
echo "验证Nginx配置语法..."
if sudo nginx -t; then
    echo "✅ Nginx配置语法正确"
else
    echo "❌ Nginx配置语法错误，请检查！"
    exit 1
fi

# 重启服务
sudo systemctl restart dnsmasq
sudo systemctl restart nginx

# 启用开机自启（可选，注释掉可取消）
#sudo systemctl enable dnsmasq nginx

# 8. 验证服务与文件
echo "[8/8] 验证服务与文件可访问性..."
echo "=== 服务状态 ==="
sudo systemctl status dnsmasq --no-pager -l | head -20
echo ""
sudo systemctl status nginx --no-pager -l | head -20

echo "=== 文件可访问性测试 ==="

# 测试ISO文件访问
if curl -s -I "http://${SERVER_IP}/iso/${ISO_FILENAME}" | grep -q "200"; then
    echo "✅ ISO文件可正常访问"
else
    echo "❌ ISO文件访问失败"
    echo "🔍 排查建议：检查ISO文件路径 /var/www/html/iso/${ISO_FILENAME} 是否存在，权限是否为755"
fi

# # 测试TFTP文件
# if [ -f /tftpboot/pxelinux.0 ] && [ -f /tftpboot/vmlinuz ]; then
#     echo "✅ TFTP核心文件就绪"
# else
#     echo "❌ TFTP核心文件缺失"
#     echo "🔍 排查建议：检查 /tftpboot/ 目录下是否有 pxelinux.0 和 vmlinuz 文件"
# fi

# 显示配置摘要
echo ""
echo "=== 部署完成！ ==="
echo "📌 服务器配置摘要："
echo "  服务器IP: ${SERVER_IP}"
echo "  子网掩码: /${SUBNET_BITS}"
echo "  DHCP范围: ${NETWORK}.100 - ${NETWORK}.200"
echo "  ISO文件访问地址: http://${SERVER_IP}/iso/${ISO_FILENAME}"
echo "  autoinstall配置: http://${SERVER_IP}/autoinstall/user-data"
echo ""
echo "🎯 使用方法："
echo "  1. 目标机器设置为网络启动（PXE）"
echo "  2. PXE菜单将在5秒后自动执行Autoinstall Ubuntu（无需手动选择）"
echo "  3. 系统将自动完成安装（约15-20分钟）"
echo ""
echo "🔧 默认账户："
echo "  root密码: ubuntu"
echo "  用户账户: ${USERNAME}（密码为你传入的加密密码对应的明文）"
echo ""
echo "📁 备份文件位置："
echo "  网络配置: /etc/netplan/00-pxe-config.yaml.bak"
echo "  dnsmasq配置: /etc/dnsmasq.conf.bak"
echo "  dnsmasq日志: /var/log/dnsmasq.log"
echo "  Nginx配置: /etc/nginx/sites-available/default.pxe.bak"
echo ""
echo "⚠️  注意：请确保服务器防火墙允许DHCP(67)、TFTP(69)、HTTP(80)端口"
