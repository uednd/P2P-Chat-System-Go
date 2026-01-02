// src\main\java\com\uednd\p2pchat\ui\cli\command\FileCommand.java equivalent
package command

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/service"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 文件命令实现
// 用于发送文件
type FileCommand struct{}

func NewFileCommand() *FileCommand {
	return &FileCommand{}
}

func (f *FileCommand) GetName() string {
	return "file"
}

func (f *FileCommand) GetDescription() string {
	return "发送文件"
}

func (f *FileCommand) Execute(
	scanner *bufio.Scanner,
	localUser *model.User,
	oppositeUser *model.User,
	messageService *service.MessageService,
	fileTransferService *service.FileTransferService,
	chatRepository *repository.ChatRepository,
) bool {
	fmt.Println(color.YELLOW + "请输入要发送的文件路径: " + color.RESET)
	if !scanner.Scan() {
		return true
	}
	filePath := strings.TrimSpace(scanner.Text())

	// 如果文件路径为空，则返回true继续聊天
	if filePath == "" {
		fmt.Println(color.RED + "文件路径不能为空。" + color.RESET)
		return true
	}

	// 如果文件不存在或不是有效文件，则返回true继续聊天
	fileInfo, err := os.Stat(filePath)
	if err != nil || fileInfo.IsDir() {
		fmt.Println(color.RED + "文件不存在或不是有效文件: " + filePath + color.RESET)
		return true
	}

	// 确认发送
	confirm := util.GetConfirmation(scanner, "确定要发送文件 \""+fileInfo.Name()+"\" 吗?")

	if !confirm {
		fmt.Println(color.YELLOW + "文件发送已取消。" + color.RESET)
		return true
	}

	fmt.Println(color.CYAN + "正在发送文件..." + color.RESET)
	ctx := context.Background()
	err = fileTransferService.SendFile(ctx, filePath)
	if err != nil {
		fmt.Println(color.RED + "发送文件失败: " + err.Error() + color.RESET)
	} else {
		fmt.Println(color.GREEN + "文件已成功发送!" + color.RESET)
	}

	return true // 继续聊天
}
