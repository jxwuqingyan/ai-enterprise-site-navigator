package handlers

import (
	"time"

	"enterprise-site-navigator/internal/middleware"
	"enterprise-site-navigator/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// 全局验证器实例
var validate = validator.New()

// Login 管理员登录处理器
func Login(c *fiber.Ctx) error {
	// 获取客户端IP
	clientIP := c.IP()
	
	// 检查IP是否被锁定
	if locked, lockedUntil := middleware.IsIPLocked(clientIP); locked {
		remainingTime := time.Until(lockedUntil)
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "ACCOUNT_LOCKED",
				"message":   "账户已被锁定，请稍后再试",
				"details": fiber.Map{
					"locked_until":    lockedUntil.Format(time.RFC3339),
					"remaining_time":  int(remainingTime.Seconds()),
				},
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 解析请求体
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "INVALID_REQUEST",
				"message":   "请求格式无效",
				"details":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 验证请求数据
	if err := validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "VALIDATION_ERROR",
				"message":   "数据验证失败",
				"details":   formatValidationErrors(err),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 验证密码
	if !middleware.ValidatePassword(req.Password) {
		// 记录登录失败
		middleware.RecordLoginAttempt(clientIP, false)
		
		// 记录审计日志
		middleware.LogAuthAction(c, "LOGIN_FAILED", "密码错误")
		
		// 获取剩余尝试次数
		remainingAttempts := middleware.GetRemainingAttempts(clientIP)
		
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "INVALID_CREDENTIALS",
				"message":   "密码错误",
				"details": fiber.Map{
					"remaining_attempts": remainingAttempts,
				},
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 生成JWT令牌
	token, expires, err := middleware.GenerateJWT()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "TOKEN_GENERATION_ERROR",
				"message":   "令牌生成失败",
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 记录登录成功
	middleware.RecordLoginAttempt(clientIP, true)
	
	// 记录审计日志
	middleware.LogAuthAction(c, models.AuditActionLogin, "管理员登录成功")
	
	// 设置JWT Cookie（可选，提供额外的令牌存储方式）
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    token,
		Expires:  time.Unix(expires, 0),
		HTTPOnly: true,                    // 防止XSS攻击
		Secure:   c.Protocol() == "https", // 仅在HTTPS下发送
		SameSite: "Strict",                // 防止CSRF攻击
	})
	
	// 返回登录成功响应
	return c.JSON(fiber.Map{
		"success": true,
		"data": models.LoginResponse{
			Token:   token,
			Expires: expires,
		},
	})
}

// Logout 管理员登出处理器
func Logout(c *fiber.Ctx) error {
	// 记录审计日志
	middleware.LogAuthAction(c, models.AuditActionLogout, "管理员登出")
	
	// 清除JWT Cookie
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour), // 设置为过去时间以删除cookie
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Strict",
	})
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "登出成功",
		},
	})
}

// RefreshToken 刷新JWT令牌处理器
func RefreshToken(c *fiber.Ctx) error {
	// 从上下文中获取当前JWT令牌
	token := c.Locals("jwt")
	if token == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "UNAUTHORIZED",
				"message":   "未找到有效令牌",
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 生成新的JWT令牌
	newToken, expires, err := middleware.GenerateJWT()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "TOKEN_GENERATION_ERROR",
				"message":   "令牌刷新失败",
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 更新JWT Cookie
	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    newToken,
		Expires:  time.Unix(expires, 0),
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Strict",
	})
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": models.LoginResponse{
			Token:   newToken,
			Expires: expires,
		},
	})
}

// CheckAuth 检查认证状态处理器
func CheckAuth(c *fiber.Ctx) error {
	// 如果能到达这里，说明JWT中间件已经验证了令牌
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"authenticated": true,
			"role":          "admin",
		},
	})
}

// ChangePassword 修改密码处理器
func ChangePassword(c *fiber.Ctx) error {
	// 解析请求体
	var req struct {
		CurrentPassword string `json:"current_password" validate:"required,min=6"`
		NewPassword     string `json:"new_password" validate:"required,min=6"`
	}
	
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "INVALID_REQUEST",
				"message":   "请求格式无效",
				"details":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 验证请求数据
	if err := validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "VALIDATION_ERROR",
				"message":   "数据验证失败",
				"details":   formatValidationErrors(err),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 验证当前密码
	if !middleware.ValidatePassword(req.CurrentPassword) {
		// 记录审计日志
		middleware.LogAuthAction(c, "PASSWORD_CHANGE_FAILED", "当前密码错误")
		
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "INVALID_CURRENT_PASSWORD",
				"message":   "当前密码错误",
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 更新密码
	if err := middleware.UpdatePassword(req.NewPassword); err != nil {
		// 记录审计日志
		middleware.LogAuthAction(c, "PASSWORD_CHANGE_FAILED", "密码更新失败: "+err.Error())
		
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"error": fiber.Map{
				"code":      "PASSWORD_UPDATE_ERROR",
				"message":   "密码更新失败",
				"details":   err.Error(),
				"timestamp": time.Now().Format(time.RFC3339),
			},
		})
	}
	
	// 记录审计日志
	middleware.LogAuthAction(c, "PASSWORD_CHANGED", "管理员密码修改成功")
	
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"message": "密码修改成功",
		},
	})
}

// GetLoginStatus 获取登录状态信息处理器
func GetLoginStatus(c *fiber.Ctx) error {
	clientIP := c.IP()
	
	// 检查是否被锁定
	locked, lockedUntil := middleware.IsIPLocked(clientIP)
	remainingAttempts := middleware.GetRemainingAttempts(clientIP)
	
	response := fiber.Map{
		"success": true,
		"data": fiber.Map{
			"locked":             locked,
			"remaining_attempts": remainingAttempts,
		},
	}
	
	if locked {
		response["data"].(fiber.Map)["locked_until"] = lockedUntil.Format(time.RFC3339)
		response["data"].(fiber.Map)["remaining_time"] = int(time.Until(lockedUntil).Seconds())
	}
	
	return c.JSON(response)
}

// formatValidationErrors 格式化验证错误信息
func formatValidationErrors(err error) []fiber.Map {
	var errors []fiber.Map
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			var message string
			switch e.Tag() {
			case "required":
				message = e.Field() + "字段是必需的"
			case "min":
				message = e.Field() + "字段长度不能少于" + e.Param() + "个字符"
			case "max":
				message = e.Field() + "字段长度不能超过" + e.Param() + "个字符"
			case "email":
				message = e.Field() + "字段必须是有效的邮箱地址"
			case "url":
				message = e.Field() + "字段必须是有效的URL"
			case "hexcolor":
				message = e.Field() + "字段必须是有效的十六进制颜色值"
			default:
				message = e.Field() + "字段验证失败"
			}
			
			errors = append(errors, fiber.Map{
				"field":   e.Field(),
				"tag":     e.Tag(),
				"value":   e.Value(),
				"message": message,
			})
		}
	}
	
	return errors
}