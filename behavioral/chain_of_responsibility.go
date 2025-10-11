package behavioral

import (
	"fmt"
	"strings"
)

// ChainOfResponsibility 责任链模式示例
func ChainOfResponsibility() {
	// 创建处理器
	defaultHandler := NewDefaultHandler()
	requestHandler := NewRequestHandler("request data with test keyword")
	responseHandler := NewResponseHandler("response data with demo content")

	// 构建责任链: responseHandler -> requestHandler -> defaultHandler
	responseHandler.SetNext(requestHandler)
	requestHandler.SetNext(defaultHandler)

	// 测试场景1: 关键词在第一个处理器中找到
	fmt.Println("\n=== Test 1: Keyword 'demo' ===")
	responseHandler.Detect("demo")

	// 测试场景2: 关键词在第二个处理器中找到
	fmt.Println("\n=== Test 2: Keyword 'test' ===")
	responseHandler.Detect("test")

	// 测试场景3: 关键词在所有处理器中都找不到
	fmt.Println("\n=== Test 3: Keyword 'notfound' ===")
	responseHandler.Detect("notfound")
}


// IHandler 定义责任链处理器接口
type IHandler interface {
	Detect(keyword string) bool
	SetNext(handler IHandler)
}

// BaseHandler 提供基础的责任链功能
type BaseHandler struct {
	next IHandler
}

// SetNext 设置链中的下一个处理器
func (b *BaseHandler) SetNext(handler IHandler) {
	b.next = handler
}

// detectNext 调用链中的下一个处理器
func (b *BaseHandler) detectNext(keyword string) bool {
	if b.next != nil {
		return b.next.Detect(keyword)
	}
	return false
}

// RequestHandler 处理请求数据
type RequestHandler struct {
	BaseHandler
	Data string
}

// NewRequestHandler 创建请求处理器
func NewRequestHandler(data string) *RequestHandler {
	return &RequestHandler{Data: data}
}

// Detect 检测请求数据中是否包含关键词
func (r *RequestHandler) Detect(keyword string) bool {
	if strings.Contains(r.Data, keyword) {
		fmt.Printf("RequestHandler: '%s' contains '%s'\n", r.Data, keyword)
		return true
	}
	fmt.Printf("RequestHandler: '%s' does not contain '%s', passing to next handler\n", r.Data, keyword)
	return r.detectNext(keyword)
}

// ResponseHandler 处理响应数据
type ResponseHandler struct {
	BaseHandler
	Data string
}

// NewResponseHandler 创建响应处理器
func NewResponseHandler(data string) *ResponseHandler {
	return &ResponseHandler{Data: data}
}

// Detect 检测响应数据中是否包含关键词
func (r *ResponseHandler) Detect(keyword string) bool {
	if strings.Contains(r.Data, keyword) {
		fmt.Printf("ResponseHandler: '%s' contains '%s'\n", r.Data, keyword)
		return true
	}
	fmt.Printf("ResponseHandler: '%s' does not contain '%s', passing to next handler\n", r.Data, keyword)
	return r.detectNext(keyword)
}

// DefaultHandler 默认处理器，作为责任链的终点
type DefaultHandler struct {
	BaseHandler
}

// NewDefaultHandler 创建默认处理器
func NewDefaultHandler() *DefaultHandler {
	return &DefaultHandler{}
}

// Detect 默认处理器返回 false
func (d *DefaultHandler) Detect(keyword string) bool {
	fmt.Println("DefaultHandler: keyword not found in any handler")
	return false
}

