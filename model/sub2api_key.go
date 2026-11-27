package model

// UserSub2APIKey 用户在画布中同步/启用的 Sub2API API Key 记录。
// 仅在 Enabled 为 true 时通过 AES-256-GCM 保存 Ciphertext，绝不持久化或返回明文 Key。
type UserSub2APIKey struct {
	UserID         string `json:"userId" gorm:"size:64;primaryKey"`
	KeyID          int64  `json:"keyId" gorm:"primaryKey;autoIncrement:false"`
	Name           string `json:"name" gorm:"size:191"`
	GroupID        int64  `json:"groupId"`
	GroupName      string `json:"groupName" gorm:"size:191"`
	Platform       string `json:"platform" gorm:"size:64"`
	UpstreamStatus string `json:"upstreamStatus" gorm:"size:32"`
	Enabled        bool   `json:"enabled"`
	Ciphertext     string `json:"-" gorm:"type:text"`
	ModelsJSON     string `json:"-" gorm:"type:text"`
	LastSyncedAt   string `json:"lastSyncedAt" gorm:"size:64"`
	SyncStale      bool   `json:"syncStale"`
	SyncError      string `json:"syncError" gorm:"type:text"`
	CreatedAt      string `json:"createdAt" gorm:"size:64"`
	UpdatedAt      string `json:"updatedAt" gorm:"size:64"`
}

func (UserSub2APIKey) TableName() string {
	return "user_sub2api_keys"
}

// UserSub2APIState 用户级 Sub2API 同步版本号与四类能力默认 { keyId, model } 选择。
type UserSub2APIState struct {
	UserID       string `json:"userId" gorm:"size:64;primaryKey"`
	SyncRevision int64  `json:"syncRevision"`
	DefaultsJSON string `json:"-" gorm:"type:text"`
	CreatedAt    string `json:"createdAt" gorm:"size:64"`
	UpdatedAt    string `json:"updatedAt" gorm:"size:64"`
}

func (UserSub2APIState) TableName() string {
	return "user_sub2api_states"
}

type Sub2APIDefaultItem struct {
	KeyID            int64  `json:"keyId"`
	Model            string `json:"model"`
	ReselectRequired bool   `json:"reselectRequired,omitempty"`
	InvalidReason    string `json:"invalidReason,omitempty"`
}

type Sub2APIDefaults struct {
	Image Sub2APIDefaultItem `json:"image"`
	Video Sub2APIDefaultItem `json:"video"`
	Text  Sub2APIDefaultItem `json:"text"`
	Audio Sub2APIDefaultItem `json:"audio"`
}

// Sub2APIKeyView 返回给浏览器的脱敏 API Key 元数据与模型同步状态。
type Sub2APIKeyView struct {
	ID             int64    `json:"id"`
	ChannelID      string   `json:"channelId"`
	Name           string   `json:"name"`
	GroupID        int64    `json:"groupId"`
	GroupName      string   `json:"groupName"`
	Platform       string   `json:"platform"`
	Protocol       string   `json:"protocol"`
	UpstreamStatus string   `json:"upstreamStatus"`
	Available      bool     `json:"available"`
	Enabled        bool     `json:"enabled"`
	Models         []string `json:"models"`
	AudioModels    []string `json:"audioModels"`
	LastSyncedAt   string   `json:"lastSyncedAt"`
	SyncStale      bool     `json:"syncStale"`
	SyncError      string   `json:"syncError,omitempty"`
}

type Sub2APIKeysPayload struct {
	Keys          []Sub2APIKeyView `json:"keys"`
	Defaults      Sub2APIDefaults  `json:"defaults"`
	SyncRevision  int64            `json:"syncRevision"`
	UpstreamTotal int              `json:"upstreamTotal"`
	ListSyncError string           `json:"listSyncError,omitempty"`
	StaleIgnored  bool             `json:"staleIgnored,omitempty"`
}
