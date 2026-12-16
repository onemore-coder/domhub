package repo

import (
	"github.com/onemore-coder/domhub/internal/model"
	"gorm.io/gorm"
)

// MachineRepo SSH 主机存储。
type MachineRepo struct{ db *gorm.DB }

func NewMachineRepo(db *gorm.DB) *MachineRepo { return &MachineRepo{db: db} }

func (r *MachineRepo) FindByID(id uint) (*model.Machine, error) {
	var m model.Machine
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MachineRepo) List() ([]model.Machine, error) {
	var out []model.Machine
	err := r.db.Order("id asc").Find(&out).Error
	return out, err
}

func (r *MachineRepo) Create(m *model.Machine) error { return r.db.Create(m).Error }

func (r *MachineRepo) Update(m *model.Machine) error { return r.db.Save(m).Error }

func (r *MachineRepo) Delete(id uint) error { return r.db.Delete(&model.Machine{}, id).Error }
