#!/usr/bin/env bash

set -e

PROJECT_NAME="pcap-api"

echo "Creating GoFiber REST API structure: $PROJECT_NAME"

mkdir -p $PROJECT_NAME/{cmd/api,internal/{app,handlers,services,capture,models,config},pkg/utils}

touch \
  $PROJECT_NAME/cmd/api/main.go \
  $PROJECT_NAME/internal/app/server.go \
  $PROJECT_NAME/internal/handlers/device_handler.go \
  $PROJECT_NAME/internal/services/device_service.go \
  $PROJECT_NAME/internal/services/capture_service.go \
  $PROJECT_NAME/internal/capture/pcap.go \
  $PROJECT_NAME/internal/models/device.go \
  $PROJECT_NAME/internal/config/config.go \
  $PROJECT_NAME/pkg/utils/logger.go \
  $PROJECT_NAME/README.md

echo "Initializing go module..."

cd $PROJECT_NAME
go mod init github.com/yourusername/pcap-api

echo "Done ✅"
