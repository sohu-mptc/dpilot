#!/usr/bin/env node
/**
 * SPA Server for DPilot Frontend
 * Supports history API fallback for React Router
 */

const http = require('http');
const https = require('https');
const fs = require('fs');
const path = require('path');
const { URL } = require('url');

const PORT = process.env.PORT || 3000;
const DIST_DIR = path.join(__dirname, '../web/dist');
const API_PROXY_TARGET = (process.env.API_PROXY_TARGET || 'http://127.0.0.1:10030').replace(/\/+$/, '');
const apiProxyURL = new URL(API_PROXY_TARGET);

const MIME_TYPES = {
  '.html': 'text/html',
  '.js': 'text/javascript',
  '.css': 'text/css',
  '.json': 'application/json',
  '.png': 'image/png',
  '.jpg': 'image/jpg',
  '.gif': 'image/gif',
  '.svg': 'image/svg+xml',
  '.ico': 'image/x-icon',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.eot': 'application/vnd.ms-fontobject'
};

function getContentType(filePath) {
  const extname = path.extname(filePath).toLowerCase();
  return MIME_TYPES[extname] || 'application/octet-stream';
}

function serveFile(res, filePath) {
  fs.readFile(filePath, (err, content) => {
    if (err) {
      if (err.code === 'ENOENT') {
        // File not found, serve index.html for SPA routing
        serveIndexHtml(res);
      } else {
        res.writeHead(500);
        res.end(`Server Error: ${err.code}`);
      }
    } else {
      res.writeHead(200, { 'Content-Type': getContentType(filePath) });
      res.end(content, 'utf-8');
    }
  });
}

function serveIndexHtml(res) {
  const indexPath = path.join(DIST_DIR, 'index.html');
  fs.readFile(indexPath, (err, content) => {
    if (err) {
      res.writeHead(404);
      res.end('index.html not found');
    } else {
      res.writeHead(200, { 'Content-Type': 'text/html' });
      res.end(content, 'utf-8');
    }
  });
}

function proxyApiRequest(req, res) {
  const transport = apiProxyURL.protocol === 'https:' ? https : http;
  const options = {
    protocol: apiProxyURL.protocol,
    hostname: apiProxyURL.hostname,
    port: apiProxyURL.port,
    method: req.method,
    path: req.url,
    headers: {
      ...req.headers,
      host: apiProxyURL.host,
      'x-forwarded-for': req.socket.remoteAddress,
      'x-forwarded-proto': 'http',
    },
  };

  const proxyReq = transport.request(options, (proxyRes) => {
    res.writeHead(proxyRes.statusCode || 502, proxyRes.headers);
    proxyRes.pipe(res);
  });

  proxyReq.on('error', (err) => {
    res.writeHead(502, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ error: `API proxy failed: ${err.message}` }));
  });

  req.pipe(proxyReq);
}

const server = http.createServer((req, res) => {
  if (req.url.startsWith('/v1/api/')) {
    proxyApiRequest(req, res);
    return;
  }

  let filePath = path.join(DIST_DIR, req.url === '/' ? 'index.html' : req.url);

  // Check if the file exists
  fs.stat(filePath, (err, stats) => {
    if (err || stats.isDirectory()) {
      // For all other routes, serve index.html for SPA routing
      serveIndexHtml(res);
    } else {
      // File exists, serve it
      serveFile(res, filePath);
    }
  });
});

server.listen(PORT, () => {
  console.log(`SPA Server running at http://localhost:${PORT}/`);
  console.log(`Serving files from: ${DIST_DIR}`);
  console.log(`Proxying API requests to: ${API_PROXY_TARGET}`);
});
