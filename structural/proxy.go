package structural

import "fmt"

func Proxy() {
	realServer := &RealServer{}
	proxyServer := &ProxyServer{realServer}
	fmt.Println(proxyServer.HandleRequest("test"))
	fmt.Println(realServer.HandleRequest("test"))
}

type Server interface {
	HandleRequest(string) string
}

type RealServer struct {
}

func (r *RealServer) HandleRequest(s string) string {
	return "RealServer: " + s
}

type ProxyServer struct {
	realServer *RealServer
}

func (p *ProxyServer) HandleRequest(s string) string {
	fmt.Println("ProxyServer: Handling request")
	return p.realServer.HandleRequest(s)
}
