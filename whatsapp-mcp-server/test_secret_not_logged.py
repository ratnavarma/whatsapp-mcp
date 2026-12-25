"""Test for patch 05-secret-not-in-logs.patch (finding F3).

Starts the real MCP server the way the container does (Streamable HTTP, secret
in the path), sends one ordinary MCP request to the secret address and one to a
wrong address, and checks that:
  * the secret address answers and a wrong address gets a plain 404,
  * the 404 answer does not reveal the secret,
  * the server's own log output does not contain the secret.

Uses only made-up values and the Python standard library (unittest).
"""
import json
import os
import secrets
import signal
import socket
import subprocess
import sys
import tempfile
import time
import unittest
import urllib.error
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def post(url, body, headers=None):
    req = urllib.request.Request(url, data=json.dumps(body).encode(), method="POST", headers={
        "Content-Type": "application/json",
        "Accept": "application/json, text/event-stream",
        **(headers or {}),
    })
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, r.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


INIT = {"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {
    "protocolVersion": "2025-06-18", "capabilities": {},
    "clientInfo": {"name": "made-up-test-client", "version": "0"}}}


class SecretNotLoggedTest(unittest.TestCase):
    def test_secret_absent_from_logs_and_errors(self):
        secret = "madeup" + secrets.token_hex(16)
        port = free_port()
        env = dict(os.environ, MCP_TRANSPORT="http", MCP_PATH_SECRET=secret,
                   MCP_HOST="127.0.0.1", PORT=str(port), PYTHONUNBUFFERED="1")
        log = tempfile.TemporaryFile()
        proc = subprocess.Popen([sys.executable, "main.py"], cwd=HERE, env=env,
                                stdout=log, stderr=subprocess.STDOUT)
        try:
            for _ in range(200):
                try:
                    socket.create_connection(("127.0.0.1", port), timeout=0.2).close()
                    break
                except OSError:
                    time.sleep(0.05)
            base = f"http://127.0.0.1:{port}"
            code, body = post(f"{base}/{secret}/mcp", INIT)
            self.assertEqual(code, 200, body)
            self.assertIn("serverInfo", body)

            code, body = post(f"{base}/not-the-secret/mcp", INIT)
            self.assertEqual(code, 404)
            self.assertNotIn(secret, body)
        finally:
            proc.send_signal(signal.SIGINT)
            try:
                proc.wait(timeout=10)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
        log.seek(0)
        output = log.read().decode(errors="replace")
        log.close()
        # The server does log requests; otherwise this test would prove nothing.
        self.assertIn('"POST ', output, "no access log line was written")
        self.assertNotIn(secret, output, "the path secret appears in the server log")


if __name__ == "__main__":
    unittest.main()
