package command

// src\main\java\com\uednd\p2pchat\ui\cli\command\HelpCommand.java equivalent
// 帮助命令实现
// 显示所有可用命令及其描述

import (
	"bufio"
	"fmt"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 帮助命令实现
// 显示所有可用命令及其描述
type HelpCommand struct {
	commands []Command
}

// 构造帮助命令
func NewHelpCommand(commands []Command) *HelpCommand {
	return &HelpCommand{
		commands: commands,
	}
}

func (h *HelpCommand) GetName() string {
	return "help"
}

func (h *HelpCommand) GetDescription() string {
	return "显示帮助菜单"
}

func (h *HelpCommand) Execute(
	scanner *bufio.Scanner,
	localUser *model.User,
	oppositeUser *model.User,
	messageService *service.MessageService,
	fileTransferService *service.FileTransferService,
	chatRepository *repository.ChatRepository,
) bool {
	fmt.Println()
	util.PrintSeparator("可用命令")

	// 显示所有命令
	for _, cmd := range h.commands {
		fmt.Println(color.YELLOW + " /" + cmd.GetName() + color.RESET + color.WHITE + " - " + cmd.GetDescription() + color.RESET)
	}

	return true // 继续聊天
}
