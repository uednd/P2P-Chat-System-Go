// src\main\java\com\uednd\p2pchat\ui\cli\ConnectionHandler.java equivalent
package cli

import (
	"bufio"
	"fmt"
	"strconv"
	"time"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/network"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 处理发送模式连接
// 负责与对方用户建立连接和握手
type ConnectionHandler struct {
	scanner        *bufio.Scanner
	networkManager *network.NetworkManager
	localUser      *model.User
}

const (
	MAX_RETRIES          = 3
	RETRY_DELAY_SECONDS  = 5
)

// 构造函数
func NewConnectionHandler(scanner *bufio.Scanner, networkManager *network.NetworkManager, localUser *model.User) *ConnectionHandler {
	return &ConnectionHandler{
		scanner:        scanner,
		networkManager: networkManager,
		localUser:      localUser,
	}
}

// 与对方用户建立连接
func (ch *ConnectionHandler) EstablishConnection() *model.User {
	// 获取用户输入
	oppositeUserIP := util.GetValidInput(ch.scanner, "请输入对方IP地址", "IP地址不能为空")
	if oppositeUserIP == "" {
		return nil
	}

	oppositeUserPortStr := util.GetValidInput(ch.scanner, "请输入对方端口号", "端口号不能为空")
	if oppositeUserPortStr == "" {
		return nil
	}

	oppositeUserPort, err := strconv.Atoi(oppositeUserPortStr)
	if err != nil {
		fmt.Println(color.RED + "无效的端口号格式。" + color.RESET)
		return nil
	}

	// 在tryToConnectOppositeUser中自动重试三次
	if !ch.tryToConnectOppositeUser(oppositeUserIP, oppositeUserPort) {
		fmt.Println(color.RED + "连接失败次数过多，正在返回主菜单。" + color.RESET)
		time.Sleep(2 * time.Second)
		return nil
	}

	// 执行握手
	return ch.performHandshake(oppositeUserIP, oppositeUserPort)
}

// 连接重试逻辑
func (ch *ConnectionHandler) tryToConnectOppositeUser(oppositeUserIP string, oppositeUserPort int) bool {
	for i := 0; i < MAX_RETRIES; i++ {
		fmt.Printf(color.CYAN+"正在尝试连接到 %s:%d (第 %d 次)..."+color.RESET+"\n", oppositeUserIP, oppositeUserPort, i+1)
		err := ch.networkManager.ConnectToServer(oppositeUserIP, oppositeUserPort)
		if err == nil {
			return true // 连接成功
		}

		fmt.Println(color.RED + "连接失败: " + err.Error() + color.RESET)
		if i < MAX_RETRIES-1 {
			fmt.Printf(color.YELLOW+"将在 %d 秒后重试... (剩余 %d 次)"+color.RESET+"\n", RETRY_DELAY_SECONDS, MAX_RETRIES-1-i)
			time.Sleep(time.Duration(RETRY_DELAY_SECONDS) * time.Second)
		}
	}
	return false
}

// 执行握手
func (ch *ConnectionHandler) performHandshake(oppositeUserIP string, oppositeUserPort int) *model.User {
	// 发送自己的用户名
	err := ch.networkManager.SendHandshakeMessage(ch.localUser.GetUsername())
	if err != nil {
		fmt.Println(color.RED + "发送握手消息失败: " + err.Error() + color.RESET)
		ch.networkManager.CloseConnection()
		return nil
	}

	// 接收对方的用户名
	oppositeUsername, err := ch.networkManager.ReceiveHandshakeMessage()
	if err != nil {
		fmt.Println(color.RED + "接收握手消息失败: " + err.Error() + color.RESET)
		ch.networkManager.CloseConnection()
		return nil
	}

	// 如果对方用户名不存在或为空，则握手失败
	if oppositeUsername == "" {
		fmt.Println(color.RED + "握手失败：未能获取到对方用户名。" + color.RESET)
		ch.networkManager.CloseConnection()
		return nil
	}

	fmt.Println(color.GREEN + "连接成功，对方用户名为: " + color.BOLD + oppositeUsername + color.RESET)
	return model.NewUser(oppositeUsername, oppositeUserIP, oppositeUserPort)
}
