// src\main\java\com\uednd\p2pchat\P2PChatApplication.java equivalent
package main

import (
	"fmt"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

const (
	SQL_PATH      = "chat_history.db"
	DOWNLOAD_PATH = "downloads"
)

// 应用程序主类
// 负责初始化应用程序，包括创建下载目录和启动命令行界面
func main() {
	// 捕获panic并保证程序正常退出
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(util.RED + "程序发生错误: " + fmt.Sprint(r) + util.RESET)
			fmt.Println("按回车键退出...")
			fmt.Scanln()
		}
	}()

	fmt.Println(util.CYAN + "P2P Chat System - Go Version" + util.RESET)
	fmt.Println()

	// 创建下载目录
	if !util.CreateDirectoryIfNotExists(DOWNLOAD_PATH) {
		fmt.Println(util.RED + "创建下载目录失败: " + DOWNLOAD_PATH + util.RESET)
		fmt.Println("按回车键退出...")
		fmt.Scanln()
		return
	}

	// 启动命令行界面
	controller := cli.NewCliController(SQL_PATH, DOWNLOAD_PATH)
	if controller == nil {
		fmt.Println(util.RED + "初始化失败" + util.RESET)
		fmt.Println("按回车键退出...")
		fmt.Scanln()
	}
}
