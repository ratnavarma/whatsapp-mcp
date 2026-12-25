"""Second test for patch 05-secret-not-in-logs.patch (finding F3), added in the fix round.

uvicorn does not log the raw request path: it logs urllib.parse.quote(path)
(uvicorn/protocols/utils.py, get_path_with_query_string). A secret that holds
characters such as "+", "=", "/" or "%" (for example a base64 value from
`openssl rand -base64 32`) therefore reaches the log in percent-encoded form,
which anyone can decode. This test starts the real MCP server the way the
container does, with made-up secrets of that kind, and checks that neither the
raw nor any percent-encoded form of the secret is written to the log, while the
secret address still answers.

Uses only made-up values and the Python standard library (unittest).
"""
import os
import secrets
import signal
import socket
import subprocess
import sys
import tempfile
import time
import unittest
from urllib.parse import quote

from test_secret_not_logged import HERE, INIT, free_port, post


def made_up_secrets():
    h = secrets.token_hex(8)
    return [
        f"madeup+{h}=",            # "+" and "=" as in base64
        f"madeup+{h}/{h}==",       # base64 alphabet incl. "/"
        f"madeup%{h}~x",           # a literal "%" in the secret
    ]


def forms(secret):
    return {secret, quote(secret), quote(secret, safe="")}


class SecretNotLoggedEncodedTest(unittest.TestCase):
    def test_encoded_secret_absent_from_logs(self):
        for secret in made_up_secrets():
            with self.subTest(kind=secret[:8]):
                output = self.run_server_once(secret)
                self.assertIn('"POST ', output, "no access log line was written")
                for form in forms(secret):
                    self.assertNotIn(form, output, "a form of the path secret appears in the server log")
                self.assertIn("<secret>", output, "the access log line does not show the placeholder")

    def run_server_once(self, secret):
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
            # The client sends the secret percent-encoded where needed; the server
            # decodes it back to the secret before routing.
            code, body = post(f"{base}/{quote(secret)}/mcp", INIT)
            self.assertEqual(code, 200, body)
            self.assertIn("serverInfo", body)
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
        return output


if __name__ == "__main__":
    unittest.main()
