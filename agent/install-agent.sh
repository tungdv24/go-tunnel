#!/bin/bash
set -e

SERVER_IP=$1
SERVER_PORT=$2

if [[ -z "$SERVER_IP" || -z "$SERVER_PORT" ]]; then
  echo "Usage: sudo ./install-agent.sh <SERVER_IP> <SERVER_PORT>"
  exit 1
fi

echo "[1/3] Building agent..."
cd "$(dirname "$0")"
go build -o /usr/local/bin/agent agent.go

echo "[2/3] Installing systemd service..."
cat <<EOF > /etc/systemd/system/agent.service
[Unit]
Description=Reverse Tunnel Agent
After=network.target

[Service]
ExecStart=/usr/local/bin/agent --server-ip $SERVER_IP --server-port $SERVER_PORT
Restart=always
RestartSec=5
User=root

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reexec
systemctl daemon-reload
systemctl enable agent
systemctl restart agent
echo "✅ Agent installed and started."
