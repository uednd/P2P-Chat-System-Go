package command

// src\main\java\com\uednd\p2pchat\ui\cli\command\ExitCommand.java equivalent
// 退出命令实现
// 结束当前聊天

import (
	"bufio"
	"fmt"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/network"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 退出命令实现
// 结束当前聊天
type ExitCommand struct {
	networkManager *network.NetworkManager
}

const CHAT_CLOSE_NOTIFY = "CHAT_CLOSE_NOTIFY"

// 构造函数
func NewExitCommand(networkManager *network.NetworkManager) *ExitCommand {
	return &ExitCommand{
		networkManager: networkManager,
	}
}

func (e *ExitCommand) GetName() string {
	return "exit"
}

func (e *ExitCommand) GetDescription() string {
	return "退出当前会话"
}

func (e *ExitCommand) Execute(
	scanner *bufio.Scanner,
	localUser *model.User,
	oppositeUser *model.User,
	messageService *service.MessageService,
	fileTransferService *service.FileTransferService,
	chatRepository *repository.ChatRepository,
) bool {
	fmt.Println(color.CYAN + "正在退出聊天..." + color.RESET)

	// 发送退出通知
	if e.networkManager.IsConnected() {
		e.networkManager.SendHandshakeMessage(CHAT_CLOSE_NOTIFY)
	}

	// 停止消息服务
	if messageService != nil && messageService.IsRunning() {
		messageService.Stop()
	}

	// 关闭网络连接
	e.networkManager.CloseConnection()

	return false // 返回 false 停止聊天循环
}
