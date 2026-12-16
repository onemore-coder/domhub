package service

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/onemore-coder/domhub/internal/model"
	"github.com/onemore-coder/domhub/internal/pkg/cryptox"
	"github.com/onemore-coder/domhub/internal/repo"
)

func newMachineEnv(t *testing.T) (*MachineService, *CertDeployService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
	}
	if err := db.AutoMigrate(&model.Machine{}, &model.CertDeploy{}, &model.IssuedCert{}, &model.AuditLog{}, &model.DeployLog{}); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}
	cipher, err := cryptox.New("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("初始化加密器失败: %v", err)
	}
	auditRepo := repo.NewAuditRepo(db)
	machineRepo := repo.NewMachineRepo(db)
	deployRepo := repo.NewCertDeployRepo(db)
	logsRepo := repo.NewDeployLogRepo(db)
	deploySvc := NewCertDeployService(
		deployRepo, repo.NewIssuedCertRepo(db), repo.NewCloudAccountRepo(db),
		machineRepo, logsRepo, auditRepo, cipher, repo.NewAlertRepo(db))
	svc := NewMachineService(machineRepo, deployRepo, repo.NewIssuedCertRepo(db),
		logsRepo, auditRepo, cipher, deploySvc)
	return svc, deploySvc, db
}

func TestMachineSaveAndSecret(t *testing.T) {
	svc, _, _ := newMachineEnv(t)

	// 创建：必须带凭证
	if _, err := svc.Save(MachineInput{Name: "m1", Host: "1.2.3.4", User: "root"}); err == nil {
		t.Fatal("缺凭证应报错")
	}
	m, err := svc.Save(MachineInput{
		Name: "m1", Host: "1.2.3.4", Port: 22, User: "root",
		AuthType: model.MachineAuthPwd, Secret: map[string]any{"password": "p@ss"},
	})
	if err != nil {
		t.Fatalf("保存失败: %v", err)
	}
	if m.SecretEnc == "" || strings.Contains(m.SecretEnc, "p@ss") {
		t.Fatal("凭证应已加密且不含明文")
	}

	// 更新：凭证留空沿用
	m2, err := svc.Save(MachineInput{ID: m.ID, Name: "m1x", Host: m.Host, Port: 22, User: "root", AuthType: m.AuthType})
	if err != nil {
		t.Fatalf("更新失败: %v", err)
	}
	if m2.Name != "m1x" || m2.SecretEnc == "" {
		t.Fatalf("更新后凭证应沿用: %+v", m2)
	}

	// 地址变更后指纹应清空（要求重新固化）
	m2.HostKeyFP = "sha256:old"
	if _, err = svc.Save(MachineInput{ID: m.ID, Name: "m1x", Host: "5.6.7.8", Port: 22, User: "root", AuthType: m.AuthType}); err != nil {
		t.Fatalf("更新地址失败: %v", err)
	}
	got, _ := svc.List()
	var cur model.Machine
	for _, x := range got {
		if x.ID == m.ID {
			cur = x
		}
	}
	if cur.HostKeyFP != "" {
		t.Fatal("地址变更后指纹应清空")
	}
}

func TestMachineDeleteRefBlocked(t *testing.T) {
	svc, deploySvc, db := newMachineEnv(t)

	m, err := svc.Save(MachineInput{
		Name: "m1", Host: "1.2.3.4", User: "root", AuthType: model.MachineAuthPwd,
		Secret: map[string]any{"password": "p"},
	})
	if err != nil {
		t.Fatalf("保存失败: %v", err)
	}

	// 无引用时可删
	if err := svc.Delete(m.ID, Actor{ID: 1, Username: "t"}); err != nil {
		t.Fatalf("无引用删除应成功: %v", err)
	}
	// 重建并挂一个部署目标
	m, _ = svc.Save(MachineInput{Name: "m1", Host: "1.2.3.4", User: "root", AuthType: model.MachineAuthPwd, Secret: map[string]any{"password": "p"}})
	if err := db.Create(&model.CertDeploy{
		CertID: 1, Type: model.DeploySSHHost, Name: "t1", MachineID: m.ID,
		Config: `{"cert_path":"/a.crt","key_path":"/a.key"}`,
	}).Error; err != nil {
		t.Fatalf("种目标失败: %v", err)
	}
	if err := svc.Delete(m.ID, Actor{ID: 1, Username: "t"}); err == nil || !strings.Contains(err.Error(), "部署目标") {
		t.Fatalf("有引用删除应被拒绝: %v", err)
	}

	// SaveTarget 新式校验：machine_id 必须存在
	if _, err := deploySvc.SaveTarget(0, 1, model.DeploySSHHost, "t2", 0, 999,
		map[string]any{"cert_path": "/a.crt", "key_path": "/a.key"}, nil); err == nil {
		t.Fatal("引用不存在的主机应报错")
	}
}

func TestDeployAllWritesLogs(t *testing.T) {
	svc, _, db := newMachineEnv(t)

	m, _ := svc.Save(MachineInput{Name: "m1", Host: "1.2.3.4", User: "root", AuthType: model.MachineAuthPwd, Secret: map[string]any{"password": "p"}})
	db.Create(&model.CertDeploy{CertID: 42, Type: model.DeploySSHHost, Name: "t1", MachineID: m.ID,
		Config: `{"cert_path":"/a.crt","key_path":"/a.key"}`})

	// 证书 #42 不存在 → 执行失败但应落历史
	res, err := svc.DeployAll(m.ID, Actor{ID: 1, Username: "t"})
	if err != nil {
		t.Fatalf("DeployAll 失败: %v", err)
	}
	if len(res) != 1 || res[0].OK || !strings.Contains(res[0].Message, "证书不存在") {
		t.Fatalf("结果异常: %+v", res)
	}
	logs, _ := svc.ListLogs(m.ID, 10)
	if len(logs) != 1 || logs[0].Status != model.DeployFailed || logs[0].MachineID != m.ID {
		t.Fatalf("部署历史应落库且按主机可查: %+v", logs)
	}
}
