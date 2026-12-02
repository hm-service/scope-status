# 反向代理

`Scope Status` 不做 TLS 与限流，交给反代。前端每 5 秒轮询一次 `/api/status` 与 `/api/messages`，普通反代配置即可，不需要长连接相关的特殊设置。

## nginx

```nginx
server {
    listen 443 ssl;
    server_name peers.example.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host              $host;
        proxy_set_header X-Real-IP         $remote_addr;
        proxy_set_header X-Forwarded-For   $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Caddy

```caddyfile
peers.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

## 应用侧要对上的设置

- `TRUSTED_PROXIES` 设成反代所在网段（默认 `127.0.0.1/32,::1/128`）。只有来自可信来源的连接，`X-Forwarded-For` 才会被采信，访问日志里的 `ip` 才是真实客户端。
- `Authorization: Bearer` 头默认就会透传，不用额外配；但别在反代上给 `/api/*` 开缓存（应用自己带 `no-store`，自建缓存也要显式绕过）。
- 附件上传是裸文件流，反代不要额外限制请求体大小，或把上限设得比 `MAX_UPLOAD_BYTES`（默认 1 GiB）更大。
- 反代后 `HOST=127.0.0.1` 即可；直接对内网暴露时用 `HOST=0.0.0.0`。
