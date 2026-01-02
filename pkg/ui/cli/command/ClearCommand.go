package command

// src\main\java\com\uednd\p2pchat\ui\cli\command\ClearCommand.java equivalent
// 清除命令实现
// 用于删除聊天记录

import (
	"bufio"
	"fmt"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

type ClearCommand struct{}

func NewClearCommand() *ClearCommand {
	return &ClearCommand{}
}

func (c *ClearCommand) GetName() string {
	return "clear"
}

func (c *ClearCommand) GetDescription() string {
	return "删除聊天记录"
}

func (c *ClearCommand) Execute(
	scanner *bufio.Scanner,
	localUser *model.User,
	oppositeUser *model.User,
	messageService *service.MessageService,
	fileTransferService *service.FileTransferService,
	chatRepository *repository.ChatRepository,
) bool {
	// 获取确认
	fmt.Println(color.YELLOW + "此操作将清空与 " + oppositeUser.GetUsername() + " 的所有聊天记录。" + color.RESET)
	confirm := util.GetConfirmation(scanner, "确定要清空聊天记录吗?")

	if !confirm {
		fmt.Println(color.YELLOW + "操作已取消。" + color.RESET)
		return true
	}

	// 清除聊天记录
	err := chatRepository.ClearChatHistory(localUser.GetUsername(), oppositeUser.GetUsername())
	if err != nil {
		fmt.Println(color.RED + "删除聊天记录失败: " + err.Error() + color.RESET)
		return true
	}

	fmt.Println(color.GREEN + "聊天记录已清空。" + color.RESET)

	// 清屏并打印分隔符
	util.ClearScreen()
	util.PrintSeparator("与 " + oppositeUser.GetUsername() + " 对话")
	fmt.Println(color.YELLOW + " (输入 /help 查看可用命令)" + color.RESET)
	util.PrintSeparator("")

	return true // 继续聊天
}
