// src\main\java\com\uednd\p2pchat\ui\cli\CliController.java equivalent
package cli

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/network"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/ui/cli/util"
	color "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
	netutil "github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 命令行界面类
// 负责与用户交互，包括显示主菜单、接收模式、发送模式等
type CliController struct {
	scanner        *bufio.Scanner
	chatRepository *repository.ChatRepository
	networkManager *network.NetworkManager
	localUser      *model.User
	sqlPath        string
	downloadPath   string
}

// 构造函数
func NewCliController(sqlPath string, downloadPath string) *CliController {
	scanner := bufio.NewScanner(os.Stdin)

	// 获取用户自定义端口
	userDefinedPort := getPortFromUser(scanner)

	// 清屏
	util.ClearScreen()

	// 创建网络对象
	networkManager := network.NewNetworkManager(userDefinedPort)

	// 初始化数据库
	chatRepository := repository.NewChatRepository(sqlPath)
	err := chatRepository.InitDatabase()
	if err != nil {
		fmt.Println(color.RED + "初始化数据库失败: " + err.Error() + color.RESET)
		return nil
	}

	// 获取本地主机名
	hostname := getLocalHostname(userDefinedPort)

	// 设置本地用户信息
	localUser := setupLocalUser(hostname, networkManager, chatRepository)
	if localUser == nil {
		fmt.Println(color.RED + "设置本地用户失败" + color.RESET)
		return nil
	}

	// 打印IP和端口信息
	fmt.Println(color.GREEN + "你好, " + color.BOLD + hostname + color.RESET + color.GREEN + "!" + color.RESET)
	fmt.Println(color.GREEN + "你的IP地址为: " + color.BOLD + localUser.GetIpAddress() + color.RESET + color.GREEN + ", 端口号: " + color.BOLD + strconv.Itoa(localUser.GetPort()) + color.RESET)

	cc := &CliController{
		scanner:        scanner,
		chatRepository: chatRepository,
		networkManager: networkManager,
		localUser:      localUser,
		sqlPath:        sqlPath,
		downloadPath:   downloadPath,
	}

	// 显示主菜单
	cc.showMainMenu()

	// 关闭资源
	cc.closeResources()

	return cc
}

// 获取本机主机名
func getLocalHostname(userDefinedPort int) string {
	hostname := netutil.GetHostname()
	if hostname == "" || hostname == "localhost" {
		hostname = "User-" + strconv.Itoa(userDefinedPort)
		fmt.Println(color.YELLOW + "无法获取主机名，使用默认名称: " + hostname + color.RESET)
	}
	return hostname
}

// 获取用户自定义端口
func getPortFromUser(scanner *bufio.Scanner) int {
	const DEFAULT_PORT = 11451

	for {
		fmt.Print(color.YELLOW + "请输入自定义端口号 (回车使用默认端口 " + strconv.Itoa(DEFAULT_PORT) + "): " + color.RESET)
		if !scanner.Scan() {
			return DEFAULT_PORT
		}

		portStr := strings.TrimSpace(scanner.Text())
		if portStr == "" {
			return DEFAULT_PORT
		}

		port, err := strconv.Atoi(portStr)
		if err != nil {
			fmt.Println(color.RED + "无效的输入。请输入一个数字。" + color.RESET)
			continue
		}

		// 使用网络基础工具检查端口状态
		status := netutil.CheckPort(port)
		switch status {
		case netutil.AVAILABLE:
			return port
		case netutil.IN_USE:
			fmt.Printf(color.RED+"端口 %d 已被占用。请选择其他端口。"+color.RESET+"\n", port)
		case netutil.INVALID_RANGE:
			fmt.Println(color.RED + "无效的端口号。请输入 1-65535 之间的数字。" + color.RESET)
		}
	}
}

// 设置本地用户信息
func setupLocalUser(hostname string, networkManager *network.NetworkManager, chatRepository *repository.ChatRepository) *model.User {
	// 获取本地IP地址
	localIP := netutil.GetLocalIpAddress()

	// 创建本地用户对象
	localUser := model.NewUser(hostname, localIP, networkManager.GetPort())

	// 保存用户信息到数据库
	err := chatRepository.SaveUser(localUser)
	if err != nil {
		fmt.Println(color.RED + "保存用户信息失败: " + err.Error() + color.RESET)
		return nil
	}

	return localUser
}

// 显示主菜单
func (cc *CliController) showMainMenu() {
	running := true

	for running {
		util.PrintSeparator("P2P Chat")
		fmt.Println()
		fmt.Println("  " + color.YELLOW + "[" + color.GREEN + "1" + color.YELLOW + "]" + color.WHITE + " 📡 发送模式" + color.RESET)
		fmt.Println("  " + color.YELLOW + "[" + color.GREEN + "2" + color.YELLOW + "]" + color.WHITE + " 📥 接收模式" + color.RESET)
		fmt.Println("  " + color.YELLOW + "[" + color.RED + "3" + color.YELLOW + "]" + color.WHITE + " 🚪 退出程序" + color.RESET)
		fmt.Println()
		util.PrintSeparator("")
		fmt.Println()
		fmt.Print(color.YELLOW + " 请选择操作 " + color.GREEN + color.BOLD + "(1-3)" + color.RESET + color.YELLOW + ": " + color.RESET)

		if !cc.scanner.Scan() {
			break
		}

		choice := strings.TrimSpace(cc.scanner.Text())

		switch choice {
		case "1":
			util.ClearScreen()
			cc.sendMode()
		case "2":
			util.ClearScreen()
			cc.receiveMode()
		case "3":
			running = false
			fmt.Println(color.CYAN + "正在退出..." + color.RESET)
		default:
			fmt.Println(color.RED + "无效的选择，请重试。" + color.RESET)
			time.Sleep(2 * time.Second)
			util.ClearScreen()
		}
	}
}

// 接收模式菜单
func (cc *CliController) receiveMode() {
	util.PrintSeparator("📥 接收模式")
	fmt.Println("  " + color.YELLOW + "[" + color.GREEN + "1" + color.YELLOW + "]" + color.WHITE + " 💬 等待连接" + color.RESET)
	fmt.Println("  " + color.YELLOW + "[" + color.GREEN + "2" + color.YELLOW + "]" + color.WHITE + " ↩️  返回主菜单" + color.RESET)
	fmt.Println()
	fmt.Print(color.YELLOW + " 请选择操作 " + color.GREEN + color.BOLD + "[1-2]" + color.RESET + color.YELLOW + ": " + color.RESET)

	if !cc.scanner.Scan() {
		util.ClearScreen()
		return
	}

	choice := strings.TrimSpace(cc.scanner.Text())

	switch choice {
	case "1":
		cc.receiveMessageMode()
	case "2":
		util.ClearScreen()
		return
	default:
		fmt.Println(color.RED + "无效的选择，请重试。" + color.RESET)
	}
}

// 发送模式
func (cc *CliController) sendMode() {
	util.PrintSeparator("📡 发送模式")

	// 创建 ConnectionHandler 对象
	connectionHandler := NewConnectionHandler(cc.scanner, cc.networkManager, cc.localUser)

	// 建立连接后握手，返回对方用户对象
	oppositeUser := connectionHandler.EstablishConnection()

	// 连接或握手失败
	if oppositeUser == nil {
		util.ClearScreen()
		return
	}

	// 创建并聊天会话实例
	chatSession := NewChatSession(
		cc.scanner,
		cc.networkManager,
		cc.chatRepository,
		cc.localUser,
		oppositeUser,
		cc.downloadPath,
	)

	// 启动会话实例
	chatSession.Start()
}

// 接收消息模式
func (cc *CliController) receiveMessageMode() {
	fmt.Println(color.YELLOW + "⏳ 正在等待对方连接，请稍候 (超时时间: 30秒)..." + color.RESET)

	// 在当前端口启动服务器，设置超时时间为30秒
	err := cc.networkManager.StartServer(30000)
	if err != nil {
		fmt.Println(color.RED + "启动服务器失败: " + err.Error() + color.RESET)
		return
	}

	defer cc.networkManager.CloseConnection()

	// 等待客户端连接
	err = cc.networkManager.WaitForConnection()
	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "超时") {
			fmt.Println(color.RED + "等待连接超时。" + color.RESET)
		} else {
			fmt.Println(color.RED + "连接错误: " + err.Error() + color.RESET)
		}
		return
	}

	// 客户端已连接，接收握手信息
	oppositeUsername, err := cc.networkManager.ReceiveHandshakeMessage()
	if err != nil || oppositeUsername == "" {
		fmt.Println(color.RED + "握手失败：未能获取到对方用户名。" + color.RESET)
		cc.networkManager.CloseConnection()
		return
	}

	// 向客户端发送本地用户名
	err = cc.networkManager.SendHandshakeMessage(cc.localUser.GetUsername())
	if err != nil {
		fmt.Println(color.RED + "发送握手消息失败: " + err.Error() + color.RESET)
		cc.networkManager.CloseConnection()
		return
	}

	// 创建对方用户对象
	oppositeUserIP := cc.networkManager.GetConnectedClientIp()
	oppositeUserPort := cc.networkManager.GetConnectedClientPort()
	oppositeUser := model.NewUser(oppositeUsername, oppositeUserIP, oppositeUserPort)

	// 显示连接成功信息
	util.ClearScreen()
	fmt.Println(color.GREEN + oppositeUsername + " 已连接！" + color.RESET)

	// 创建聊天会话
	chatSession := NewChatSession(
		cc.scanner,
		cc.networkManager,
		cc.chatRepository,
		cc.localUser,
		oppositeUser,
		cc.downloadPath,
	)

	// 启动聊天会话
	chatSession.Start()
}

// 关闭资源
func (cc *CliController) closeResources() {
	if cc.networkManager != nil {
		cc.networkManager.Shutdown()
	}

	if cc.chatRepository != nil {
		cc.chatRepository.CloseConnection()
	}
}
