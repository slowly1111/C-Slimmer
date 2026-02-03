// Package safety 提供安全策略保护
// 确保清理操作不会删除用户重要数据
package safety

import (
	"os"
	"path/filepath"
	"strings"
)

// SafetyChecker 安全检查器
type SafetyChecker struct {
	userHome       string
	forbiddenPaths []string // 禁止扫描/删除的路径
}

// NewSafetyChecker 创建安全检查器实例
func NewSafetyChecker() *SafetyChecker {
	userHome, _ := os.UserHomeDir()

	// PRD 要求：硬编码禁区设定
	forbiddenPaths := []string{
		// 用户重要目录
		filepath.Join(userHome, "Desktop"),           // 桌面
		filepath.Join(userHome, "Documents"),         // 文档
		filepath.Join(userHome, "Downloads"),         // 下载
		filepath.Join(userHome, "Pictures"),          // 图片
		filepath.Join(userHome, "Videos"),            // 视频
		filepath.Join(userHome, "Music"),             // 音乐
		filepath.Join(userHome, "OneDrive"),          // OneDrive

		// 桌面（中文路径可能的变体）
		filepath.Join(userHome, "桌面"),
		filepath.Join(userHome, "文档"),

		// 系统核心目录
		"C:\\Program Files",
		"C:\\Program Files (x86)",
		"C:\\Windows\\System32",
		"C:\\Windows\\SysWOW64",

		// 注册表相关（虽然我们不操作注册表，但还是加入保护）
		"C:\\Windows\\registry",
	}

	return &SafetyChecker{
		userHome:       userHome,
		forbiddenPaths: forbiddenPaths,
	}
}

// IsPathSafe 检查路径是否安全（可以删除）
func (s *SafetyChecker) IsPathSafe(path string) bool {
	// 转换为绝对路径
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false // 无法解析的路径视为不安全
	}

	// 规范化路径
	absPath = filepath.Clean(absPath)
	absPathLower := strings.ToLower(absPath)

	// 检查是否在禁区内
	for _, forbidden := range s.forbiddenPaths {
		forbiddenLower := strings.ToLower(filepath.Clean(forbidden))
		
		// 检查是否是禁区路径或其子路径
		if strings.HasPrefix(absPathLower, forbiddenLower) {
			return false
		}
	}

	return true
}

// IsFileSafeToDelete 检查单个文件是否安全删除
func (s *SafetyChecker) IsFileSafeToDelete(path string) bool {
	// 首先检查路径安全性
	if !s.IsPathSafe(path) {
		return false
	}

	// 检查文件扩展名（保护重要文件类型）
	ext := strings.ToLower(filepath.Ext(path))
	protectedExtensions := []string{
		".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
		".pdf", ".txt", ".md",
		".jpg", ".jpeg", ".png", ".gif", ".bmp", ".psd",
		".mp3", ".mp4", ".avi", ".mkv", ".mov",
		".zip", ".rar", ".7z",
	}

	fileName := strings.ToLower(filepath.Base(path))
	
	// 位于安全扫描路径内的这些扩展名文件才可以删除
	// NOTE: 这里只是额外保护层，主要依靠路径保护
	
	// 检查是否是用户创建的重要文件（不在缓存目录中）
	if !s.isInCacheDirectory(path) {
		for _, protExt := range protectedExtensions {
			if ext == protExt {
				return false
			}
		}
	}

	// 特殊保护：任何名为用户文档的文件
	if strings.Contains(fileName, "desktop.ini") {
		return false
	}

	return true
}

// isInCacheDirectory 检查文件是否在缓存目录中
func (s *SafetyChecker) isInCacheDirectory(path string) bool {
	pathLower := strings.ToLower(path)
	cacheIndicators := []string{
		"cache",
		"temp",
		"tmp",
		"$recycle.bin",
		"softwaredistrubution",
		"prefetch",
	}

	for _, indicator := range cacheIndicators {
		if strings.Contains(pathLower, indicator) {
			return true
		}
	}
	return false
}

// GetForbiddenPaths 获取禁区路径列表（用于调试）
func (s *SafetyChecker) GetForbiddenPaths() []string {
	return s.forbiddenPaths
}

// IsCookieFile 检查是否是浏览器 Cookie 或登录数据文件
// PRD 要求：清理浏览器缓存时必须保留 Cookie 和 Form Data
func (s *SafetyChecker) IsCookieFile(path string) bool {
	fileName := strings.ToLower(filepath.Base(path))
	cookieIndicators := []string{
		"cookies",
		"cookie",
		"login data",
		"web data",
		"history",
		"bookmarks",
		"preferences",
		"stored passwords",
		"formhistory",
		"logins.json",
		"key4.db",
		"key3.db",
		"cert9.db",
		"cert8.db",
	}

	for _, indicator := range cookieIndicators {
		if strings.Contains(fileName, indicator) {
			return true
		}
	}

	// 检查父目录是否是登录相关目录
	pathLower := strings.ToLower(path)
	loginDirIndicators := []string{
		"login data",
		"cookies",
		"session",
	}

	for _, indicator := range loginDirIndicators {
		if strings.Contains(pathLower, indicator) {
			return true
		}
	}

	return false
}
