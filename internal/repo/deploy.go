package repo

import (
	"github.com/onemore-coder/domhub/internal/model"
	"gorm.io/gorm"
)

// CertDeployRepo 证书部署目标存储。
type CertDeployRepo struct{ db *gorm.DB }

func NewCertDeployRepo(db *gorm.DB) *CertDeployRepo { return &CertDeployRepo{db: db} }

func (r *CertDeployRepo) FindByID(id uint) (*model.CertDeploy, error) {
	var d model.CertDeploy
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

// ListByCert 某证书的全部部署目标。
func (r *CertDeployRepo) ListByCert(certID uint) ([]model.CertDeploy, error) {
	var out []model.CertDeploy
	err := r.db.Where("cert_id = ?", certID).Order("id asc").Find(&out).Error
	return out, err
}

func (r *CertDeployRepo) Create(d *model.CertDeploy) error { return r.db.Create(d).Error }

func (r *CertDeployRepo) Update(d *model.CertDeploy) error { return r.db.Save(d).Error }

func (r *CertDeployRepo) Delete(id uint) error { return r.db.Delete(&model.CertDeploy{}, id).Error }

// ListByMachine 引用某主机的全部部署目标。
func (r *CertDeployRepo) ListByMachine(machineID uint) ([]model.CertDeploy, error) {
	var out []model.CertDeploy
	err := r.db.Where("machine_id = ?", machineID).Order("id asc").Find(&out).Error
	return out, err
}

// ListAll 最近的部署目标（MCP list_cert_deploys 用，limit<=0 默认 100）。
func (r *CertDeployRepo) ListAll(limit int) ([]model.CertDeploy, error) {
	if limit <= 0 {
		limit = 100
	}
	var out []model.CertDeploy
	err := r.db.Order("id desc").Limit(limit).Find(&out).Error
	return out, err
}

// ---- 部署历史 ----

// DeployLogRepo 部署历史存储。
type DeployLogRepo struct{ db *gorm.DB }

func NewDeployLogRepo(db *gorm.DB) *DeployLogRepo { return &DeployLogRepo{db: db} }

func (r *DeployLogRepo) Create(l *model.DeployLog) error { return r.db.Create(l).Error }

// ListRecent 最近 N 条历史；machineID > 0 时按主机过滤。
func (r *DeployLogRepo) ListRecent(machineID uint, limit int) ([]model.DeployLog, error) {
	if limit < 1 {
		limit = 50
	}
	q := r.db.Order("id desc").Limit(limit)
	if machineID > 0 {
		q = q.Where("machine_id = ?", machineID)
	}
	var out []model.DeployLog
	err := q.Find(&out).Error
	return out, err
}
