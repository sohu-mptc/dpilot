#!/usr/bin/env python3
"""
Simple SPA Web Server for DPilot
Supports history API fallback for React Router
This is a standalone server that doesn't require any dependencies
"""
import os
import sys
from http.server import HTTPServer, BaseHTTPRequestHandler
from urllib.parse import urljoin
import urllib.request
import urllib.error

API_PROXY_TARGET = os.environ.get('API_PROXY_TARGET', 'http://127.0.0.1:10030').rstrip('/')
WEB_DIST = None


def find_web_dist():
    """Find the web/dist directory in common locations"""
    script_dir = os.path.dirname(os.path.abspath(__file__))
    possible_paths = [
        os.path.join(script_dir, '..', 'web', 'dist'),
        os.path.join(script_dir, 'web', 'dist'),
        os.path.join(os.getcwd(), 'web', 'dist'),
    ]
    for path in possible_paths:
        if os.path.exists(path):
            return os.path.abspath(path)
    print(f"Error: Could not find web/dist directory in any of:", file=sys.stderr)
    for path in possible_paths:
        print(f"  - {os.path.abspath(path)}", file=sys.stderr)
    return None


class ProxyHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_request('GET')
        else:
            self.serve_static()

    def do_POST(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_request('POST')
        else:
            self.send_error(404)

    def do_PUT(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_request('PUT')
        else:
            self.send_error(404)

    def do_DELETE(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_request('DELETE')
        else:
            self.send_error(404)

    def do_PATCH(self):
        if self.path.startswith('/v1/api/'):
            self.proxy_request('PATCH')
        else:
            self.send_error(404)

    def do_OPTIONS(self):
        self.send_response(200)
        self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, PATCH, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type, Authorization, X-Current-Team, Accept-Language')
        self.end_headers()

    def serve_static(self):
        path = self.path
        if path == '/' or path == '':
            path = '/index.html'

        file_path = os.path.join(WEB_DIST, path.lstrip('/'))
        if not os.path.exists(file_path) or os.path.isdir(file_path):
            file_path = os.path.join(WEB_DIST, 'index.html')

        if os.path.exists(file_path):
            content_type = 'application/octet-stream'
            if file_path.endswith('.html'):
                content_type = 'text/html'
            elif file_path.endswith('.css'):
                content_type = 'text/css'
            elif file_path.endswith('.js'):
                content_type = 'application/javascript'
            elif file_path.endswith('.json'):
                content_type = 'application/json'
            elif file_path.endswith('.png'):
                content_type = 'image/png'
            elif file_path.endswith('.jpg') or file_path.endswith('.jpeg'):
                content_type = 'image/jpeg'
            elif file_path.endswith('.gif'):
                content_type = 'image/gif'
            elif file_path.endswith('.svg'):
                content_type = 'image/svg+xml'
            elif file_path.endswith('.ico'):
                content_type = 'image/x-icon'

            with open(file_path, 'rb') as f:
                content = f.read()

            self.send_response(200)
            self.send_header('Content-Type', content_type)
            self.send_header('Content-Length', str(len(content)))
            self.end_headers()
            self.wfile.write(content)
        else:
            self.send_error(404)

    def proxy_request(self, method):
        try:
            url = urljoin(API_PROXY_TARGET + '/', self.path.lstrip('/'))

            # Read request body
            content_length = int(self.headers.get('Content-Length', 0))
            request_body = self.rfile.read(content_length) if content_length > 0 else b''

            # Build headers
            headers = {}
            for key, value in self.headers.items():
                key_lower = key.lower()
                if key_lower in ['host', 'connection', 'keep-alive']:
                    continue
                headers[key] = value

            # Make request
            req = urllib.request.Request(url, data=request_body, headers=headers, method=method)

            try:
                with urllib.request.urlopen(req, timeout=30) as resp:
                    self.send_response(resp.status)

                    # Send response headers
                    for key, value in resp.getheaders():
                        key_lower = key.lower()
                        if key_lower in ['transfer-encoding', 'connection', 'keep-alive']:
                            continue
                        self.send_header(key, value)

                    response_body = resp.read()
                    self.send_header('Content-Length', str(len(response_body)))
                    self.end_headers()
                    self.wfile.write(response_body)

            except urllib.error.HTTPError as e:
                self.send_response(e.code)
                for key, value in e.headers.items():
                    key_lower = key.lower()
                    if key_lower in ['transfer-encoding', 'connection', 'keep-alive']:
                        continue
                    self.send_header(key, value)
                response_body = e.read()
                self.send_header('Content-Length', str(len(response_body)))
                self.end_headers()
                self.wfile.write(response_body)

        except Exception as e:
            print(f"Proxy error: {e}")
            import traceback
            traceback.print_exc()
            self.send_error(502, f"Proxy error: {e}")

    def log_message(self, format, *args):
        pass


def is_port_in_use(port):
    import socket
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        return s.connect_ex(('localhost', port)) == 0


def main():
    port = int(sys.argv[1]) if len(sys.argv) > 1 else 3000

    global WEB_DIST
    WEB_DIST = find_web_dist()
    if not WEB_DIST:
        sys.exit(1)

    if is_port_in_use(port):
        print(f"Error: Port {port} is already in use", file=sys.stderr)
        sys.exit(1)

    print(f"Starting DPilot Web Server on http://0.0.0.0:{port}")
    print(f"Serving files from: {WEB_DIST}")
    print(f"Proxying API requests to: {API_PROXY_TARGET}")
    print("(Press Ctrl+C to stop)")

    server = HTTPServer(('0.0.0.0', port), ProxyHandler)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        print("\nServer stopped.")
        server.server_close()


if __name__ == '__main__':
    main()
