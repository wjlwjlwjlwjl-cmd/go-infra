#!/bin/fish

set -Ux OSS_ACCESS_KEY_ID YOUR_ACCESS_KEY_ID
set -Ux OSS_ACCESS_KEY_SECRET YOUR_ACCESS_KEY_SECRET

set -Ux DOCKER_HOST unix:///var/run/docker.sock

set -Ux SMTP_ACCOUNT YOUR_SMTP_ACCOUNT
set -Ux SMTP_PASSWORD YOUR_SMTP_PASSWORD

if not type -q protoc
    sudo apt update
    sudo apt install -y protobuf-compiler
end

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

set -l go_bin (go env GOPATH)/bin
if test -d $go_bin
    if not contains $go_bin $PATH
        set -gx PATH $go_bin $PATH
    end
end

# 4. 验证
protoc --version
protoc-gen-go --version
protoc-gen-go-grpc --version
