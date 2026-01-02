// src\main\java\com\uednd\p2pchat\ui\cli\util\MenuDisplay.java equivalent
package util

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 菜单显示工具类
// 用于显示菜单和分隔线

// 清空控制台
func ClearScreen() {
	// 打印 50个空行
	for i := 0; i < 50; i++ {
		fmt.Println()
	}

	// 将光标移到左上角
	fmt.Print("\033[H")
}

// 清空当前行并将光标移动到行首
func ClearCurrentLine() {
	// \r 回车，80个空格，再回车
	fmt.Print("\r" + strings.Repeat(" ", 80) + "\r")
}

// 打印分隔线
func PrintSeparator(title string) {
	totalWidth := 60 // 统一宽度
	line := "━"

	// 如果标题为空，则打印统一宽度的分隔线
	if title == "" || strings.TrimSpace(title) == "" {
		fmt.Println(util.CYAN + strings.Repeat(line, totalWidth) + util.RESET)
		return
	}

	// 计算标题的实际长度：减去颜色代码
	re := regexp.MustCompile(`\x1B\[[;\d]*m`)
	plainTitle := re.ReplaceAllString(title, "")
	titleLength := len([]rune(plainTitle)) // 使用 rune 来正确处理中文

	len := totalWidth - titleLength - 2 // 标题两侧各一个空格

	// 计算左右分割线的长度
	leftLen := len / 2
	rightLen := len - leftLen

	separator := util.CYAN +
		strings.Repeat(line, leftLen) +
		" " +
		util.YELLOW + util.BOLD +
		title +
		util.RESET +
		util.CYAN +
		" " +
		strings.Repeat(line, rightLen) +
		util.RESET

	fmt.Println(separator)
}
