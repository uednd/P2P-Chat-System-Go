// src\main\java\com\uednd\p2pchat\ui\cli\util\InputHandler.java equivalent
package util

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 输入处理类
// 用于处理用户输入，确保合法性

// 等待用户按 Enter 键继续
func WaitForEnter(scanner *bufio.Scanner, prompt string) {
	fmt.Print(util.YELLOW + prompt + util.RESET)
	scanner.Scan()
}

// 获取用户的确认 (y/n)
func GetConfirmation(scanner *bufio.Scanner, prompt string) bool {
	for {
		fmt.Print(util.YELLOW + prompt + " (y/n): " + util.RESET)
		if !scanner.Scan() {
			return false
		}
		input := strings.TrimSpace(scanner.Text())
		input = strings.ToLower(input)

		if input == "y" {
			return true
		} else if input == "n" {
			return false
		} else {
			fmt.Println(util.RED + "无效输入，请输入 'y' 或 'n'." + util.RESET)
		}
	}
}

// 获取有效输入
func GetValidInput(scanner *bufio.Scanner, fieldName string, errorMessage string) string {
	for {
		fmt.Print(util.YELLOW + " " + fieldName + ": " + util.RESET)
		if !scanner.Scan() {
			fmt.Println(util.RED + " ⚠️ 错误: " + util.YELLOW + "无法读取输入" + util.RESET)
			return ""
		}

		input := scanner.Text()
		if strings.TrimSpace(input) == "" {
			fmt.Println(util.RED + " ⚠️ 错误: " + util.YELLOW + errorMessage + util.RESET)
			continue
		}

		return input
	}
}
