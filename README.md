# Go Proxy IPv6 Pool

Random IPv6 egress proxy server (support HTTP/SOCKS5)

The Go language implementation of [zu1k/http-proxy-ipv6-pool](https://github.com/zu1k/http-proxy-ipv6-pool)

## Features

- HTTP Proxy with random IPv6 egress
- SOCKS5 Proxy with random IPv6 egress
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

```bash
# Clone repository
git clone https://github.com/XiaoMiku01/go-proxy-ipv6-pool.git
cd go-proxy-ipv6-pool

# Configure environment
cp .env.example .env
# Edit .env and set your IPv6 CIDR

# Start service
docker-compose up -d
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

### SOCKS5 Proxy (port 52123)

```bash
# Without authentication
curl -x socks5://your_server:52123 https://api64.ipify.org

# With authentication
curl -x socks5://username:password@your_server:52123 https://api64.ipify.org
```

## Ports

| Protocol | Default Port |
|----------|-------------|
| HTTP     | 52122       |
| SOCKS5   | 52123       |

## Security Note

This proxy supports **optional authentication**. Configure `PROXY_USER` and `PROXY_PASS` in `.env` to enable it.

If authentication is disabled, use firewall rules to restrict access:

```bash
# Allow only specific IP
sudo ufw allow from YOUR_CLIENT_IP to any port 52122
sudo ufw allow from YOUR_CLIENT_IP to any port 52123
```

## License

MIT License (see [LICENSE](LICENSE))
