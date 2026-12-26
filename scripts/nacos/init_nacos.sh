#!/bin/bash

read -p "请输入 nacos ip:port (默认 127.0.0.1:8848): " addr
if [ -z "$addr" ]; then
  addr="127.0.0.1:8848"
fi

NS_ID="test_namespace"
NS_NAME="test_namespace"
USER="nacos"
PASS="nacos"

# 登录：2.4.3 用 v1/auth/login
raw=$(curl -s -X POST "http://${addr}/nacos/v1/auth/login" \
  -H "Content-Type:application/x-www-form-urlencoded" \
  -d "username=${USER}&password=${PASS}")
echo "登录返回：$raw"

token=$(echo "$raw" | jq -r '.accessToken')
if [ -z "$token" ] || [ "$token" = "null" ]; then
  echo "登录失败"
  exit 1
fi
echo "拿到 token: $token"

# 创建命名空间 v2 接口
res=$(curl -s -X POST "http://${addr}/nacos/v2/console/namespace" \
  -H "Content-Type:application/x-www-form-urlencoded" \
  -d "accessToken=${token}" \
  -d "namespaceId=${NS_ID}" \
  -d "namespaceName=${NS_NAME}" \
  -d "namespaceDesc=test namespace")

echo "创建命名空间结果：$res"

