// src\main\java\com\uednd\p2pchat\ui\cli\ChatSession.java equivalent
package cli

import (
	"bufio"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/network"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/command"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 聊天会话
// 管理用户之间的聊天过程
type ChatSession struct {
	scanner              *bufio.Scanner
	networkManager       *network.NetworkManager
	chatRepository       *repository.ChatRepository
	localUser            *model.User
	oppositeUser         *model.User
	downloadPath         string
	messageService       *service.MessageService
	fileTransferService  *service.FileTransferService
	commands             []command.Command
}

const CHAT_CLOSE_NOTIFY_MSG = "CHAT_CLOSE_NOTIFY"

// 构造方法
func NewChatSession(
	scanner *bufio.Scanner,
	networkManager *network.NetworkManager,
	chatRepository *repository.ChatRepository,
	localUser *model.User,
	oppositeUser *model.User,
	downloadPath string,
) *ChatSession {
	cs := &ChatSession{
		scanner:        scanner,
		networkManager: networkManager,
		chatRepository: chatRepository,
		localUser:      localUser,
		oppositeUser:   oppositeUser,
		downloadPath:   downloadPath,
	}

	// 注册所有命令
	cs.initCommands()
	return cs
}

// 初始化（注册）所有命令
func (cs *ChatSession) initCommands() {
	cs.commands = []command.Command{
		command.NewExitCommand(cs.networkManager),
		command.NewFileCommand(),
		command.NewClearCommand(),
		command.NewHistoryCommand(),
	}

	// 帮助菜单，传入命令列表本身
	cs.commands = append(cs.commands, command.NewHelpCommand(cs.commands))
}

// 启动并管理聊天会话
func (cs *ChatSession) Start() {
	defer func() {
		// 确保资源被关闭
		cs.shutdownChat(false)

		// 添加分隔符表示会话结束
		util.PrintSeparator("会话已结束")

		// 等待用户确认返回主菜单
		util.WaitForEnter(cs.scanner, "按回车键返回主菜单...")
		util.ClearScreen()
	}()

	// 初始化文件传输服务
	var err error
	cs.fileTransferService, err = service.NewFileTransferService(
		cs.networkManager,
		cs.chatRepository,
		cs.localUser.GetUsername(),
		cs.oppositeUser.GetUsername(),
		cs.downloadPath,
	)
	if err != nil {
		fmt.Println(color.RED + "初始化文件传输服务失败: " + err.Error() + color.RESET)
		return
	}

	util.PrintSeparator("与 " + cs.oppositeUser.GetUsername() + " 对话")
	fmt.Println(color.YELLOW + " (输入 /help 查看可用命令)" + color.RESET)
	util.PrintSeparator("")

	// 显示历史消息
	cs.showChatHistory()

	// 创建消息处理器
	messageHandler := cs.createMessageHandler()

	// 初始化消息服务
	cs.messageService, err = service.NewMessageService(
		cs.networkManager,
		cs.chatRepository,
		cs.localUser.GetUsername(),
		cs.oppositeUser.GetUsername(),
		messageHandler,
	)
	if err != nil {
		fmt.Println(color.RED + "初始化消息服务失败: " + err.Error() + color.RESET)
		return
	}

	// 启动消息服务
	cs.messageService.Start()

	// 运行聊天循环
	cs.runChatLoop()
}

// 创建消息处理器
func (cs *ChatSession) createMessageHandler() service.MessageHandler {
	return &chatMessageHandler{
		session:    cs,
		chatActive: true,
	}
}

// 消息处理器实现
type chatMessageHandler struct {
	session    *ChatSession
	chatActive bool
}

func (h *chatMessageHandler) HandleMessage(message string) {
	// 如果聊天已结束，则不处理消息
	if !h.chatActive {
		return
	}

	// 如果收到对话关闭命令
	if message == CHAT_CLOSE_NOTIFY_MSG {
		util.ClearCurrentLine()
		fmt.Println(color.YELLOW + h.session.oppositeUser.GetUsername() + " 已退出聊天，连接已断开。" + color.RESET)
		h.chatActive = false
		h.session.shutdownChat(false)
	} else if service.IsFileMessage(message) {
		// 处理文件传输
		h.session.handleFileReceive()
	} else {
		// 显示对方消息
		util.ClearCurrentLine()
		fmt.Println(color.YELLOW + h.session.oppositeUser.GetUsername() + ": " + color.RESET + color.WHITE + message + color.RESET)
		fmt.Print(color.GREEN + "你: " + color.RESET)
	}
}

func (h *chatMessageHandler) HandleError(errMsg string) {
	fmt.Println(color.RED + "\n错误: " + errMsg + color.RESET)
}

// 运行主聊天循环
func (cs *ChatSession) runChatLoop() {
	chatting := true
	fmt.Print(color.GREEN + "你: " + color.RESET)

	// 创建输入通道
	inputChan := make(chan string)
	go func() {
		for chatting {
			if cs.scanner.Scan() {
				inputChan <- cs.scanner.Text()
			}
		}
	}()

	for chatting {
		// 如果消息服务未启动，退出循环
		if cs.messageService == nil || !cs.messageService.IsRunning() {
			chatting = false
			fmt.Println()
			continue
		}

		select {
		case message := <-inputChan:
			if strings.HasPrefix(message, "/") {
				// 处理命令
				chatting = cs.handleCommand(message)
			} else if strings.TrimSpace(message) != "" {
				// 发送消息
				ctx := context.Background()
				err := cs.messageService.SendTextMessage(ctx, message)
				if err != nil {
					fmt.Println(color.RED + "发送消息失败: " + err.Error() + color.RESET)
					chatting = false
				}
				fmt.Print(color.GREEN + "你: " + color.RESET)
			} else {
				// 用户发送了空消息，重新显示提示符
				fmt.Print(color.GREEN + "你: " + color.RESET)
			}
		case <-time.After(100 * time.Millisecond):
			// 短暂休眠以避免CPU空转
			continue
		}
	}
}

// 显示聊天历史记录
func (cs *ChatSession) showChatHistory() {
	history, err := cs.chatRepository.GetChatHistory(cs.localUser.GetUsername(), cs.oppositeUser.GetUsername())
	if err != nil {
		fmt.Println(color.RED + "获取历史消息失败: " + err.Error() + color.RESET)
		return
	}

	if len(history) > 0 {
		fmt.Println(color.CYAN + "=== 历史消息 ===" + color.RESET)
		for _, msg := range history {
			if msg.GetSender() == cs.localUser.GetUsername() {
				fmt.Println(color.GREEN + "你: " + color.RESET + color.WHITE + msg.GetContent() + color.RESET)
			} else {
				fmt.Println(color.YELLOW + cs.oppositeUser.GetUsername() + ": " + color.RESET + color.WHITE + msg.GetContent() + color.RESET)
			}
		}
		fmt.Println(color.CYAN + "=== 结束 ===" + color.RESET)
		fmt.Println()
	}
}

// 处理用户命令
func (cs *ChatSession) handleCommand(commandStr string) bool {
	parts := strings.Split(commandStr, " ")
	if len(parts) == 0 {
		return true
	}

	cmdName := strings.TrimPrefix(parts[0], "/")
	cmdName = strings.ToLower(cmdName)

	for _, cmd := range cs.commands {
		if strings.ToLower(cmd.GetName()) == cmdName {
			return cmd.Execute(
				cs.scanner,
				cs.localUser,
				cs.oppositeUser,
				cs.messageService,
				cs.fileTransferService,
				cs.chatRepository,
			)
		}
	}

	fmt.Println(color.RED + "未知命令: " + cmdName + color.RESET)
	fmt.Print(color.GREEN + "你: " + color.RESET)
	return true
}

// 处理接收文件
func (cs *ChatSession) handleFileReceive() {
	ctx := context.Background()
	filePath, err := cs.fileTransferService.ReceiveFile(ctx)
	if err != nil {
		fmt.Println(color.RED + "接收文件失败: " + err.Error() + color.RESET)
	} else {
		fmt.Println(color.GREEN + "文件已保存到: " + filePath + color.RESET)
	}
	fmt.Print(color.GREEN + "你: " + color.RESET)
}

// 关闭聊天会话
func (cs *ChatSession) shutdownChat(notifyOppositeUser bool) {
	if notifyOppositeUser && cs.networkManager.IsConnected() {
		cs.networkManager.SendHandshakeMessage(CHAT_CLOSE_NOTIFY_MSG)
	}

	if cs.messageService != nil && cs.messageService.IsRunning() {
		cs.messageService.Stop()
		cs.messageService = nil
	}

	cs.fileTransferService = nil
}
