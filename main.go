package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
)

var cidr string
var port int
var username string
var password string

func main() {
	flag.IntVar(&port, "port", 52122, "server port")
	flag.StringVar(&cidr, "cidr", "", "ipv6 cidr")
	flag.StringVar(&username, "user", "", "proxy username (optional)")
	flag.StringVar(&password, "pass", "", "proxy password (optional)")
	flag.Parse()

	// 支持环境变量覆盖
	if envCidr := os.Getenv("IPV6_CIDR"); envCidr != "" {
		cidr = envCidr
	}
	if envUser := os.Getenv("PROXY_USER"); envUser != "" {
		username = envUser
	}
	if envPass := os.Getenv("PROXY_PASS"); envPass != "" {
		password = envPass
	}

	if cidr == "" {
		log.Fatal("cidr is empty")
	}

	// 初始化认证
	authEnabled := username != "" && password != ""
	initHttpProxy(authEnabled)

	log.Println("server running ...")
	log.Printf("http running on 0.0.0.0:%d", port)
	log.Printf("ipv6 cidr:[%s]", cidr)
	if authEnabled {
		log.Printf("authentication: ENABLED (user: %s)", username)
	} else {
		log.Println("authentication: DISABLED (public proxy)")
	}

	err := http.ListenAndServe(fmt.Sprintf("0.0.0.0:%d", port), httpProxy)
	if err != nil {
		log.Fatal("http Server err", err)
	}
}

func generateRandomIPv6(cidr string) (string, error) {
	// 解析CIDR
	_, ipv6Net, err := net.ParseCIDR(cidr)
	if err != nil {
		return "", err
	}

	// 获取网络部分和掩码长度
	maskSize, _ := ipv6Net.Mask.Size()

	// 计算随机部分的长度
	randomPartLength := 128 - maskSize

	// 生成随机部分
	randomPart := make([]byte, randomPartLength/8)
	_, err = rand.Read(randomPart)
	if err != nil {
		return "", err
	}

	// 获取网络部分
	networkPart := ipv6Net.IP.To16()

	// 合并网络部分和随机部分
	for i := 0; i < len(randomPart); i++ {
		networkPart[16-len(randomPart)+i] = randomPart[i]
	}

	return networkPart.String(), nil
}
