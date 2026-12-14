package static

import (
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ResourceOptimizer 资源优化器
type ResourceOptimizer struct {
	// 是否启用压缩
	EnableCompression bool
	// 是否启用文件指纹
	EnableFingerprinting bool
	// 是否启用CSS/JS压缩
	EnableMinification bool
	// 压缩级别
	CompressionLevel int
}

// OptimizationResult 优化结果
type OptimizationResult struct {
	OriginalSize   int64             `json:"original_size"`
	OptimizedSize  int64             `json:"optimized_size"`
	CompressionRatio float64         `json:"compression_ratio"`
	Fingerprint    string            `json:"fingerprint"`
	OptimizedFiles map[string]string `json:"optimized_files"`
	ProcessingTime time.Duration     `json:"processing_time"`
}

// NewResourceOptimizer 创建新的资源优化器
func NewResourceOptimizer() *ResourceOptimizer {
	return &ResourceOptimizer{
		EnableCompression:    true,
		EnableFingerprinting: true,
		EnableMinification:   true,
		CompressionLevel:     gzip.BestCompression,
	}
}

// OptimizeCSS 优化CSS文件
func (ro *ResourceOptimizer) OptimizeCSS(content []byte) ([]byte, error) {
	if !ro.EnableMinification {
		return content, nil
	}

	cssContent := string(content)
	
	// 移除注释
	commentRegex := regexp.MustCompile(`/\*[\s\S]*?\*/`)
	cssContent = commentRegex.ReplaceAllString(cssContent, "")
	
	// 移除多余的空白字符
	whitespaceRegex := regexp.MustCompile(`\s+`)
	cssContent = whitespaceRegex.ReplaceAllString(cssContent, " ")
	
	// 移除分号前的空格
	semicolonRegex := regexp.MustCompile(`\s*;\s*`)
	cssContent = semicolonRegex.ReplaceAllString(cssContent, ";")
	
	// 移除花括号周围的空格
	braceRegex := regexp.MustCompile(`\s*{\s*`)
	cssContent = braceRegex.ReplaceAllString(cssContent, "{")
	
	braceCloseRegex := regexp.MustCompile(`\s*}\s*`)
	cssContent = braceCloseRegex.ReplaceAllString(cssContent, "}")
	
	// 移除冒号后的空格
	colonRegex := regexp.MustCompile(`:\s+`)
	cssContent = colonRegex.ReplaceAllString(cssContent, ":")
	
	// 移除逗号后多余的空格
	commaRegex := regexp.MustCompile(`,\s+`)
	cssContent = commaRegex.ReplaceAllString(cssContent, ",")
	
	return []byte(strings.TrimSpace(cssContent)), nil
}

// OptimizeJS 优化JavaScript文件
func (ro *ResourceOptimizer) OptimizeJS(content []byte) ([]byte, error) {
	if !ro.EnableMinification {
		return content, nil
	}

	jsContent := string(content)
	
	// 移除单行注释（简单版本，不处理字符串中的//）
	singleCommentRegex := regexp.MustCompile(`//.*$`)
	lines := strings.Split(jsContent, "\n")
	var cleanLines []string
	
	for _, line := range lines {
		// 简单检查：如果行中有引号，跳过注释移除
		if strings.Contains(line, `"`) || strings.Contains(line, `'`) {
			cleanLines = append(cleanLines, line)
		} else {
			cleanLine := singleCommentRegex.ReplaceAllString(line, "")
			cleanLines = append(cleanLines, cleanLine)
		}
	}
	jsContent = strings.Join(cleanLines, "\n")
	
	// 移除多行注释
	multiCommentRegex := regexp.MustCompile(`/\*[\s\S]*?\*/`)
	jsContent = multiCommentRegex.ReplaceAllString(jsContent, "")
	
	// 移除多余的空白行
	emptyLineRegex := regexp.MustCompile(`\n\s*\n`)
	jsContent = emptyLineRegex.ReplaceAllString(jsContent, "\n")
	
	// 移除行首行尾空白
	lines = strings.Split(jsContent, "\n")
	cleanLines = make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			cleanLines = append(cleanLines, trimmed)
		}
	}
	
	return []byte(strings.Join(cleanLines, "\n")), nil
}

// CompressContent 压缩内容
func (ro *ResourceOptimizer) CompressContent(content []byte) ([]byte, error) {
	if !ro.EnableCompression {
		return content, nil
	}

	var buf bytes.Buffer
	writer, err := gzip.NewWriterLevel(&buf, ro.CompressionLevel)
	if err != nil {
		return nil, fmt.Errorf("创建gzip写入器失败: %v", err)
	}

	_, err = writer.Write(content)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("压缩内容失败: %v", err)
	}

	err = writer.Close()
	if err != nil {
		return nil, fmt.Errorf("关闭gzip写入器失败: %v", err)
	}

	return buf.Bytes(), nil
}

// GenerateFingerprint 生成文件指纹
func (ro *ResourceOptimizer) GenerateFingerprint(content []byte) string {
	if !ro.EnableFingerprinting {
		return ""
	}

	hash := md5.Sum(content)
	return fmt.Sprintf("%x", hash)[:8] // 使用前8位作为指纹
}

// OptimizeFile 优化单个文件
func (ro *ResourceOptimizer) OptimizeFile(filename string, content []byte) (*OptimizationResult, error) {
	startTime := time.Now()
	
	result := &OptimizationResult{
		OriginalSize:   int64(len(content)),
		OptimizedFiles: make(map[string]string),
	}

	var optimizedContent []byte
	var err error

	// 根据文件类型进行优化
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".css":
		optimizedContent, err = ro.OptimizeCSS(content)
	case ".js":
		optimizedContent, err = ro.OptimizeJS(content)
	default:
		optimizedContent = content
	}

	if err != nil {
		return nil, fmt.Errorf("优化文件失败: %v", err)
	}

	// 生成指纹
	fingerprint := ro.GenerateFingerprint(optimizedContent)
	result.Fingerprint = fingerprint

	// 压缩内容
	if ro.EnableCompression {
		compressedContent, err := ro.CompressContent(optimizedContent)
		if err != nil {
			return nil, fmt.Errorf("压缩文件失败: %v", err)
		}
		
		// 如果压缩后更小，使用压缩版本
		if len(compressedContent) < len(optimizedContent) {
			result.OptimizedFiles[filename+".gz"] = string(compressedContent)
			result.OptimizedSize = int64(len(compressedContent))
		} else {
			result.OptimizedSize = int64(len(optimizedContent))
		}
	} else {
		result.OptimizedSize = int64(len(optimizedContent))
	}

	// 保存优化后的内容
	result.OptimizedFiles[filename] = string(optimizedContent)

	// 计算压缩比
	if result.OriginalSize > 0 {
		result.CompressionRatio = float64(result.OptimizedSize) / float64(result.OriginalSize)
	}

	result.ProcessingTime = time.Since(startTime)
	return result, nil
}

// OptimizeAllFiles 优化所有静态文件
func (ro *ResourceOptimizer) OptimizeAllFiles() (*OptimizationResult, error) {
	startTime := time.Now()
	
	files, err := ListEmbeddedFiles()
	if err != nil {
		return nil, fmt.Errorf("列出嵌入文件失败: %v", err)
	}

	totalResult := &OptimizationResult{
		OptimizedFiles: make(map[string]string),
	}

	for _, file := range files {
		// 只处理web目录下的CSS和JS文件
		if !strings.HasPrefix(file, "web/") {
			continue
		}
		
		ext := strings.ToLower(filepath.Ext(file))
		if ext != ".css" && ext != ".js" {
			continue
		}

		content, err := GetEmbeddedFile(file)
		if err != nil {
			continue // 跳过无法读取的文件
		}

		fileResult, err := ro.OptimizeFile(file, content)
		if err != nil {
			continue // 跳过优化失败的文件
		}

		// 累加结果
		totalResult.OriginalSize += fileResult.OriginalSize
		totalResult.OptimizedSize += fileResult.OptimizedSize
		
		// 合并优化后的文件
		for filename, content := range fileResult.OptimizedFiles {
			totalResult.OptimizedFiles[filename] = content
		}
	}

	// 计算总体压缩比
	if totalResult.OriginalSize > 0 {
		totalResult.CompressionRatio = float64(totalResult.OptimizedSize) / float64(totalResult.OriginalSize)
	}

	totalResult.ProcessingTime = time.Since(startTime)
	return totalResult, nil
}

// GetOptimizationStats 获取优化统计信息
func (ro *ResourceOptimizer) GetOptimizationStats() map[string]interface{} {
	return map[string]interface{}{
		"compression_enabled":    ro.EnableCompression,
		"fingerprinting_enabled": ro.EnableFingerprinting,
		"minification_enabled":   ro.EnableMinification,
		"compression_level":      ro.CompressionLevel,
		"supported_formats":      []string{".css", ".js"},
		"optimization_features": []string{
			"CSS压缩",
			"JavaScript压缩", 
			"Gzip压缩",
			"文件指纹生成",
			"注释移除",
			"空白字符优化",
		},
	}
}

// ValidateContent 验证内容是否可以安全优化
func (ro *ResourceOptimizer) ValidateContent(filename string, content []byte) error {
	ext := strings.ToLower(filepath.Ext(filename))
	
	switch ext {
	case ".css":
		// 检查CSS语法的基本有效性
		cssContent := string(content)
		openBraces := strings.Count(cssContent, "{")
		closeBraces := strings.Count(cssContent, "}")
		if openBraces != closeBraces {
			return fmt.Errorf("CSS文件语法错误：花括号不匹配")
		}
		
	case ".js":
		// 检查JavaScript的基本语法
		jsContent := string(content)
		
		// 简单检查：确保没有未闭合的字符串
		singleQuotes := strings.Count(jsContent, "'")
		doubleQuotes := strings.Count(jsContent, `"`)
		
		// 这是一个非常简单的检查，实际应用中可能需要更复杂的语法分析
		if singleQuotes%2 != 0 {
			return fmt.Errorf("JavaScript文件可能存在未闭合的单引号")
		}
		if doubleQuotes%2 != 0 {
			return fmt.Errorf("JavaScript文件可能存在未闭合的双引号")
		}
	}
	
	return nil
}

// DecompressContent 解压缩内容
func DecompressContent(compressedContent []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(compressedContent))
	if err != nil {
		return nil, fmt.Errorf("创建gzip读取器失败: %v", err)
	}
	defer reader.Close()

	var buf bytes.Buffer
	_, err = io.Copy(&buf, reader)
	if err != nil {
		return nil, fmt.Errorf("解压缩内容失败: %v", err)
	}

	return buf.Bytes(), nil
}