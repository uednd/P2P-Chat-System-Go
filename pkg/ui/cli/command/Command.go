// src\main\java\com\uednd\p2pchat\ui\cli\command\Command.java equivalent
package command

import (
	"bufio"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
)

// 命令接口
// 所有聊天命令都实现此接口
type Command interface {
	// 获取命令名称（不包含"/"前缀）
	GetName() string

	// 获取命令描述，用于帮助菜单显示
	GetDescription() string

	// 执行命令
	// 如果继续聊天则返回 true，否则返回 false
	Execute(
		scanner *bufio.Scanner,
		localUser *model.User,
		oppositeUser *model.User,
		messageService *service.MessageService,
		fileTransferService *service.FileTransferService,
		chatRepository *repository.ChatRepository,
	) bool
}
