package model

import "time"

// 证书部署目标类型。
const (
	DeployAliyunCDN  = "aliyun_cdn"  // 阿里云 CDN 域名绑定上传证书
	DeployTencentCDN = "tencent_cdn" // 腾讯云 CDN 域名绑定上传证书
	DeploySSHHost    = "ssh_host"    // SSH 推送到 Nginx 主机
)

// CertDeploy 证书部署目标（证书部署三期）。
// 一个证书可配置多个部署目标；签发/续期成功后自动执行全部目标（OnIssued 钩子），
// 也可手动触发。SSH 类型的敏感字段（密码/私钥）单独加密存储在 SecretEnc。
type CertDeploy struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	CertID uint   `gorm:"index;not null" json:"cert_id"` // 关联 issued_certs
	Type   string `gorm:"size:32;not null" json:"type"`  // aliyun_cdn | tencent_cdn | ssh_host
	Name   string `gorm:"size:128" json:"name"`          // 展示名
	// CDN 类型：目标厂商云账号（SSH 类型为 0）
	AccountID uint `gorm:"default:0" json:"account_id"`
	// SSH 类型：引用主机资源（新式）；0 表示旧式内联配置（config.host，兼容保留）
	MachineID uint `gorm:"index;default:0" json:"machine_id"`
	// 非敏感配置 JSON：
	//   CDN: {"domain":"cdn.example.com"}
	//   SSH 新式: {"cert_path":"...","key_path":"...","reload_cmd":"..."}
	//   SSH 旧式（兼容）: {"host":"1.2.3.4","port":22,"user":"root","cert_path":"...","key_path":"...","reload_cmd":"..."}
	Config string `gorm:"type:text" json:"config"`
	// SSH 旧式内联凭证（新式凭证存 machines.SecretEnc）；整体 AES-GCM 加密
	SecretEnc string `gorm:"type:text" json:"-"`
	Status    string `gorm:"size:16;default:never" json:"status"` // never | success | failed
	LastMessage string     `gorm:"size:1023" json:"last_message"`
	LastDeployedAt *time.Time `json:"last_deployed_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// 非持久化：列表展示用（服务层回填）
	MachineName string `gorm:"-" json:"machine_name,omitempty"`
}

// DeployLog 部署历史（每次执行目标都落一条，可追溯）。
type DeployLog struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	DeployID  uint   `gorm:"index" json:"deploy_id"`
	CertID    uint   `gorm:"index" json:"cert_id"`
	MachineID uint   `gorm:"index;default:0" json:"machine_id"` // SSH 类型且引用主机时 > 0
	Type      string `gorm:"size:32" json:"type"`
	Name      string `gorm:"size:128" json:"name"`        // 部署目标展示名
	CertDomain string `gorm:"size:255" json:"cert_domain"` // 证书主域名（便于阅读）
	Status    string `gorm:"size:16" json:"status"`       // success | failed
	Message   string `gorm:"size:1023" json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func (DeployLog) TableName() string { return "deploy_logs" }

func (CertDeploy) TableName() string { return "cert_deploys" }

// CertDeployStatus 部署状态常量。
const (
	DeployNever   = "never"
	DeploySuccess = "success"
	DeployFailed  = "failed"
)
