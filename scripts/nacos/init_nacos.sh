#!/bin/bash

read -p "请输入 nacos ip:port (默认 127.0.0.1:8848): " addr
if [ -z "$addr" ]; then
  addr="127.0.0.1:8848"
fi

NS_ID="test_namespace"
NS_NAME="test_namespace"
USER="nacos"
PASS="nacos"

# 登录拿 token
token=$(curl -s -X POST "http://${addr}/nacos/v2/auth/login" \
  -H "Content-Type:application/x-www-form-urlencoded" \
  -d "username=${USER}&password=${PASS}" | jq -r '.accessToken')

if [ -z "$token" ] || [ "$token" = "null" ]; then
  echo "登录失败，检查账号密码和 nacos 版本"
  exit 1
fi

# 创建命名空间
res=$(curl -s -X POST "http://${addr}/nacos/v2/console/namespace" \
  -H "Content-Type:application/x-www-form-urlencoded" \
  -d "accessToken=${token}" \
  -d "namespaceId=${NS_ID}" \
  -d "namespaceName=${NS_NAME}" \
  -d "namespaceDesc=test namespace")

echo "结果：$res"
