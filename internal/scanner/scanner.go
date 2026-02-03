// Package scanner 提供 C 盘垃圾文件扫描功能
// 扫描目标包括：系统临时文件、浏览器缓存、Windows 更新残留、系统错误报告等
package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ScanItem 表示单个扫描项目
type ScanItem struct {
	ID          string `json:"id"`          // 唯一标识符
	Name        string `json:"name"`        // 显示名称（中文）
	Description string `json:"description"` // 描述说明
	Path        string `json:"path"`        // 文件/目录路径
	Size        int64  `json:"size"`        // 占用空间（字节）
	Count       int    `json:"count"`       // 文件数量
	Category    string `json:"category"`    // 分类
	Selected    bool   `json:"selected"`    // 是否默认选中
	Safe        bool   `json:"safe"`        // 是否安全删除
}

// ScanResult 扫描结果汇总
type ScanResult struct {
	Items      []ScanItem `json:"items"`      // 扫描项目列表
	TotalSize  int64      `json:"totalSize"`  // 总可释放空间
	TotalCount int        `json:"totalCount"` // 总文件数量
	ScanTime   float64    `json:"scanTime"`   // 扫描耗时（秒）
}

// ScanProgress 扫描进度回调
type ScanProgress struct {
	Current string  `json:"current"` // 当前扫描项
	Message string  `json:"message"` // 进度消息
	Percent float64 `json:"percent"` // 进度百分比
}

// Scanner 扫描器结构体
type Scanner struct {
	userHome     string
	tempPath     string
	progressChan chan ScanProgress
	mu           sync.Mutex
	results      []ScanItem
}

// NewScanner 创建新的扫描器实例
func NewScanner() *Scanner {
	userHome, _ := os.UserHomeDir()
	tempPath := os.Getenv("TEMP")
	if tempPath == "" {
		tempPath = os.Getenv("TMP")
	}
	return &Scanner{
		userHome: userHome,
		tempPath: tempPath,
		results:  make([]ScanItem, 0),
	}
}

// Scan 执行完整扫描
func (s *Scanner) Scan(progressCallback func(ScanProgress)) (*ScanResult, error) {
	startTime := time.Now()
	s.results = make([]ScanItem, 0)

	// 定义扫描任务
	scanTasks := []struct {
		id       string
		name     string
		desc     string
		category string
		scanFunc func() (int64, int, []string)
		selected bool
	}{
		{
			id:       "system_temp",
			name:     "系统运行时产生的废弃文件",
			desc:     "Windows 临时目录中的过期文件",
			category: "system",
			scanFunc: s.scanSystemTemp,
			selected: true,
		},
		{
			id:       "user_temp",
			name:     "用户临时文件",
			desc:     "应用程序产生的临时数据",
			category: "system",
			scanFunc: s.scanUserTemp,
			selected: true,
		},
		{
			id:       "windows_update",
			name:     "Windows 系统更新残留安装包",
			desc:     "已安装更新的旧版本文件",
			category: "system",
			scanFunc: s.scanWindowsUpdate,
			selected: true,
		},
		{
			id:       "error_report",
			name:     "系统错误报告与日志",
			desc:     "Windows 错误转储和报告文件",
			category: "system",
			scanFunc: s.scanErrorReports,
			selected: true,
		},
		{
			id:       "browser_cache",
			name:     "上网产生的临时图片/视频缓存",
			desc:     "浏览器缓存文件（保留 Cookie 和登录信息）",
			category: "browser",
			scanFunc: s.scanBrowserCache,
			selected: true,
		},
		{
			id:       "recycle_bin",
			name:     "回收站",
			desc:     "已删除但未清空的文件",
			category: "recycle",
			scanFunc: s.scanRecycleBin,
			selected: false, // PRD：回收站默认不勾选
		},
	}

	totalTasks := len(scanTasks)
	for i, task := range scanTasks {
		// 发送进度回调
		if progressCallback != nil {
			progressCallback(ScanProgress{
				Current: task.name,
				Message: "正在探测 " + task.name + "...",
				Percent: float64(i) / float64(totalTasks) * 100,
			})
		}

		size, count, paths := task.scanFunc()
		if size > 0 || count > 0 {
			item := ScanItem{
				ID:          task.id,
				Name:        task.name,
				Description: task.desc,
				Path:        strings.Join(paths, ";"),
				Size:        size,
				Count:       count,
				Category:    task.category,
				Selected:    task.selected,
				Safe:        true,
			}
			s.mu.Lock()
			s.results = append(s.results, item)
			s.mu.Unlock()
		}
	}

	// 计算结果
	result := &ScanResult{
		Items:    s.results,
		ScanTime: time.Since(startTime).Seconds(),
	}

	for _, item := range s.results {
		if item.Selected {
			result.TotalSize += item.Size
		}
		result.TotalCount += item.Count
	}

	return result, nil
}

// scanSystemTemp 扫描系统临时目录
func (s *Scanner) scanSystemTemp() (int64, int, []string) {
	winTemp := filepath.Join(os.Getenv("WINDIR"), "Temp")
	size, count := s.calculateDirSize(winTemp)
	return size, count, []string{winTemp}
}

// scanUserTemp 扫描用户临时目录
func (s *Scanner) scanUserTemp() (int64, int, []string) {
	if s.tempPath == "" {
		return 0, 0, nil
	}
	size, count := s.calculateDirSize(s.tempPath)
	return size, count, []string{s.tempPath}
}

// scanWindowsUpdate 扫描 Windows 更新残留
func (s *Scanner) scanWindowsUpdate() (int64, int, []string) {
	paths := []string{
		filepath.Join(os.Getenv("WINDIR"), "SoftwareDistribution", "Download"),
	}
	var totalSize int64
	var totalCount int
	validPaths := make([]string, 0)

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			size, count := s.calculateDirSize(p)
			totalSize += size
			totalCount += count
			validPaths = append(validPaths, p)
		}
	}
	return totalSize, totalCount, validPaths
}

// scanErrorReports 扫描错误报告
func (s *Scanner) scanErrorReports() (int64, int, []string) {
	paths := []string{
		filepath.Join(s.userHome, "AppData", "Local", "CrashDumps"),
		filepath.Join(os.Getenv("WINDIR"), "Minidump"),
		filepath.Join(s.userHome, "AppData", "Local", "Microsoft", "Windows", "WER"),
	}
	var totalSize int64
	var totalCount int
	validPaths := make([]string, 0)

	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			size, count := s.calculateDirSize(p)
			totalSize += size
			totalCount += count
			validPaths = append(validPaths, p)
		}
	}
	return totalSize, totalCount, validPaths
}

// scanBrowserCache 扫描浏览器缓存（排除 Cookie）
func (s *Scanner) scanBrowserCache() (int64, int, []string) {
	var totalSize int64
	var totalCount int
	validPaths := make([]string, 0)

	// Chrome 缓存路径（排除 Cookie 和登录数据）
	chromeCachePaths := []string{
		filepath.Join(s.userHome, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Cache"),
		filepath.Join(s.userHome, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "Code Cache"),
		filepath.Join(s.userHome, "AppData", "Local", "Google", "Chrome", "User Data", "Default", "GPUCache"),
	}

	// Edge 缓存路径
	edgeCachePaths := []string{
		filepath.Join(s.userHome, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Cache"),
		filepath.Join(s.userHome, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "Code Cache"),
		filepath.Join(s.userHome, "AppData", "Local", "Microsoft", "Edge", "User Data", "Default", "GPUCache"),
	}

	// Firefox 缓存路径
	firefoxProfilePath := filepath.Join(s.userHome, "AppData", "Local", "Mozilla", "Firefox", "Profiles")
	if profiles, err := filepath.Glob(filepath.Join(firefoxProfilePath, "*", "cache2")); err == nil {
		for _, p := range profiles {
			if _, err := os.Stat(p); err == nil {
				size, count := s.calculateDirSize(p)
				totalSize += size
				totalCount += count
				validPaths = append(validPaths, p)
			}
		}
	}

	allPaths := append(chromeCachePaths, edgeCachePaths...)
	for _, p := range allPaths {
		if _, err := os.Stat(p); err == nil {
			size, count := s.calculateDirSize(p)
			totalSize += size
			totalCount += count
			validPaths = append(validPaths, p)
		}
	}

	return totalSize, totalCount, validPaths
}

// scanRecycleBin 扫描回收站
func (s *Scanner) scanRecycleBin() (int64, int, []string) {
	// Windows 回收站路径
	recycleBin := "C:\\$Recycle.Bin"
	size, count := s.calculateDirSize(recycleBin)
	return size, count, []string{recycleBin}
}

// calculateDirSize 计算目录大小和文件数量
func (s *Scanner) calculateDirSize(path string) (int64, int) {
	var totalSize int64
	var fileCount int

	filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // 忽略错误，继续扫描
		}
		if !info.IsDir() {
			totalSize += info.Size()
			fileCount++
		}
		return nil
	})

	return totalSize, fileCount
}
