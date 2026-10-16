#!/bin/bash
# Starts the bridge and the MCP server; if either exits, the container exits so the host restarts it.
set -u
: "${MCP_PATH_SECRET:?MCP_PATH_SECRET must be set}"

cd /app/whatsapp-bridge && ./whatsapp-bridge &
cd /app/whatsapp-mcp-server && .venv/bin/python main.py &

wait -n
echo "A process exited; stopping container so it restarts."
exit 1
