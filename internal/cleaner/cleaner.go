// Package cleaner 提供文件清理功能
// 实现安全的文件删除，包含异常静默处理
package cleaner

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"c-slimmer/internal/safety"
)

// CleanProgress 清理进度
type CleanProgress struct {
	Current     string  `json:"current"`     // 当前清理项
	Message     string  `json:"message"`     // 进度消息
	Percent     float64 `json:"percent"`     // 进度百分比
	CleanedSize int64   `json:"cleanedSize"` // 已清理大小
}

// CleanResult 清理结果
type CleanResult struct {
	TotalCleaned int64   `json:"totalCleaned"` // 实际清理大小
	TotalSkipped int64   `json:"totalSkipped"` // 跳过的大小
	FilesCleaned int     `json:"filesCleaned"` // 清理文件数
	FilesSkipped int     `json:"filesSkipped"` // 跳过文件数
	CleanTime    float64 `json:"cleanTime"`    // 清理耗时
	Errors       []string `json:"errors"`      // 错误列表（仅用于调试）
}

// Cleaner 清理器
type Cleaner struct {
	safetyChecker *safety.SafetyChecker
	mu            sync.Mutex
	result        CleanResult
}

// NewCleaner 创建清理器实例
func NewCleaner() *Cleaner {
	return &Cleaner{
		safetyChecker: safety.NewSafetyChecker(),
		result:        CleanResult{},
	}
}

// Clean 执行清理操作
// paths: 要清理的路径列表（分号分隔）
// progressCallback: 进度回调函数
func (c *Cleaner) Clean(paths string, progressCallback func(CleanProgress)) (*CleanResult, error) {
	startTime := time.Now()
	c.result = CleanResult{}

	pathList := strings.Split(paths, ";")
	totalPaths := len(pathList)

	for i, path := range pathList {
		if path == "" {
			continue
		}

		// 发送进度回调
		if progressCallback != nil {
			progressCallback(CleanProgress{
				Current:     filepath.Base(path),
				Message:     "正在清理 " + filepath.Base(path) + "...",
				Percent:     float64(i) / float64(totalPaths) * 100,
				CleanedSize: c.result.TotalCleaned,
			})
		}

		c.cleanPath(path)
	}

	c.result.CleanTime = time.Since(startTime).Seconds()
	return &c.result, nil
}

// cleanPath 清理单个路径
func (c *Cleaner) cleanPath(path string) {
	// 安全检查
	if !c.safetyChecker.IsPathSafe(path) {
		return
	}

	// 检查路径是否存在
	info, err := os.Stat(path)
	if err != nil {
		return
	}

	if info.IsDir() {
		c.cleanDirectory(path)
	} else {
		c.cleanFile(path)
	}
}

// cleanDirectory 清理目录中的文件
func (c *Cleaner) cleanDirectory(dirPath string) {
	filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续
		}

		// 跳过目录本身
		if info.IsDir() {
			return nil
		}

		c.cleanFile(path)
		return nil
	})
}

// cleanFile 清理单个文件
func (c *Cleaner) cleanFile(filePath string) {
	// 安全检查
	if !c.safetyChecker.IsFileSafeToDelete(filePath) {
		c.mu.Lock()
		c.result.FilesSkipped++
		c.mu.Unlock()
		return
	}

	// Cookie 保护检查
	if c.safetyChecker.IsCookieFile(filePath) {
		c.mu.Lock()
		c.result.FilesSkipped++
		c.mu.Unlock()
		return
	}

	// 获取文件大小
	info, err := os.Stat(filePath)
	if err != nil {
		return
	}
	fileSize := info.Size()

	// 尝试删除文件
	// PRD 要求：遇到"文件正在被占用"直接跳过，不弹窗
	err = os.Remove(filePath)
	if err != nil {
		// 静默处理错误
		c.mu.Lock()
		c.result.FilesSkipped++
		c.result.TotalSkipped += fileSize
		// 调试用：记录错误但不展示给用户
		c.result.Errors = append(c.result.Errors, filePath+": "+err.Error())
		c.mu.Unlock()
		return
	}

	// 成功删除
	c.mu.Lock()
	c.result.FilesCleaned++
	c.result.TotalCleaned += fileSize
	c.mu.Unlock()
}

// CleanRecycleBin 清理回收站
// 使用 Windows Shell API 清空回收站
func (c *Cleaner) CleanRecycleBin() error {
	// 回收站路径（需要特殊处理）
	recycleBin := "C:\\$Recycle.Bin"
	
	// 遍历并尝试清理
	return filepath.Walk(recycleBin, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略权限错误
		}

		// 跳过根目录和系统文件夹
		if path == recycleBin {
			return nil
		}

		if !info.IsDir() {
			os.Remove(path)
		}
		return nil
	})
}
