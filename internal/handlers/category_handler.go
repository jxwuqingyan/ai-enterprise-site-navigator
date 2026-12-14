package handlers

import (
	"fmt"
	"strconv"

	"enterprise-site-navigator/internal/models"
	"enterprise-site-navigator/internal/services"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// CategoryHandler 分类处理器
type CategoryHandler struct {
	categoryService services.CategoryService
	validator       *validator.Validate
}

// NewCategoryHandler 创建新的分类处理器
func NewCategoryHandler(categoryService services.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		categoryService: categoryService,
		validator:       validator.New(),
	}
}

// GetAllCategories 获取所有分类
func (h *CategoryHandler) GetAllCategories(c *fiber.Ctx) error {
	categories, err := h.categoryService.GetAllCategories()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取分类列表失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// GetCategoriesWithSites 获取包含站点信息的分类列表
func (h *CategoryHandler) GetCategoriesWithSites(c *fiber.Ctx) error {
	categories, err := h.categoryService.GetCategoriesWithSites()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取分类和站点信息失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// GetCategoryByID 根据ID获取分类
func (h *CategoryHandler) GetCategoryByID(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	category, err := h.categoryService.GetCategoryByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    category,
	})
}

// GetCategoryWithSites 获取指定分类及其站点信息
func (h *CategoryHandler) GetCategoryWithSites(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	category, err := h.categoryService.GetCategoryWithSites(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    category,
	})
}

// CreateCategory 创建新分类
func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	var categoryRequest struct {
		Name  string `json:"name" validate:"required,min=1,max=50"`
		Color string `json:"color" validate:"required,hexcolor"`
		Icon  string `json:"icon" validate:"required,min=1,max=50"`
	}
	
	if err := c.BodyParser(&categoryRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证数据
	if err := h.validator.Struct(&categoryRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 创建分类对象
	category := models.Category{
		Name:  categoryRequest.Name,
		Color: categoryRequest.Color,
		Icon:  categoryRequest.Icon,
	}

	if err := h.categoryService.CreateCategory(&category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    category,
		"message": "分类创建成功",
	})
}

// UpdateCategory 更新分类
func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	var categoryRequest struct {
		Name  string `json:"name" validate:"required,min=1,max=50"`
		Color string `json:"color" validate:"required,hexcolor"`
		Icon  string `json:"icon" validate:"required,min=1,max=50"`
	}

	if err := c.BodyParser(&categoryRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证数据
	if err := h.validator.Struct(&categoryRequest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 创建分类对象
	category := models.Category{
		Name:  categoryRequest.Name,
		Color: categoryRequest.Color,
		Icon:  categoryRequest.Icon,
	}

	if err := h.categoryService.UpdateCategory(uint(id), &category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    category,
		"message": "分类更新成功",
	})
}

// DeleteCategory 删除分类
func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	if err := h.categoryService.DeleteCategory(uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "分类删除成功",
	})
}

// ReorderCategories 重新排序分类
func (h *CategoryHandler) ReorderCategories(c *fiber.Ctx) error {
	var request models.ReorderCategoriesRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	if err := h.categoryService.ReorderCategories(request.Orders); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "分类排序更新成功",
	})
}

// GetDefaultCategory 获取默认分类
func (h *CategoryHandler) GetDefaultCategory(c *fiber.Ctx) error {
	category, err := h.categoryService.GetDefaultCategory()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取默认分类失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    category,
	})
}

// SetDefaultCategory 设置默认分类
func (h *CategoryHandler) SetDefaultCategory(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	if err := h.categoryService.SetDefaultCategory(uint(id)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "默认分类设置成功",
	})
}

// SearchCategories 搜索分类
func (h *CategoryHandler) SearchCategories(c *fiber.Ctx) error {
	searchTerm := c.Query("query", "")

	categories, err := h.categoryService.SearchCategories(searchTerm)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "搜索分类失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// GetCategoryStats 获取分类统计信息
func (h *CategoryHandler) GetCategoryStats(c *fiber.Ctx) error {
	totalCount, err := h.categoryService.GetCategoryCount()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取分类总数失败: " + err.Error(),
		})
	}

	categoryStats, err := h.categoryService.GetCategoryStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取分类统计失败: " + err.Error(),
		})
	}

	stats := fiber.Map{
		"total_categories": totalCount,
		"category_stats":   categoryStats,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// ValidateCategoryName 验证分类名称唯一性
func (h *CategoryHandler) ValidateCategoryName(c *fiber.Ctx) error {
	var request struct {
		Name      string `json:"name" validate:"required,min=1,max=50"`
		ExcludeID uint   `json:"exclude_id,omitempty"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	err := h.categoryService.ValidateCategoryName(request.Name, request.ExcludeID)
	if err != nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
			"valid":   false,
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"valid":   true,
		"message": "分类名称可用",
	})
}

// GetCategoriesWithActiveSitesOnly 获取只包含激活站点的分类列表
func (h *CategoryHandler) GetCategoriesWithActiveSitesOnly(c *fiber.Ctx) error {
	categories, err := h.categoryService.GetCategoriesWithActiveSitesOnly()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error":   "获取分类和激活站点信息失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// GetCategoriesByIDs 根据ID列表获取分类
func (h *CategoryHandler) GetCategoriesByIDs(c *fiber.Ctx) error {
	var request struct {
		IDs []uint `json:"ids" validate:"required,min=1"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	categories, err := h.categoryService.GetCategoriesByIDs(request.IDs)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    categories,
	})
}

// UpdateCategoryOrder 更新单个分类的排序
func (h *CategoryHandler) UpdateCategoryOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "无效的分类ID",
		})
	}

	var request struct {
		Order int `json:"order" validate:"min=0"`
	}

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	if err := h.categoryService.UpdateCategoryOrder(uint(id), request.Order); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "分类排序更新成功",
	})
}

// BatchDeleteCategories 批量删除分类
func (h *CategoryHandler) BatchDeleteCategories(c *fiber.Ctx) error {
	var request models.BatchDeleteRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证请求数据
	if err := h.validator.Struct(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "数据验证失败: " + err.Error(),
		})
	}

	// 批量删除分类
	successCount := 0
	var errors []string

	for _, id := range request.IDs {
		if err := h.categoryService.DeleteCategory(id); err != nil {
			errors = append(errors, fmt.Sprintf("分类ID %d: %s", id, err.Error()))
		} else {
			successCount++
		}
	}

	result := models.BatchOperationResult{
		TotalItems:   len(request.IDs),
		SuccessItems: successCount,
		FailedItems:  len(request.IDs) - successCount,
		Errors:       errors,
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "批量删除分类操作完成",
		"data":    result,
	})
}

// BatchCreateCategories 批量创建分类
func (h *CategoryHandler) BatchCreateCategories(c *fiber.Ctx) error {
	var categories []models.Category
	if err := c.BodyParser(&categories); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error":   "请求数据格式错误: " + err.Error(),
		})
	}

	// 验证每个分类数据
	for i, category := range categories {
		if err := h.validator.Struct(&category); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   fmt.Sprintf("分类 %d 数据验证失败: %s", i+1, err.Error()),
			})
		}
	}

	// 批量创建分类
	successCount := 0
	var errors []string

	for i, category := range categories {
		if err := h.categoryService.CreateCategory(&category); err != nil {
			errors = append(errors, fmt.Sprintf("分类 %d (%s): %s", i+1, category.Name, err.Error()))
		} else {
			successCount++
		}
	}

	result := models.BatchOperationResult{
		TotalItems:   len(categories),
		SuccessItems: successCount,
		FailedItems:  len(categories) - successCount,
		Errors:       errors,
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "批量创建分类操作完成",
		"data":    result,
	})
}