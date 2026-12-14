# Nginx 反向代理配置

本目录包含企业站点导航服务的 Nginx 反向代理配置，提供负载均衡、SSL/TLS 终止、安全防护和性能优化。

## 📁 文件说明

- `nginx.conf`: Nginx 主配置文件，包含 HTTP 和 HTTPS 配置

## ✨ 功能特性

### 安全特性
- ✅ 安全 HTTP 头配置（X-Frame-Options, X-XSS-Protection 等）
- ✅ Content Security Policy (CSP)
- ✅ HSTS（HTTP Strict Transport Security）
- ✅ SSL/TLS 安全配置（TLS 1.2/1.3）
- ✅ 隐藏服务器版本信息
- ✅ API 接口速率限制
- ✅ 登录接口特殊限流保护

### 性能优化
- ✅ Gzip 压缩
- ✅ 静态文件缓存
- ✅ HTTP/2 支持
- ✅ Keepalive 连接复用
- ✅ 缓冲区优化
- ✅ Sendfile 零拷贝

### 监控与日志
- ✅ 详细的访问日志格式
- ✅ 请求时间追踪
- ✅ 上游响应时间记录
- ✅ 健康检查端点

## 🚀 快速开始

### 使用 Docker 运行

创建 `docker-compose.nginx.yml`:

```yaml
version: '3.8'

services:
  nginx:
    image: nginx:alpine
    container_name: navigator-nginx
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx/nginx.conf:/etc/nginx/nginx.conf:ro
      - ./nginx/ssl:/etc/nginx/ssl:ro
      - nginx-logs:/var/log/nginx
    depends_on:
      - navigator
    networks:
      - app-network

  navigator:
    image: enterprise-navigator:latest
    container_name: navigator
    restart: unless-stopped
    expose:
      - "9898"
    environment:
      - PORT=9898
      - ENVIRONMENT=production
    networks:
      - app-network

volumes:
  nginx-logs:

networks:
  app-network:
    driver: bridge
```

启动服务：

```bash
# 启动 Nginx 和应用
docker-compose -f docker-compose.nginx.yml up -d

# 查看日志
docker-compose -f docker-compose.nginx.yml logs -f nginx
```

### 本地安装使用

#### macOS

```bash
# 安装 Nginx
brew install nginx

# 复制配置文件
sudo cp nginx/nginx.conf /usr/local/etc/nginx/nginx.conf

# 测试配置
sudo nginx -t

# 启动 Nginx
sudo nginx

# 重新加载配置
sudo nginx -s reload

# 停止 Nginx
sudo nginx -s stop
```

#### Linux (Ubuntu/Debian)

```bash
# 安装 Nginx
sudo apt update
sudo apt install nginx

# 复制配置文件
sudo cp nginx/nginx.conf /etc/nginx/nginx.conf

# 测试配置
sudo nginx -t

# 启动 Nginx
sudo systemctl start nginx

# 重新加载配置
sudo systemctl reload nginx

# 查看状态
sudo systemctl status nginx
```

## 🔒 SSL/TLS 配置

### 生成自签名证书（开发环境）

```bash
# 创建 SSL 目录
mkdir -p nginx/ssl

# 生成自签名证书
openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
  -keyout nginx/ssl/key.pem \
  -out nginx/ssl/cert.pem \
  -subj "/C=CN/ST=Beijing/L=Beijing/O=Enterprise/CN=localhost"
```

### 使用 Let's Encrypt（生产环境）

```bash
# 安装 Certbot
sudo apt install certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com

# 自动续期
sudo certbot renew --dry-run
```

### 配置 SSL 证书路径

编辑 `nginx.conf` 中的 HTTPS 服务器配置：

```nginx
server {
    listen 443 ssl http2;
    server_name your-domain.com;
    
    # SSL 证书配置
    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;
    
    # ... 其他配置
}
```

## ⚙️ 配置说明

### 限流配置

```nginx
# API 接口限流：每秒10个请求，突发20个
limit_req_zone $binary_remote_addr zone=api:10m rate=10r/s;

# 登录接口限流：每秒1个请求，突发5个
limit_req_zone $binary_remote_addr zone=login:10m rate=1r/s;
```

### 上游服务器配置

```nginx
upstream navigator_backend {
    server navigator:9898 max_fails=3 fail_timeout=30s;
    keepalive 32;
}
```

**参数说明**:
- `max_fails=3`: 最多失败3次后标记为不可用
- `fail_timeout=30s`: 失败后30秒内不再尝试
- `keepalive 32`: 保持32个空闲连接

### 安全头配置

```nginx
add_header X-Frame-Options "SAMEORIGIN" always;
add_header X-XSS-Protection "1; mode=block" always;
add_header X-Content-Type-Options "nosniff" always;
add_header Referrer-Policy "no-referrer-when-downgrade" always;
add_header Content-Security-Policy "default-src 'self' http: https: data: blob: 'unsafe-inline'" always;
```

### Gzip 压缩配置

```nginx
gzip on;
gzip_vary on;
gzip_min_length 10240;
gzip_types
    text/plain
    text/css
    text/xml
    text/javascript
    application/javascript
    application/xml+rss
    application/json
    image/svg+xml;
```

## 📊 监控与日志

### 访问日志格式

```nginx
log_format main '$remote_addr - $remote_user [$time_local] "$request" '
                '$status $body_bytes_sent "$http_referer" '
                '"$http_user_agent" "$http_x_forwarded_for" '
                'rt=$request_time uct="$upstream_connect_time" '
                'uht="$upstream_header_time" urt="$upstream_response_time"';
```

**字段说明**:
- `rt`: 请求总时间
- `uct`: 上游连接时间
- `uht`: 上游响应头时间
- `urt`: 上游响应时间

### 查看日志

```bash
# 实时查看访问日志
tail -f /var/log/nginx/access.log

# 实时查看错误日志
tail -f /var/log/nginx/error.log

# 分析访问日志（统计状态码）
awk '{print $9}' /var/log/nginx/access.log | sort | uniq -c | sort -rn

# 分析访问日志（统计 IP）
awk '{print $1}' /var/log/nginx/access.log | sort | uniq -c | sort -rn | head -10
```

### 健康检查

```bash
# Nginx 健康检查
curl http://localhost/nginx-health

# 应用健康检查
curl http://localhost/health
```

## 🔧 性能调优

### Worker 进程配置

```nginx
worker_processes auto;  # 自动根据 CPU 核心数设置
worker_connections 1024; # 每个 worker 最大连接数
```

### 缓冲区配置

```nginx
client_body_buffer_size 128k;
client_max_body_size 10m;
client_header_buffer_size 1k;
large_client_header_buffers 4 4k;
```

### 超时配置

```nginx
proxy_connect_timeout 30s;
proxy_send_timeout 30s;
proxy_read_timeout 30s;
keepalive_timeout 65;
```

## 🐛 故障排查

### 配置测试失败

```bash
# 测试配置文件语法
sudo nginx -t

# 查看详细错误信息
sudo nginx -t -c /etc/nginx/nginx.conf
```

### 502 Bad Gateway

**可能原因**:
1. 后端服务未启动
2. 上游服务器地址错误
3. 防火墙阻止连接

**排查步骤**:
```bash
# 检查后端服务是否运行
curl http://navigator:9898/health

# 检查 Nginx 错误日志
tail -f /var/log/nginx/error.log

# 检查网络连接
telnet navigator 9898
```

### 504 Gateway Timeout

**可能原因**:
1. 后端响应时间过长
2. 超时配置过短

**解决方案**:
```nginx
# 增加超时时间
proxy_connect_timeout 60s;
proxy_send_timeout 60s;
proxy_read_timeout 60s;
```

### 限流触发过于频繁

**调整限流配置**:
```nginx
# 增加速率限制
limit_req_zone $binary_remote_addr zone=api:10m rate=20r/s;

# 增加突发容量
location /api/ {
    limit_req zone=api burst=50 nodelay;
}
```

## 📈 性能测试

### 使用 ab (Apache Bench)

```bash
# 安装 ab
sudo apt install apache2-utils

# 并发测试
ab -n 1000 -c 100 http://localhost/

# 带认证的测试
ab -n 1000 -c 100 -H "Authorization: Bearer token" http://localhost/api/v1/sites
```

### 使用 wrk

```bash
# 安装 wrk
sudo apt install wrk

# 性能测试
wrk -t4 -c100 -d30s http://localhost/

# 带脚本的测试
wrk -t4 -c100 -d30s -s script.lua http://localhost/
```

## 🔐 安全最佳实践

1. **启用 HTTPS**: 生产环境必须使用 HTTPS
2. **限制请求大小**: 防止大文件上传攻击
3. **配置速率限制**: 防止 DDoS 和暴力破解
4. **隐藏版本信息**: `server_tokens off;`
5. **定期更新**: 保持 Nginx 版本最新
6. **最小权限**: 使用非 root 用户运行
7. **日志监控**: 定期检查异常访问
8. **防火墙**: 配合防火墙规则使用

## 📚 相关文档

- [Nginx 官方文档](https://nginx.org/en/docs/)
- [Nginx 性能调优指南](https://www.nginx.com/blog/tuning-nginx/)
- [SSL/TLS 最佳实践](https://wiki.mozilla.org/Security/Server_Side_TLS)
- [Let's Encrypt 文档](https://letsencrypt.org/docs/)

## 🤝 贡献

如需修改 Nginx 配置，请：

1. 在测试环境验证配置
2. 使用 `nginx -t` 测试语法
3. 更新本文档说明变更内容
4. 提交前备份原配置

---

**Nginx 让服务更安全、更快速！** 🚀
