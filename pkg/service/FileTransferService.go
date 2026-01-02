// src\main\java\com\uednd\p2pchat\service\FileTransferService.java equivalent
package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/UE-DND/P2P-Chat-System-Go/pkg/model"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/network"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/repository"
	"github.com/UE-DND/P2P-Chat-System-Go/pkg/util"
)

// 文件传输服务类，负责发送和接收文件
type FileTransferService struct {
	networkManager   *network.NetworkManager
	chatRepo         *repository.ChatRepository
	localUsername    string
	oppositeUsername string
	downloadPath     string
}

const (
	// 最大文件大小：1GB
	MAX_FILE_SIZE = 1024 * 1024 * 1024
)

// 构造函数
func NewFileTransferService(
    networkManager *network.NetworkManager,
    chatRepo *repository.ChatRepository,
    localUsername string,
    oppositeUsername string,
    downloadPath string,
) (*FileTransferService, error) {
    // 确保下载目录存在
    if !util.CreateDirectoryIfNotExists(downloadPath) {
        return nil, fmt.Errorf("无法创建下载目录: %s", downloadPath)
    }

    return &FileTransferService{
        networkManager:   networkManager,
        chatRepo:         chatRepo,
        localUsername:    localUsername,
        oppositeUsername: oppositeUsername,
        downloadPath:     downloadPath,
    }, nil
}

func (fts *FileTransferService) GetDownloadPath() string {
    return fts.downloadPath
}

// 检查消息是否是文件类型
func IsFileMessage(message string) bool {
    if message == "" {
        return false
    }
    return len(message) >= 5 && message[:5] == "FILE:"
}

// 从文件创建 FileInfo 对象
func (fts *FileTransferService) createFileInfo(filePath string) (*model.FileInfo, error) {
    // 打开文件
    file, err := os.Open(filePath)
    if err != nil {
        return nil, fmt.Errorf("无法打开文件: %v", err)
    }
    defer file.Close()

    // 获取文件信息
    fileInfo, err := file.Stat()
    if err != nil {
        return nil, fmt.Errorf("无法获取文件信息: %v", err)
    }

    // 检查文件大小
    fileSize := fileInfo.Size()
    if fileSize > MAX_FILE_SIZE {
        return nil, fmt.Errorf("文件大小超过1GB，无法处理: %s", fileInfo.Name())
    }

    // 读取文件内容到字节数组
    fileData := make([]byte, fileSize)
    bytesRead, err := io.ReadFull(file, fileData)
    if err != nil {
        return nil, fmt.Errorf("读取文件失败: %v", err)
    }
    if int64(bytesRead) < fileSize {
        return nil, fmt.Errorf("无法完全读取文件: %s", fileInfo.Name())
    }

    // 创建并返回 FileInfo 对象
    return model.NewFileInfo(
        fileInfo.Name(),
        fileSize,
        fileData,
        fts.localUsername,
        fts.oppositeUsername,
    ), nil
}

// 发送文件
func (fts *FileTransferService) SendFile(ctx context.Context, filePath string) error {
    // 检查网络连接
    if !fts.networkManager.IsConnected() {
        return errors.New("未连接到对方，无法发送文件")
    }

    // 获取文件信息
    fileInfo, err := os.Stat(filePath)
    if err != nil {
        return fmt.Errorf("文件不存在: %v", err)
    }

    // 发送文件前先发送文件标识
    fileIdentifier := "FILE:" + fileInfo.Name()
    if err := fts.networkManager.SendTextMessage(ctx, fileIdentifier); err != nil {
        return fmt.Errorf("发送文件标识失败: %v", err)
    }

    // 创建文件信息对象
    fileInfoObj, err := fts.createFileInfo(filePath)
    if err != nil {
        return fmt.Errorf("创建文件信息失败: %v", err)
    }

    // 发送文件数据
    if err := fts.networkManager.SendFile(ctx, fileInfoObj); err != nil {
        return fmt.Errorf("发送文件数据失败: %v", err)
    }

    // 保存消息记录
    message := model.NewFileMessage(
        fts.localUsername,
        fts.oppositeUsername,
        "发送文件: "+fileInfo.Name(),
        filePath,
    )
    if err := fts.chatRepo.SaveMessage(message); err != nil {
        return fmt.Errorf("保存消息记录失败: %v", err)
    }

    fmt.Printf("文件发送成功: %s (%d 字节)\n", fileInfo.Name(), fileInfo.Size())
    return nil
}

// 接收文件
func (fts *FileTransferService) ReceiveFile(ctx context.Context) (string, error) {
    // 检查网络连接
    if !fts.networkManager.IsConnected() {
        return "", errors.New("未连接到对方，无法接收文件")
    }

    // 接收文件对象
    fileObj, err := fts.networkManager.ReceiveFile(ctx)
    if err != nil {
        return "", fmt.Errorf("接收文件失败: %v", err)
    }

    // 类型断言，转换为 FileInfo
    fileInfo, ok := fileObj.(*model.FileInfo)
    if !ok {
        return "", errors.New("接收到的对象不是 FileInfo 类型")
    }

    fileName := fileInfo.GetFileName()
    fileData := fileInfo.GetFileData()
    fileSize := fileInfo.GetFileSize()

    // 拼接文件保存路径
    filePath := filepath.Join(fts.downloadPath, fileName)

    // 写入文件
    if err := os.WriteFile(filePath, fileData, 0644); err != nil {
        return "", fmt.Errorf("保存文件失败: %v", err)
    }

    // 保存消息记录
    message := model.NewFileMessage(
        fts.oppositeUsername,
        fts.localUsername,
        "接收文件: "+fileName,
        filePath,
    )
    if err := fts.chatRepo.SaveMessage(message); err != nil {
        return "", fmt.Errorf("保存消息记录失败: %v", err)
    }

    fmt.Printf("文件接收成功: %s (%d 字节)\n", fileName, fileSize)
    return filePath, nil
}