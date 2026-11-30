#!/usr/bin/env python3
"""Authenticated local Ollama bridge for the FreeCode Android client.

Run this beside Ollama, then expose port 8765 with a Cloudflare Quick Tunnel.
The tunnel URL and bearer token are entered in FreeCode > CFG.
"""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.request import Request, urlopen
from urllib.error import HTTPError, URLError
import hmac
import json
import os
import secrets
import sys

HOST = "127.0.0.1"
PORT = int(os.environ.get("FREECODE_PORT", "8765"))
OLLAMA_URL = os.environ.get("OLLAMA_URL", "http://127.0.0.1:11434").rstrip("/")
OLLAMA_MODEL = os.environ.get("OLLAMA_MODEL", "")
TOKEN = os.environ.get("FREECODE_API_TOKEN") or secrets.token_urlsafe(32)

class Handler(BaseHTTPRequestHandler):
    server_version = "FreeCodeBridge/1.0"
    def log_message(self, fmt, *args):
        print("[bridge] " + (fmt % args), flush=True)

    def send_json(self, code, data):
        raw = json.dumps(data).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def authorized(self):
        supplied = self.headers.get("Authorization", "")
        expected = "Bearer " + TOKEN
        return hmac.compare_digest(supplied.encode(), expected.encode())

    def do_GET(self):
        if self.path != "/health":
            return self.send_json(404, {"error": "not found"})
        if not self.authorized():
            return self.send_json(401, {"error": "unauthorized"})
        try:
            req = Request(OLLAMA_URL + "/api/tags", headers={"Accept": "application/json"})
            with urlopen(req, timeout=5) as response:
                response.read()
            self.send_json(200, {"ok": True, "service": "FreeCode bridge"})
        except Exception as exc:
            self.send_json(503, {"ok": False, "error": "Local model service is unavailable", "detail": str(exc)})

    def do_POST(self):
        if self.path != "/api/chat":
            return self.send_json(404, {"error": "not found"})
        if not self.authorized():
            return self.send_json(401, {"error": "unauthorized"})
        try:
            length = int(self.headers.get("Content-Length", "0"))
            if length <= 0 or length > 12 * 1024 * 1024:
                return self.send_json(413, {"error": "request must be between 1 byte and 12 MB"})
            payload = json.loads(self.rfile.read(length))
            if not isinstance(payload.get("messages"), list):
                return self.send_json(400, {"error": "messages must be an array"})
            if OLLAMA_MODEL:
                payload["model"] = OLLAMA_MODEL
            elif payload.get("model") == "freecode":
                return self.send_json(503, {"error": "Set OLLAMA_MODEL to an installed model before starting the bridge"})
            payload["stream"] = False
            data = json.dumps(payload).encode()
            req = Request(OLLAMA_URL + "/api/chat", data=data, headers={"Content-Type": "application/json"})
            with urlopen(req, timeout=180) as response:
                result = response.read()
            self.send_response(200)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(result)))
            self.end_headers()
            self.wfile.write(result)
        except HTTPError as exc:
            detail = exc.read(2048).decode("utf-8", "replace")
            self.send_json(502, {"error": "Local model request failed", "detail": detail})
        except (URLError, TimeoutError, ConnectionError) as exc:
            self.send_json(503, {"error": "Cannot reach local Ollama. Start it with 'ollama serve'.", "detail": str(exc)})
        except Exception as exc:
            self.send_json(400, {"error": "Invalid request", "detail": str(exc)})

def discover_model():
    global OLLAMA_MODEL
    if OLLAMA_MODEL:
        return
    req = Request(OLLAMA_URL + "/api/tags", headers={"Accept": "application/json"})
    with urlopen(req, timeout=5) as response:
        data = json.loads(response.read())
    models = data.get("models", [])
    if not models:
        raise RuntimeError("No Ollama models are installed. Install one with ollama pull.")
    OLLAMA_MODEL = models[0].get("name") or models[0].get("model") or ""
    if not OLLAMA_MODEL:
        raise RuntimeError("Could not determine the installed Ollama model")

if __name__ == "__main__":
    try:
        discover_model()
    except Exception as exc:
        print("[bridge] " + str(exc), file=sys.stderr)
        print("[bridge] Start Ollama and install a model, then retry.", file=sys.stderr)
        raise SystemExit(1)
    print("\n  FREECODE / LOCAL BRIDGE")
    print("  -----------------------")
    print("  Endpoint : http://127.0.0.1:%s" % PORT)
    print("  Ollama   : %s" % OLLAMA_URL)
    print("  Model    : %s" % (OLLAMA_MODEL or "(set OLLAMA_MODEL)"))
    print("  TOKEN    : %s" % TOKEN)
    print("\n  Keep this terminal open. In a SECOND terminal run:")
    print("  cloudflared tunnel --url http://127.0.0.1:%s" % PORT)
    print("  Copy the https://...trycloudflare.com URL into FreeCode > CFG.")
    print("  Paste the token above into ACCESS TOKEN.")
    print("  The token protects the public tunnel. Do not share it.\n")
    try:
        ThreadingHTTPServer((HOST, PORT), Handler).serve_forever()
    except KeyboardInterrupt:
        print("\n[bridge] stopped")
