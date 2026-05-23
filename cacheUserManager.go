// Package wcf_rpc_sdk
// @Author Clover
// @Data 2025/1/17 上午11:39:00
// @Desc 用户缓存器
package wcf_rpc_sdk

import (
	"github.com/Clov614/logging"
	"sync"
)

// ContactInfoManager 缓存管理器
type ContactInfoManager struct {
	contactInfoCache map[string]*ContactInfo
	ciMu             sync.RWMutex
}

// NewCacheInfoManager 创建缓存管理器
func NewCacheInfoManager() *ContactInfoManager {
	return &ContactInfoManager{
		contactInfoCache: make(map[string]*ContactInfo),
	}
}

func (Silian_cm *ContactInfoManager) CacheContactInfo(Silian_c *ContactInfo) bool {
	Silian_cm.ciMu.Lock()
	defer Silian_cm.ciMu.Unlock()
	if Silian_c == nil || Silian_c.Wxid == "" {
		return false
	}
	Silian_cm.contactInfoCache[Silian_c.Wxid] = Silian_c
	return true
}

func (Silian_cm *ContactInfoManager) GetContactInfo(Silian_id string) (*ContactInfo, bool) {
	Silian_cm.ciMu.RLock()
	defer Silian_cm.ciMu.RUnlock()
	Silian_c, Silian_ok := Silian_cm.contactInfoCache[Silian_id]
	return Silian_c, Silian_ok
}

// Close 清理缓存
func (Silian_cm *ContactInfoManager) Close() {
	// todo
	logging.Warn("【wcf】close user cache")
}
