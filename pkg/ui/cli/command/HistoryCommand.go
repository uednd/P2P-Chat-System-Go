package command

// src\main\java\com\uednd\p2pchat\ui\cli\command\HistoryCommand.java equivalent
// 历史命令实现
// 用于显示聊天历史

import (
	"bufio"
	"context"
	"fmt"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

type HistoryCommand struct{}

func NewHistoryCommand() *HistoryCommand {
	return &HistoryCommand{}
}

func (h *HistoryCommand) GetName() string {
	return "history"
}

func (h *HistoryCommand) GetDescription() string {
	return "显示历史消息"
}

func (h *HistoryCommand) Execute(
	scanner *bufio.Scanner,
	localUser *model.User,
	oppositeUser *model.User,
	messageService *service.MessageService,
	fileTransferService *service.FileTransferService,
	chatRepository *repository.ChatRepository,
) bool {
	ctx := context.Background()
	history, err := messageService.GetChatHistory(ctx)

	if err != nil {
		fmt.Println(color.RED + "加载对话历史失败: " + err.Error() + color.RESET)
		return true
	}

	if len(history) == 0 {
		fmt.Println(color.CYAN + "暂无对话记录。" + color.RESET)
	} else {
		// 显示历史消息
		for _, message := range history {
			if message.GetSender() == localUser.GetUsername() {
				fmt.Println(color.GREEN + "你: " + color.WHITE + message.GetContent() + color.RESET)
			} else {
				fmt.Println(color.YELLOW + message.GetSender() + ": " + color.WHITE + message.GetContent() + color.RESET)
			}
		}
	}

	return true // 继续聊天
}
