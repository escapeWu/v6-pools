# Go Proxy IPv6 Pool

Random IPv6 egress HTTP proxy server

The Go language implementation of [zu1k/http-proxy-ipv6-pool](https://github.com/zu1k/http-proxy-ipv6-pool)

## Features

- HTTP Proxy with random IPv6 egress
- High performance with Go goroutines
- Docker support

## Host Configuration

**Requirements:** Ubuntu/Debian with public IPv6 /64 subnet

### 1. Install NDPPD

```bash
sudo apt update && sudo apt install ndppd -y

# Configure NDPPD (replace with your IPv6 prefix)
cat <<EOF | sudo tee /etc/ndppd.conf
proxy eth0 {
    rule your:ipv6:prefix:here::/64 {
        static
    }
}
EOF

sudo systemctl restart ndppd
sudo systemctl enable ndppd
```

### 2. Configure AnyIP Route

```bash
cat <<EOF | sudo tee /etc/rc.local
#!/bin/bash
ip -6 route add local your:ipv6:prefix:here::/64 dev lo
exit 0
EOF

sudo chmod +x /etc/rc.local
sudo /etc/rc.local
```

### 3. Enable Non-local Bind

```bash
echo "net.ipv6.ip_nonlocal_bind = 1" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

## Quick Start

### Docker Compose (Recommended)

1. Clone repository:

```bash
git clone https://github.com/XiaoMiku01/go-proxy-ipv6-pool.git
cd go-proxy-ipv6-pool
```

2. Configure environment:

```bash
cp .env.example .env
```

3. Edit `.env` file:

```bash
# IPv6 网段配置 (必填)
IPV6_CIDR=your:ipv6:prefix:here::/64

# HTTP 代理端口
HTTP_PORT=52122

# 认证配置 (留空则不需要密码)
PROXY_USER=your_username
PROXY_PASS=your_password
```

4. Start service:

```bash
docker-compose up -d
```

5. View logs:

```bash
docker-compose logs -f
```

6. Stop service:

```bash
docker-compose down
```

### Manual Build

```bash
go build -o proxy .
./proxy --port 52122 --cidr your:ipv6:prefix:here::/64
```

## Usage

### HTTP Proxy (port 52122)

```bash
# Without authentication
curl -x http://your_server:52122 https://api64.ipify.org

# With authentication
curl -x http://username:password@your_server:52122 https://api64.ipify.org
```

## Ports

| Protocol | Default Port |
|----------|-------------|
| HTTP     | 52122       |

## Security Note

This proxy supports **optional authentication**. Configure `PROXY_USER` and `PROXY_PASS` in `.env` to enable it.

If authentication is disabled, use firewall rules to restrict access:

```bash
# Allow only specific IP
sudo ufw allow from YOUR_CLIENT_IP to any port 52122
```

## License

MIT License (see [LICENSE](LICENSE))
