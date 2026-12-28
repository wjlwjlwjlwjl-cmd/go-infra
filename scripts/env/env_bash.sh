#!/bin/bash

echo "export OSS_ACCESS_KEY_ID='YOUR_ACCESS_KEY_ID'" >> ~/.bashrc
echo "export OSS_ACCESS_KEY_SECRET='YOUR_ACCESS_KEY_SECRET'" >> ~/.bashrc
echo "export DOCKER_HOST='unix:///var/run/docker.sock'" >> ~/.bashrc
echo "export SMTP_ACCOUNT='YOUR_SMTP_ACCOUNT'" >> ~/.bashrc
echo "export SMTP_PASSWORD='YOUR_SMTP_PASSWORD'" >> ~/.bashrc

source ~/.bashrc