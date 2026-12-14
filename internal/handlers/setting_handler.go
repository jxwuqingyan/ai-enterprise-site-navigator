package handlers

import (
	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/gofiber/fiber/v2"
)

// SettingHandler 站点全局配置处理器
type SettingHandler struct {
	settingService services.SettingService
}

// NewSettingHandler 创建站点配置处理器
func NewSettingHandler(settingService services.SettingService) *SettingHandler {
	return &SettingHandler{settingService: settingService}
}

// GetPublicSetting 获取前台展示所需的站点配置（公开）
// @Summary 获取站点配置
// @Description 返回前台所需的站点名称、logo、页脚、备案号、主色等配置
// @Tags 配置
// @Produce json
// @Success 200 {object} models.APIResponse{data=models.SystemSetting}
// @Router /api/v1/settings [get]
func (h *SettingHandler) GetPublicSetting(c *fiber.Ctx) error {
	setting, err := h.settingService.GetSetting()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeDatabaseError,
				Message: "获取站点配置失败",
			},
		})
	}

	return c.JSON(models.APIResponse{Success: true, Data: setting})
}

// UpdateSetting 更新站点配置（需要认证）
// @Summary 更新站点配置
// @Description 更新站点名称、logo、页脚、备案号、主色等配置
// @Tags 配置
// @Accept json
// @Produce json
// @Success 200 {object} models.APIResponse{data=models.SystemSetting}
// @Router /api/v1/admin/settings [put]
// @Security BearerAuth
func (h *SettingHandler) UpdateSetting(c *fiber.Ctx) error {
	var req models.SystemSettingUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeInvalidRequest,
				Message: "请求参数格式错误",
			},
		})
	}

	setting, err := h.settingService.UpdateSetting(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.APIResponse{
			Success: false,
			Error: &models.APIError{
				Code:    models.ErrorCodeValidation,
				Message: err.Error(),
			},
		})
	}

	return c.JSON(models.APIResponse{Success: true, Data: setting})
}
