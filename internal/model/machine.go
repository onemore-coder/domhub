package model

import "time"

// Machine SSH 主机（证书部署目标引用的主机资源）。
// 把 SSH 连接信息从「每个证书的部署目标」里解耦出来：
// 同一台机器可被多张证书的部署目标复用，凭证只存一份（整体 AES-GCM 加密）。
type Machine struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:128;not null" json:"name"`
	Host     string `gorm:"size:255;not null" json:"host"`
	Port     int    `gorm:"default:22" json:"port"`
	User     string `gorm:"size:64;not null" json:"user"`
	AuthType string `gorm:"size:16;default:password" json:"auth_type"` // password | private_key
	// 登录凭证 JSON 整体加密：{"password":"...","private_key":"..."}
	SecretEnc string `gorm:"type:text" json:"-"`
	// host key 指纹（SHA256 base64）：首次连接成功后记录，之后变更则拒绝连接（防中间人）
	HostKeyFP string `gorm:"size:128" json:"host_key_fp"`
	Status    string `gorm:"size:16;default:never" json:"status"` // never | ok | failed
	LastMessage  string     `gorm:"size:1023" json:"last_message"`
	LastTestedAt *time.Time `json:"last_tested_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Machine) TableName() string { return "machines" }

// 主机状态常量。
const (
	MachineNever   = "never"
	MachineOK      = "ok"
	MachineFailed  = "failed"
	MachineAuthPwd = "password"
	MachineAuthKey = "private_key"
)
