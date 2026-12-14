package services

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"enterprise-site-navigator/internal/models"
)

// SearchState 搜索状态结构体
type SearchState struct {
	SessionID    string                 `json:"session_id"`    // 会话ID
	Query        string                 `json:"query"`         // 当前搜索查询
	CategoryID   uint                   `json:"category_id"`   // 当前选中的分类ID
	Filters      *models.SearchFilters  `json:"filters"`       // 当前过滤条件
	Results      []models.Site          `json:"results"`       // 当前搜索结果
	Meta         *models.PaginationMeta `json:"meta"`          // 分页信息
	LastUpdated  time.Time              `json:"last_updated"`  // 最后更新时间
	IsActive     bool                   `json:"is_active"`     // 是否激活状态
}

// SearchStateService 搜索状态服务接口
type SearchStateService interface {
	// 状态管理
	CreateSession(sessionID string) *SearchState
	GetSession(sessionID string) (*SearchState, bool)
	UpdateSession(sessionID string, state *SearchState) error
	DeleteSession(sessionID string) error
	
	// 搜索状态操作
	SetQuery(sessionID string, query string) error
	SetCategoryFilter(sessionID string, categoryID uint) error
	SetFilters(sessionID string, filters *models.SearchFilters) error
	SetResults(sessionID string, results []models.Site, meta *models.PaginationMeta) error
	
	// 状态查询
	GetCurrentQuery(sessionID string) (string, error)
	GetCurrentCategory(sessionID string) (uint, error)
	GetCurrentFilters(sessionID string) (*models.SearchFilters, error)
	GetCurrentResults(sessionID string) ([]models.Site, *models.PaginationMeta, error)
	
	// 会话管理
	CleanupExpiredSessions() int
	GetActiveSessionCount() int
	GetSessionStats() map[string]interface{}
}

// searchStateServiceImpl 搜索状态服务实现
type searchStateServiceImpl struct {
	sessions    map[string]*SearchState // 会话存储
	mutex       sync.RWMutex            // 读写锁
	sessionTTL  time.Duration           // 会话生存时间
}

// NewSearchStateService 创建新的搜索状态服务实例
func NewSearchStateService(sessionTTL time.Duration) SearchStateService {
	if sessionTTL <= 0 {
		sessionTTL = 30 * time.Minute // 默认30分钟
	}

	service := &searchStateServiceImpl{
		sessions:   make(map[string]*SearchState),
		sessionTTL: sessionTTL,
	}

	// 启动清理协程
	go service.cleanupRoutine()

	return service
}

// CreateSession 创建新的搜索会话
func (s *searchStateServiceImpl) CreateSession(sessionID string) *SearchState {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	state := &SearchState{
		SessionID:   sessionID,
		Query:       "",
		CategoryID:  0,
		Filters:     &models.SearchFilters{},
		Results:     []models.Site{},
		Meta:        &models.PaginationMeta{},
		LastUpdated: time.Now(),
		IsActive:    true,
	}

	s.sessions[sessionID] = state
	return state
}

// GetSession 获取搜索会话
func (s *searchStateServiceImpl) GetSession(sessionID string) (*SearchState, bool) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return nil, false
	}

	// 检查是否过期
	if time.Since(state.LastUpdated) > s.sessionTTL {
		// 异步删除过期会话
		go func() {
			s.mutex.Lock()
			delete(s.sessions, sessionID)
			s.mutex.Unlock()
		}()
		return nil, false
	}

	return state, true
}

// UpdateSession 更新搜索会话
func (s *searchStateServiceImpl) UpdateSession(sessionID string, state *SearchState) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.sessions[sessionID]; !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	state.SessionID = sessionID
	state.LastUpdated = time.Now()
	s.sessions[sessionID] = state

	return nil
}

// DeleteSession 删除搜索会话
func (s *searchStateServiceImpl) DeleteSession(sessionID string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if _, exists := s.sessions[sessionID]; !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	delete(s.sessions, sessionID)
	return nil
}

// SetQuery 设置搜索查询
func (s *searchStateServiceImpl) SetQuery(sessionID string, query string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	state.Query = query
	state.LastUpdated = time.Now()

	return nil
}

// SetCategoryFilter 设置分类过滤
func (s *searchStateServiceImpl) SetCategoryFilter(sessionID string, categoryID uint) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	state.CategoryID = categoryID
	state.LastUpdated = time.Now()

	return nil
}

// SetFilters 设置过滤条件
func (s *searchStateServiceImpl) SetFilters(sessionID string, filters *models.SearchFilters) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	state.Filters = filters
	state.LastUpdated = time.Now()

	return nil
}

// SetResults 设置搜索结果
func (s *searchStateServiceImpl) SetResults(sessionID string, results []models.Site, meta *models.PaginationMeta) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return fmt.Errorf("会话不存在: %s", sessionID)
	}

	state.Results = results
	state.Meta = meta
	state.LastUpdated = time.Now()

	return nil
}

// GetCurrentQuery 获取当前搜索查询
func (s *searchStateServiceImpl) GetCurrentQuery(sessionID string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return "", fmt.Errorf("会话不存在: %s", sessionID)
	}

	return state.Query, nil
}

// GetCurrentCategory 获取当前分类过滤
func (s *searchStateServiceImpl) GetCurrentCategory(sessionID string) (uint, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return 0, fmt.Errorf("会话不存在: %s", sessionID)
	}

	return state.CategoryID, nil
}

// GetCurrentFilters 获取当前过滤条件
func (s *searchStateServiceImpl) GetCurrentFilters(sessionID string) (*models.SearchFilters, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("会话不存在: %s", sessionID)
	}

	return state.Filters, nil
}

// GetCurrentResults 获取当前搜索结果
func (s *searchStateServiceImpl) GetCurrentResults(sessionID string) ([]models.Site, *models.PaginationMeta, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return nil, nil, fmt.Errorf("会话不存在: %s", sessionID)
	}

	return state.Results, state.Meta, nil
}

// CleanupExpiredSessions 清理过期会话
func (s *searchStateServiceImpl) CleanupExpiredSessions() int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	now := time.Now()
	expiredSessions := make([]string, 0)

	for sessionID, state := range s.sessions {
		if now.Sub(state.LastUpdated) > s.sessionTTL {
			expiredSessions = append(expiredSessions, sessionID)
		}
	}

	for _, sessionID := range expiredSessions {
		delete(s.sessions, sessionID)
	}

	return len(expiredSessions)
}

// GetActiveSessionCount 获取活跃会话数量
func (s *searchStateServiceImpl) GetActiveSessionCount() int {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return len(s.sessions)
}

// GetSessionStats 获取会话统计信息
func (s *searchStateServiceImpl) GetSessionStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	stats := map[string]interface{}{
		"total_sessions": len(s.sessions),
		"session_ttl":    int(s.sessionTTL.Seconds()),
	}

	// 统计活跃会话数
	now := time.Now()
	activeCount := 0
	for _, state := range s.sessions {
		if now.Sub(state.LastUpdated) <= s.sessionTTL {
			activeCount++
		}
	}
	stats["active_sessions"] = activeCount

	return stats
}

// cleanupRoutine 清理协程
func (s *searchStateServiceImpl) cleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute) // 每5分钟清理一次
	defer ticker.Stop()

	for range ticker.C {
		s.CleanupExpiredSessions()
	}
}

// ExportSession 导出会话状态（用于调试或持久化）
func (s *searchStateServiceImpl) ExportSession(sessionID string) (string, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	state, exists := s.sessions[sessionID]
	if !exists {
		return "", fmt.Errorf("会话不存在: %s", sessionID)
	}

	data, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("序列化会话状态失败: %v", err)
	}

	return string(data), nil
}

// ImportSession 导入会话状态
func (s *searchStateServiceImpl) ImportSession(sessionID string, stateJSON string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	var state SearchState
	if err := json.Unmarshal([]byte(stateJSON), &state); err != nil {
		return fmt.Errorf("反序列化会话状态失败: %v", err)
	}

	state.SessionID = sessionID
	state.LastUpdated = time.Now()
	s.sessions[sessionID] = &state

	return nil
}

// 全局搜索状态服务实例
var globalSearchStateService SearchStateService
var searchStateOnce sync.Once

// GetGlobalSearchStateService 获取全局搜索状态服务实例
func GetGlobalSearchStateService() SearchStateService {
	searchStateOnce.Do(func() {
		globalSearchStateService = NewSearchStateService(30 * time.Minute)
	})
	return globalSearchStateService
}