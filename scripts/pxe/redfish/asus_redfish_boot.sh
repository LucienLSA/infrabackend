#!/bin/bash

# 华硕 BMC Redfish 启动脚本
# 用法: ./asus_redfish_boot.sh <server_ip> <boot_next> <auth_user> <auth_pass> <reset_type>

SERVER_IP=$1
BOOT_NEXT=$2
AUTH_USER=$3
AUTH_PASS=$4
RESET_TYPE=${5:-"ForceRestart"}

# 生成 Base64 认证信息
AUTH=$(echo -n "$AUTH_USER:$AUTH_PASS" | base64)

echo "=== 华硕 BMC Redfish 启动配置 ==="
echo "服务器 IP: $SERVER_IP"
echo "启动项: $BOOT_NEXT"
echo "认证用户: $AUTH_USER"
echo "重置类型: $RESET_TYPE"

# 步骤1: 配置启动选项
echo -e "\n步骤1: 配置启动选项"
curl --location --request PATCH "https://$SERVER_IP/redfish/v1/Systems/Self/SD" \
--header 'If-None-Match: "*"' \
--header 'Content-Type: application/json' \
--header "Authorization: Basic $AUTH" \
--data-raw "{
  \"Boot\":{
       \"BootNext\": \"$BOOT_NEXT\",
       \"BootSourceOverrideMode\" : \"UEFI\",
       \"BootSourceOverrideTarget\" : \"UefiBootNext\",
       \"BootSourceOverrideEnabled\" : \"Once\",
       \"UefiTargetBootSourceOverride\" : \"$BOOT_NEXT\"
  }
}"

sleep 3

# 步骤2: 执行系统重置
echo -e "\n步骤2: 执行系统重置"
curl --location --request POST "https://$SERVER_IP/redfish/v1/Systems/Self/Actions/ComputerSystem.Reset" \
--header 'If-None-Match: "*"' \
--header 'Content-Type: application/json' \
--header "Authorization: Basic $AUTH" \
--data-raw "{
  \"ResetType\": \"$RESET_TYPE\"
}"

echo -e "\n=== 操作完成 ==="