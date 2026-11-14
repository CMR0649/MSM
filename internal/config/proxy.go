package config

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type Proxy struct {
	Enabled bool   `json:"enabled"`
	Type    string `json:"type"`
	Host    string `json:"host"`
	Port    int    `json:"port"`
}

func (p Proxy) Validate() error {
	if !p.Enabled {
		return nil
	}
	if p.Type != "http" && p.Type != "socks5" {
		return fmt.Errorf("代理类型必须是 http 或 socks5")
	}
	if strings.TrimSpace(p.Host) == "" {
		return fmt.Errorf("代理服务器不能为空")
	}
	if p.Port < 1 || p.Port > 65535 {
		return fmt.Errorf("代理端口需要在 1–65535 之间")
	}
	return nil
}

func (p Proxy) Transport() (*http.Transport, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if !p.Enabled {
		return transport, nil
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	scheme := "http"
	if p.Type == "socks5" {
		scheme = "socks5"
	}
	proxyURL, err := url.Parse(scheme + "://" + strings.TrimSpace(p.Host) + ":" + strconv.Itoa(p.Port))
	if err != nil {
		return nil, err
	}
	transport.Proxy = http.ProxyURL(proxyURL)
	return transport, nil
}
