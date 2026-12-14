package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"enterprise-site-navigator/config"
	"enterprise-site-navigator/internal/models"

	"github.com/gofiber/fiber/v2"
)

// 上传限制与允许的图片类型
const (
	maxUploadSize = 2 * 1024 * 1024 // 单文件 2MB
	uploadURLPath  = "/uploads"
	allowedSuffixes = ".png,.jpg,.jpeg,.svg,.webp,.ico"
)

// UploadHandler 文件上传处理器（当前仅用于品牌资源：logo / favicon）
type UploadHandler struct{}

// NewUploadHandler 创建上传处理器
func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

// UploadBranding 上传品牌资源（logo 或 favicon）
// @Summary 上传 logo / favicon
// @Description 上传站点 logo 或 favicon，返回可直接访问的 URL。文件保存至 UPLOAD_DIR 目录
// @Tags 配置
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "图片文件"
// @Param kind formData string false "资源类型：logo 或 favicon，默认 logo"
// @Success 200 {object} models.APIResponse{data=map[string]string}
// @Router /api/v1/admin/upload [post]
// @Security BearerAuth
func (h *UploadHandler) UploadBranding(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeInvalidRequest,
				Message: "未接收到上传文件",
			},
		})
	}

	if file.Size <= 0 || file.Size > maxUploadSize {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeValidation,
				Message: "文件大小需在 2MB 以内",
			},
		})
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isAllowedImageExt(ext) {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeValidation,
				Message: "仅支持 PNG / JPG / SVG / WEBP / ICO 格式",
			},
		})
	}

	kind := strings.ToLower(strings.TrimSpace(c.FormValue("kind", "logo")))
	if kind != "logo" && kind != "favicon" && kind != "site-icon" {
		kind = "logo"
	}

	uploadDir := config.AppConfig.UploadDir
	// 品牌资源与站点图标分目录存放，便于备份与清理
	subDir := "branding"
	if kind == "site-icon" {
		subDir = "sites"
	}
	brandDir := filepath.Join(uploadDir, subDir)
	if err := os.MkdirAll(brandDir, 0o755); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeInternalError,
				Message: "创建上传目录失败",
			},
		})
	}

	// 文件名带时间戳与随机串，避免浏览器缓存旧图与同名覆盖
	filename := fmt.Sprintf("%s_%s_%s%s", kind, time.Now().Format("20060102"), randomHex(4), ext)
	savePath := filepath.Join(brandDir, filename)
	if err := c.SaveFile(file, savePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeInternalError,
				Message: "保存文件失败",
			},
		})
	}

	url := fmt.Sprintf("%s/%s/%s", uploadURLPath, subDir, filename)
	return c.JSON(models.APIResponse{
		Success: true,
		Data: fiber.Map{
			"url":      url,
			"filename": filename,
			"size":     file.Size,
		},
	})
}

// DeleteBranding 删除已上传的品牌资源，避免废弃图片堆积
// @Summary 删除品牌资源
// @Description 根据上传返回的相对路径删除文件，仅允许删除 branding 目录下的文件
// @Tags 配置
// @Param url query string true "相对路径，例如 /uploads/branding/logo_xxx.png"
// @Success 200 {object} models.APIResponse
// @Router /api/v1/admin/upload [delete]
// @Security BearerAuth
func (h *UploadHandler) DeleteBranding(c *fiber.Ctx) error {
	rawURL := strings.TrimSpace(c.Query("url"))

	// 仅允许删除上传目录下的两类资源，防止路径穿越
	subDir := ""
	for _, candidate := range []string{"branding", "sites"} {
		if strings.HasPrefix(rawURL, uploadURLPath+"/"+candidate+"/") {
			subDir = candidate
			break
		}
	}
	if subDir == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeValidation,
				Message: "非法的文件路径",
			},
		})
	}

	name := filepath.Base(rawURL)
	target := filepath.Join(config.AppConfig.UploadDir, subDir, name)
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeInternalError,
				Message: "删除文件失败",
			},
		})
	}

	return c.JSON(models.APIResponse{Success: true})
}

// isAllowedImageExt 校验图片扩展名
func isAllowedImageExt(ext string) bool {
	for _, allowed := range strings.Split(allowedSuffixes, ",") {
		if ext == allowed {
			return true
		}
	}
	return false
}

// randomHex 生成指定字节数的随机十六进制串
func randomHex(n int) string {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
