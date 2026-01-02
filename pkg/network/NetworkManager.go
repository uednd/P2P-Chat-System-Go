// src\main\java\com\uednd\p2pchat\network\NetworkManager.java equivalent
package network

import (
	"bufio"
	"context"
	"encoding/gob"
	"fmt"
	"net"
	"sync"
	"time"
)

// 网络管理类，负责处理 Socket连接
type NetworkManager struct {
	// 监听端口和接收连接请求（接收模式）
	listener net.Listener

	// 连接对象（统一处理客户端和服务端连接）
	conn net.Conn

	// 文本输入流
	textReader *bufio.Reader

	// 文本输出流
	textWriter *bufio.Writer

	// 对象编码器（用于发送文件）
	fileEncoder *gob.Encoder

	// 对象解码器（用于接收文件）
	fileDecoder *gob.Decoder

	// 端口号
	port int

	// 连接状态锁
	connMutex sync.RWMutex
}

// 构造函数
func NewNetworkManager(port int) *NetworkManager {
	return &NetworkManager{
		port: port,
	}
}

// 获取端口号
func (nm *NetworkManager) GetPort() int {
	return nm.port
}

// 获取连接的客户端IP地址
func (nm *NetworkManager) GetConnectedClientIp() string {
	nm.connMutex.RLock()
	defer nm.connMutex.RUnlock()

	if nm.conn != nil {
		return nm.conn.RemoteAddr().(*net.TCPAddr).IP.String()
	}
	return ""
}

// 获取连接的客户端端口
func (nm *NetworkManager) GetConnectedClientPort() int {
	nm.connMutex.RLock()
	defer nm.connMutex.RUnlock()

	if nm.conn != nil {
		return nm.conn.RemoteAddr().(*net.TCPAddr).Port
	}
	return 0
}

// 启动服务器，并设置超时
func (nm *NetworkManager) StartServer(timeoutMs int) error {
	addr := fmt.Sprintf(":%d", nm.port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("启动服务器失败: %v", err)
	}

	nm.connMutex.Lock()
	nm.listener = listener
	nm.connMutex.Unlock()

	return nil
}

// 等待客户端连接（作为服务端）
func (nm *NetworkManager) WaitForConnection() error {
	nm.connMutex.RLock()
	listener := nm.listener
	nm.connMutex.RUnlock()

	if listener == nil {
		return fmt.Errorf("服务器未启动")
	}

	// 设置接受连接的超时
	if tcpListener, ok := listener.(*net.TCPListener); ok {
		tcpListener.SetDeadline(time.Now().Add(30 * time.Second))
	}

	conn, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("等待连接失败: %v", err)
	}

	// 初始化输入输出流
	return nm.initStreams(conn)
}

// 连接到服务器（作为客户端）
func (nm *NetworkManager) ConnectToServer(ip string, port int) error {
	addr := fmt.Sprintf("%s:%d", ip, port)
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("连接服务器失败: %v", err)
	}

	// 初始化输入输出流
	return nm.initStreams(conn)
}

// 初始化输入输出流
func (nm *NetworkManager) initStreams(conn net.Conn) error {
	nm.connMutex.Lock()
	defer nm.connMutex.Unlock()

	nm.conn = conn

	// 初始化文本流
	nm.textReader = bufio.NewReader(conn)
	nm.textWriter = bufio.NewWriter(conn)

	// 初始化对象流
	nm.fileEncoder = gob.NewEncoder(conn)
	nm.fileDecoder = gob.NewDecoder(conn)

	return nil
}

// 发送握手消息
func (nm *NetworkManager) SendHandshakeMessage(message string) error {
	nm.connMutex.RLock()
	writer := nm.textWriter
	nm.connMutex.RUnlock()

	if writer == nil {
		return fmt.Errorf("连接未建立")
	}

	if _, err := writer.WriteString(message + "\n"); err != nil {
		return err
	}
	return writer.Flush()
}

// 接收握手消息
func (nm *NetworkManager) ReceiveHandshakeMessage() (string, error) {
	nm.connMutex.RLock()
	reader := nm.textReader
	nm.connMutex.RUnlock()

	if reader == nil {
		return "", fmt.Errorf("连接未建立")
	}

	message, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	// 去除换行符
	if len(message) > 0 && message[len(message)-1] == '\n' {
		message = message[:len(message)-1]
	}
	if len(message) > 0 && message[len(message)-1] == '\r' {
		message = message[:len(message)-1]
	}

	return message, nil
}

// 发送文本消息
func (nm *NetworkManager) SendTextMessage(ctx context.Context, message string) error {
	nm.connMutex.RLock()
	writer := nm.textWriter
	nm.connMutex.RUnlock()

	if writer == nil {
		return fmt.Errorf("连接未建立")
	}

	if _, err := writer.WriteString(message + "\n"); err != nil {
		return err
	}
	return writer.Flush()
}

// 接收文本消息
func (nm *NetworkManager) ReceiveTextMessage(ctx context.Context) (*string, error) {
	nm.connMutex.RLock()
	reader := nm.textReader
	nm.connMutex.RUnlock()

	if reader == nil {
		return nil, fmt.Errorf("连接未建立")
	}

	message, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	// 去除换行符
	if len(message) > 0 && message[len(message)-1] == '\n' {
		message = message[:len(message)-1]
	}
	if len(message) > 0 && message[len(message)-1] == '\r' {
		message = message[:len(message)-1]
	}

	return &message, nil
}

// 发送文件对象
func (nm *NetworkManager) SendFile(ctx context.Context, fileObj interface{}) error {
	nm.connMutex.RLock()
	encoder := nm.fileEncoder
	nm.connMutex.RUnlock()

	if encoder == nil {
		return fmt.Errorf("连接未建立")
	}

	return encoder.Encode(fileObj)
}

// 接收文件对象
func (nm *NetworkManager) ReceiveFile(ctx context.Context) (interface{}, error) {
	nm.connMutex.RLock()
	decoder := nm.fileDecoder
	nm.connMutex.RUnlock()

	if decoder == nil {
		return nil, fmt.Errorf("连接未建立")
	}

	var fileObj interface{}
	if err := decoder.Decode(&fileObj); err != nil {
		return nil, err
	}

	return fileObj, nil
}

// 关闭连接
func (nm *NetworkManager) CloseConnection() {
	nm.connMutex.Lock()
	defer nm.connMutex.Unlock()

	if nm.conn != nil {
		nm.conn.Close()
		nm.conn = nil
	}

	nm.textReader = nil
	nm.textWriter = nil
	nm.fileEncoder = nil
	nm.fileDecoder = nil
}

// 检查是否已连接
func (nm *NetworkManager) IsConnected() bool {
	nm.connMutex.RLock()
	defer nm.connMutex.RUnlock()

	return nm.conn != nil
}

// 关闭整个网络管理器
func (nm *NetworkManager) Shutdown() {
	nm.CloseConnection()

	nm.connMutex.Lock()
	defer nm.connMutex.Unlock()

	if nm.listener != nil {
		nm.listener.Close()
		nm.listener = nil
	}
}
