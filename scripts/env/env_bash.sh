#!/bin/bash

echo "export OSS_ACCESS_KEY_ID='YOUR_ACCESS_KEY_ID'" >> ~/.bashrc
echo "export OSS_ACCESS_KEY_SECRET='YOUR_ACCESS_KEY_SECRET'" >> ~/.bashrc
echo "export DOCKER_HOST='unix:///var/run/docker.sock'" >> ~/.bashrc
echo "export SMTP_ACCOUNT='YOUR_SMTP_ACCOUNT'" >> ~/.bashrc
echo "export SMTP_PASSWORD='YOUR_SMTP_PASSWORD'" >> ~/.bashrc

sudo apt update
sudo apt install -y protobuf-compiler

go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

export PATH="$PATH:$(go env GOPATH)/bin"

protoc --version
protoc-gen-go --version
protoc-gen-go-grpc --version

source ~/.bashrc
