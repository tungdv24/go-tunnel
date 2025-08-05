#!/bin/bash
set -e

echo "[1/3] Building server..."
cd "$(dirname "$0")"
go build -o /usr/local/bin/server server.go

echo "[2/3] Installing systemd service..."
cp server.service /etc/systemd/system/server.service

systemctl daemon-reexec
systemctl daemon-reload
systemctl enable server
systemctl restart server

echo "✅ Server installed and running. Check port with:"
echo "journalctl -u server -n 20 -f"
