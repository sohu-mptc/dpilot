FROM node:22-alpine AS builder
LABEL maintainer="yunliangdou@sohu-inc.com"

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories

WORKDIR /app

COPY docs/package.json docs/package-lock.json ./

# RUN npm ci --registry=https://registry.npmmirror.com
RUN npm ci

COPY docs/ ./

RUN npm run docs:build

FROM nginx:alpine AS runner

COPY --from=builder /app/docs/.vitepress/dist /usr/share/nginx/html

EXPOSE 80 443
