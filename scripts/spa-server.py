#!/usr/bin/env python3
"""
SPA Server for DPilot Frontend (Python Version)
Supports history API fallback for React Router
Usage: python spa-server.py [port]
"""

import os
import sys
from urllib.error import HTTPError, URLError
from urllib.parse import urljoin
from urllib.request import Request, urlopen
from http.server import HTTPServer, SimpleHTTPRequestHandler

API_PROXY_TARGET = os.environ.get('API_PROXY_TARGET', 'http://127.0.0.1:10030').rstrip('/')
HOP_BY_HOP_HEADERS = {
    'connection',
    'keep-alive',
    'proxy-authenticate',
    'proxy-authorization',
    'te',
    'trailers',
    'transfer-encoding',
    'upgrade',
}

class SPAHTTPRequestHandler(SimpleHTTPRequestHandler):
    def __init__(self, *args, **kwargs):
        self.dist_dir = os.path.join(os.path.dirname(__file__), '../web/dist')
        super().__init__(*args, directory=self.dist_dir, **kwargs)

    def proxy_api_request(self):
        upstream_url = urljoin(API_PROXY_TARGET + '/', self.path.lstrip('/'))
        content_length = int(self.headers.get('Content-Length', 0))
        request_body = self.rfile.read(content_length) if content_length > 0 else None

        upstream_headers = {}
        for key, value in self.headers.items():
            key_lower = key.lower()
            if key_lower in HOP_BY_HOP_HEADERS or key_lower == 'host':
                continue
            upstream_headers[key] = value

        upstream_headers['Host'] = API_PROXY_TARGET.replace('http://', '').replace('https://', '')
        upstream_headers['X-Forwarded-For'] = self.client_address[0]
        upstream_headers['X-Forwarded-Proto'] = 'http'

        request = Request(
            upstream_url,
            data=request_body,
            headers=upstream_headers,
            method=self.command,
        )

        try:
            with urlopen(request, timeout=30) as response:
                self.send_response(response.status)
                for key, value in response.getheaders():
                    if key.lower() in HOP_BY_HOP_HEADERS:
                        continue
                    self.send_header(key, value)
                self.end_headers()
                self.wfile.write(response.read())
        except HTTPError as error:
            self.send_response(error.code)
            for key, value in error.headers.items():
                if key.lower() in HOP_BY_HOP_HEADERS:
                    continue
                self.send_header(key, value)
            self.end_headers()
            self.wfile.write(error.read())
        except URLError as error:
            self.send_response(502)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            message = getattr(error, 'reason', error)
            self.wfile.write(f'{{"error":"API proxy failed: {message}"}}'.encode('utf-8'))

    def do_GET(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_api_request()
            return

        # Check if the file exists
        path = self.translate_path(self.path)
        if os.path.exists(path) and not os.path.isdir(path):
            # File exists, serve it normally
            return super().do_GET()
        else:
            # File doesn't exist or is a directory, serve index.html
            # Serve index.html for SPA routing
            index_path = os.path.join(self.dist_dir, 'index.html')
            if os.path.exists(index_path):
                self.send_response(200)
                self.send_header('Content-type', 'text/html')
                self.end_headers()
                with open(index_path, 'rb') as f:
                    self.wfile.write(f.read())
            else:
                self.send_error(404, "index.html not found")

    def do_POST(self):
        self.proxy_api_request()

    def do_PUT(self):
        self.proxy_api_request()

    def do_DELETE(self):
        self.proxy_api_request()

    def do_PATCH(self):
        self.proxy_api_request()

    def do_OPTIONS(self):
        self.proxy_api_request()

    def do_HEAD(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_api_request()
            return
        super().do_HEAD()

def main():
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 3000
    server_address = ('', port)

    print(f"SPA Server running at http://localhost:{port}/")
    print(f"Serving files from: {os.path.abspath(os.path.join(os.path.dirname(__file__), '../web/dist'))}")
    print(f"Proxying API requests to: {API_PROXY_TARGET}")

    httpd = HTTPServer(server_address, SPAHTTPRequestHandler)
    try:
        httpd.serve_forever()
    except KeyboardInterrupt:
        print("\nServer stopped.")
        httpd.shutdown()

if __name__ == '__main__':
    main()
