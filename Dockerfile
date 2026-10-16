# Runs the WhatsApp bridge and the MCP server (Streamable HTTP) in one container.
# Mount a persistent volume at /app/whatsapp-bridge/store for the session and message database.

FROM golang:1.26-bookworm AS bridge
WORKDIR /src
COPY whatsapp-bridge/go.mod whatsapp-bridge/go.sum ./
RUN go mod download
COPY whatsapp-bridge/ ./
RUN CGO_ENABLED=1 go build -o /out/whatsapp-bridge .

FROM python:3.11-slim-bookworm
COPY --from=ghcr.io/astral-sh/uv:0.8.22 /uv /usr/local/bin/uv
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates ffmpeg \
 && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY whatsapp-mcp-server/pyproject.toml whatsapp-mcp-server/uv.lock whatsapp-mcp-server/
RUN cd whatsapp-mcp-server && uv sync --frozen --no-dev
COPY whatsapp-mcp-server/ whatsapp-mcp-server/
COPY --from=bridge /out/whatsapp-bridge whatsapp-bridge/whatsapp-bridge
COPY start.sh ./
RUN mkdir -p whatsapp-bridge/store && chmod +x start.sh

ENV MCP_TRANSPORT=http MCP_HOST=0.0.0.0 PYTHONUNBUFFERED=1
CMD ["./start.sh"]
