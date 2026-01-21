package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/elazarl/goproxy"
)

var httpProxy *goproxy.ProxyHttpServer
var httpAuthEnabled bool

func initHttpProxy(authEnabled bool) {
	httpAuthEnabled = authEnabled
	httpProxy = goproxy.NewProxyHttpServer()
	httpProxy.Verbose = true

	// 设置认证处理
	if authEnabled {
		httpProxy.OnRequest().DoFunc(authMiddleware)
		httpProxy.OnRequest().HandleConnectFunc(authConnectMiddleware)
	}

	httpProxy.OnRequest().DoFunc(httpRequestHandler)
	httpProxy.OnRequest().HijackConnect(httpConnectHandler)
}

// 验证 Basic Auth
func checkAuth(r *http.Request) bool {
	auth := r.Header.Get("Proxy-Authorization")
	if auth == "" {
		return false
	}

	// 解析 Basic Auth
	if !strings.HasPrefix(auth, "Basic ") {
		return false
	}

	payload, err := base64.StdEncoding.DecodeString(auth[6:])
	if err != nil {
		return false
	}

	pair := strings.SplitN(string(payload), ":", 2)
	if len(pair) != 2 {
		return false
	}

	return pair[0] == username && pair[1] == password
}

// 返回 407 响应
func proxyAuthRequired() *http.Response {
	return &http.Response{
		StatusCode: 407,
		Status:     "407 Proxy Authentication Required",
		Header: http.Header{
			"Proxy-Authenticate": []string{"Basic realm=\"Proxy\""},
		},
		Body: io.NopCloser(strings.NewReader("Proxy Authentication Required")),
	}
}

// HTTP 请求认证中间件
func authMiddleware(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	if !checkAuth(req) {
		log.Printf("[http] Auth failed from %s", req.RemoteAddr)
		return req, proxyAuthRequired()
	}
	// 移除认证头，不转发给目标服务器
	req.Header.Del("Proxy-Authorization")
	return req, nil
}

// CONNECT 请求认证中间件
func authConnectMiddleware(host string, ctx *goproxy.ProxyCtx) (*goproxy.ConnectAction, string) {
	if !checkAuth(ctx.Req) {
		log.Printf("[http] CONNECT Auth failed from %s", ctx.Req.RemoteAddr)
		return goproxy.RejectConnect, host
	}
	return goproxy.OkConnect, host
}

// HTTP 请求处理
func httpRequestHandler(req *http.Request, ctx *goproxy.ProxyCtx) (*http.Request, *http.Response) {
	// 如果启用认证且已被拒绝，直接返回
	if httpAuthEnabled && ctx.Resp != nil && ctx.Resp.StatusCode == 407 {
		return req, ctx.Resp
	}

	outgoingIP, err := generateRandomIPv6(cidr)
	if err != nil {
		log.Printf("Generate random IPv6 error: %v", err)
		return req, nil
	}
	outgoingIP = "[" + outgoingIP + "]"

	localAddr, err := net.ResolveTCPAddr("tcp6", outgoingIP+":0")
	if err != nil {
		log.Printf("[http] Resolve local address error: %v", err)
		return req, nil
	}
	dialer := net.Dialer{
		LocalAddr: localAddr,
	}

	newReq, err := http.NewRequest(req.Method, req.URL.String(), req.Body)
	if err != nil {
		log.Printf("[http] New request error: %v", err)
		return req, nil
	}
	newReq.Header = req.Header

	client := &http.Client{
		Transport: &http.Transport{
			DialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
				// 解析主机名获取 IPv6 地址
				host, port, err := net.SplitHostPort(addr)
				if err != nil {
					return nil, err
				}
				// 只查询 AAAA 记录
				ips, err := net.DefaultResolver.LookupIP(dialCtx, "ip6", host)
				if err != nil {
					return nil, fmt.Errorf("no IPv6 address for %s: %v", host, err)
				}
				if len(ips) == 0 {
					return nil, fmt.Errorf("no IPv6 address found for %s", host)
				}
				ipv6Addr := net.JoinHostPort(ips[0].String(), port)
				return dialer.DialContext(dialCtx, "tcp6", ipv6Addr)
			},
		},
	}

	resp, err := client.Do(newReq)
	if err != nil {
		log.Printf("[http] Send request error: %v", err)
		return req, nil
	}

	log.Printf("[http] %s via %s", req.URL.Host, outgoingIP)
	return req, resp
}

// CONNECT 请求处理 (HTTPS)
func httpConnectHandler(req *http.Request, client net.Conn, ctx *goproxy.ProxyCtx) {
	// 认证检查已在 authConnectMiddleware 中完成

	outgoingIP, err := generateRandomIPv6(cidr)
	if err != nil {
		log.Printf("Generate random IPv6 error: %v", err)
		return
	}
	outgoingIP = "[" + outgoingIP + "]"

	localAddr, err := net.ResolveTCPAddr("tcp6", outgoingIP+":0")
	if err != nil {
		log.Printf("[http] Resolve local address error: %v", err)
		return
	}
	dialer := net.Dialer{
		LocalAddr: localAddr,
	}

	// 解析主机名获取 IPv6 地址
	host, port, err := net.SplitHostPort(req.URL.Host)
	if err != nil {
		// 可能没有端口，默认 443
		host = req.URL.Host
		port = "443"
	}
	// 只查询 AAAA 记录
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip6", host)
	if err != nil {
		log.Printf("[http] No IPv6 address for %s: %v", host, err)
		client.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		client.Close()
		return
	}
	if len(ips) == 0 {
		log.Printf("[http] No IPv6 address found for %s", host)
		client.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n\r\n"))
		client.Close()
		return
	}
	ipv6Addr := net.JoinHostPort(ips[0].String(), port)

	server, err := dialer.Dial("tcp6", ipv6Addr)
	if err != nil {
		log.Printf("[http] Dial to %s (%s) error: %v", req.URL.Host, ipv6Addr, err)
		client.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n\r\n"))
		client.Close()
		return
	}

	log.Printf("[http] CONNECT %s (%s) via %s", req.URL.Host, ipv6Addr, outgoingIP)

	client.Write([]byte("HTTP/1.0 200 OK\r\n\r\n"))

	go func() {
		defer server.Close()
		defer client.Close()
		io.Copy(server, client)
	}()

	go func() {
		defer server.Close()
		defer client.Close()
		io.Copy(client, server)
	}()
}
