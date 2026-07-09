#!/usr/bin/env python3
import http.server
import urllib.request
import urllib.parse
import json
import os

CHIRPSTACK_REST = "http://localhost:8090"
DEV_EUI = "8b1dd6bad39496fc"
JWT_PATH = os.path.join(os.path.dirname(os.path.abspath(__file__)), "apikey.txt")

with open(JWT_PATH) as f:
    JWT = f.read().strip()


class Handler(http.server.BaseHTTPRequestHandler):
    def log_message(self, fmt, *args):
        pass

    def _proxy(self, path):
        url = f"{CHIRPSTACK_REST}{path}"
        req = urllib.request.Request(url, headers={"Grpc-Metadata-Authorization": f"Bearer {JWT}"})
        try:
            with urllib.request.urlopen(req, timeout=5) as resp:
                data = resp.read()
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(data)
        except Exception as e:
            self.send_response(502)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(json.dumps({"error": str(e)}).encode())

    def do_GET(self):
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path == "/api/metrics":
            qs = parsed.query
            self._proxy(f"/api/devices/{DEV_EUI}/metrics?{qs}")
        elif parsed.path == "/api/link-metrics":
            qs = parsed.query
            self._proxy(f"/api/devices/{DEV_EUI}/link-metrics?{qs}")
        elif parsed.path == "/" or parsed.path == "/index.html":
            self.send_response(200)
            self.send_header("Content-Type", "text/html")
            self.end_headers()
            with open(os.path.join(os.path.dirname(__file__), "index.html"), "rb") as f:
                self.wfile.write(f.read())
        else:
            self.send_response(404)
            self.end_headers()


if __name__ == "__main__":
    server = http.server.HTTPServer(("0.0.0.0", 8500), Handler)
    print("dashboard rodando em http://localhost:8500")
    server.serve_forever()
