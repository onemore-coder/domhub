package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/onemore-coder/domhub/internal/model"
	"github.com/onemore-coder/domhub/internal/pkg/cryptox"
	"github.com/onemore-coder/domhub/internal/repo"
)

// MachineService SSH 主机管理：证书部署目标的连接资源层。
// 一台主机可被多张证书的部署目标复用；凭证加密存储一份；
// host key 指纹首次连接后固定，变更即拒绝（防中间人）。
type MachineService struct {
	machines *repo.MachineRepo
	deploys  *repo.CertDeployRepo
	issued   *repo.IssuedCertRepo
	logs     *repo.DeployLogRepo
	audit    *repo.AuditRepo
	cipher   *cryptox.Cipher
	deployer *CertDeployService // 复用部署执行链路（状态回写/失败通知）
}

func NewMachineService(
	machines *repo.MachineRepo,
	deploys *repo.CertDeployRepo,
	issued *repo.IssuedCertRepo,
	logs *repo.DeployLogRepo,
	audit *repo.AuditRepo,
	cipher *cryptox.Cipher,
	deployer *CertDeployService,
) *MachineService {
	return &MachineService{machines: machines, deploys: deploys, issued: issued, logs: logs, audit: audit, cipher: cipher, deployer: deployer}
}

// ---- SSH 公共工具（MachineService 与 CertDeployService 共用） ----

// sshAuthMethods 由解密后的凭证构造 SSH 认证方式。
func sshAuthMethods(sec sshSecret) ([]ssh.AuthMethod, error) {
	auths := make([]ssh.AuthMethod, 0, 2)
	if sec.Password != "" {
		auths = append(auths, ssh.Password(sec.Password))
	}
	if sec.PrivateKey != "" {
		if signer, e := ssh.ParsePrivateKey([]byte(sec.PrivateKey)); e == nil {
			auths = append(auths, ssh.PublicKeys(signer))
		}
	}
	if len(auths) == 0 {
		return nil, fmt.Errorf("无可用的 SSH 认证方式")
	}
	return auths, nil
}

// sshDialWithFingerprint 建立 SSH 连接并做 host key 指纹校验：
//   - storedFP 为空：首次连接，接受并返回本次指纹（由调用方持久化）
//   - storedFP 非空且与本次一致：正常连接
//   - storedFP 非空且不一致：拒绝连接（防中间人）
//
// 返回连接与本次连接的指纹（连接失败时指纹为空）。
func sshDialWithFingerprint(host string, port int, user string, auths []ssh.AuthMethod, storedFP string) (*ssh.Client, string, error) {
	var seenFP string
	cb := func(_ string, _ net.Addr, key ssh.PublicKey) error {
		h := sha256.Sum256(key.Marshal())
		fp := "sha256:" + base64.StdEncoding.EncodeToString(h[:])
		if storedFP != "" && storedFP != fp {
			return fmt.Errorf("主机指纹变更（可能存在中间人风险）。" +
				"若确认是主机重装/换钥等正常变更，请到主机管理页删除该主机后重新添加")
		}
		seenFP = fp
		return nil
	}
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	client, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{
		User:            user,
		Auth:            auths,
		HostKeyCallback: cb,
		Timeout:         15 * time.Second,
	})
	if err != nil {
		return nil, "", err
	}
	return client, seenFP, nil
}

// ---- CRUD ----

// List 全部主机（SecretEnc 带 json:"-" 天然脱敏）。
func (s *MachineService) List() ([]model.Machine, error) {
	return s.machines.List()
}

// SaveInput 主机保存参数。
type MachineInput struct {
	ID       uint
	Name     string
	Host     string
	Port     int
	User     string
	AuthType string
	Secret   map[string]any // password / private_key（编辑留空沿用旧值）
}

// Save 创建/更新主机。
func (s *MachineService) Save(in MachineInput) (*model.Machine, error) {
	if in.Name == "" || in.Host == "" || in.User == "" {
		return nil, fmt.Errorf("名称/主机地址/登录用户均为必填")
	}
	if in.Port <= 0 {
		in.Port = 22
	}
	if in.AuthType != model.MachineAuthPwd && in.AuthType != model.MachineAuthKey {
		in.AuthType = model.MachineAuthPwd
	}

	m := &model.Machine{
		ID: in.ID, Name: in.Name, Host: in.Host, Port: in.Port,
		User: in.User, AuthType: in.AuthType,
	}
	if in.ID > 0 {
		prev, err := s.machines.FindByID(in.ID)
		if err != nil {
			return nil, fmt.Errorf("主机不存在")
		}
		m = prev
		m.Name, m.Host, m.Port, m.User, m.AuthType = in.Name, in.Host, in.Port, in.User, in.AuthType
		// 地址或用户变更后，旧指纹不再可信，要求重新首连固化
		if prev.Host != in.Host || prev.Port != in.Port || prev.User != in.User {
			m.HostKeyFP = ""
		}
	}

	// 凭证：仅当本次传了才覆盖（编辑留空沿用）
	var sec sshSecret
	if secJSON, err := json.Marshal(in.Secret); err == nil {
		_ = json.Unmarshal(secJSON, &sec)
	}
	if sec.Password != "" || sec.PrivateKey != "" {
		enc, err := s.cipher.Encrypt(mustJSON(sec))
		if err != nil {
			return nil, fmt.Errorf("凭证加密失败: %w", err)
		}
		m.SecretEnc = enc
	} else if m.SecretEnc == "" {
		return nil, fmt.Errorf("登录凭证未配置（密码或私钥至少填一项）")
	}

	if m.ID > 0 {
		return m, s.machines.Update(m)
	}
	return m, s.machines.Create(m)
}

// Delete 删除主机；仍被部署目标引用时拒绝。
func (s *MachineService) Delete(id uint, op Actor) error {
	targets, _ := s.deploys.ListByMachine(id)
	if len(targets) > 0 {
		return fmt.Errorf("仍有 %d 个部署目标引用此主机，请先删除对应部署目标", len(targets))
	}
	if err := s.machines.Delete(id); err != nil {
		return err
	}
	s.writeAudit(op.ID, op.Username, "machine.delete", strconv.FormatUint(uint64(id), 10), nil, nil)
	return nil
}

// ---- 连接测试 ----

// Test SSH 连通性测试：成功则固化 host key 指纹并刷新状态。
func (s *MachineService) Test(id uint, op Actor) error {
	m, err := s.machines.FindByID(id)
	if err != nil {
		return fmt.Errorf("主机不存在")
	}
	now := time.Now()
	m.LastTestedAt = &now

	msg := s.probe(m)
	if msg == "" {
		m.Status = model.MachineOK
		m.LastMessage = "连接成功"
	} else {
		m.Status = model.MachineFailed
		m.LastMessage = msg
	}
	if err := s.machines.Update(m); err != nil {
		return err
	}
	s.writeAudit(op.ID, op.Username, "machine.test", m.Name, map[string]any{"host": m.Host}, strErr(msg))
	if msg != "" {
		return fmt.Errorf("%s", msg)
	}
	return nil
}

// probe 拨号测试；成功返回 ""，失败返回错误信息，并固化/校验指纹。
func (s *MachineService) probe(m *model.Machine) string {
	sec, err := s.machineSecret(m)
	if err != nil {
		return err.Error()
	}
	auths, err := sshAuthMethods(*sec)
	if err != nil {
		return err.Error()
	}
	client, fp, err := sshDialWithFingerprint(m.Host, m.Port, m.User, auths, m.HostKeyFP)
	if err != nil {
		return fmt.Sprintf("SSH 连接失败: %v", err)
	}
	defer client.Close()
	if m.HostKeyFP == "" && fp != "" {
		m.HostKeyFP = fp
	}
	return ""
}

// machineSecret 解密主机凭证。
func (s *MachineService) machineSecret(m *model.Machine) (*sshSecret, error) {
	if m.SecretEnc == "" {
		return nil, fmt.Errorf("主机凭证未配置")
	}
	plain, err := s.cipher.Decrypt(m.SecretEnc)
	if err != nil {
		return nil, fmt.Errorf("凭证解密失败: %w", err)
	}
	var sec sshSecret
	if err := json.Unmarshal([]byte(plain), &sec); err != nil {
		return nil, fmt.Errorf("凭证格式错误")
	}
	return &sec, nil
}

// ---- 机器维度聚合 ----

// MachineTargetView 主机关联的部署目标视图（附证书主域名）。
type MachineTargetView struct {
	model.CertDeploy
	CertDomain string `json:"cert_domain"`
}

// ListTargets 主机关联的全部部署目标（附证书域名）。
func (s *MachineService) ListTargets(machineID uint) ([]MachineTargetView, error) {
	targets, err := s.deploys.ListByMachine(machineID)
	if err != nil {
		return nil, err
	}
	out := make([]MachineTargetView, 0, len(targets))
	for _, t := range targets {
		view := MachineTargetView{CertDeploy: t}
		if c, e := s.issued.FindByID(t.CertID); e == nil {
			view.CertDomain = c.PrimaryDomain
		}
		out = append(out, view)
	}
	return out, nil
}

// DeployAllResult 单个目标的一键部署结果。
type DeployAllResult struct {
	DeployID uint   `json:"deploy_id"`
	Name     string `json:"name"`
	OK       bool   `json:"ok"`
	Message  string `json:"message"`
}

// DeployAll 一键部署主机关联的全部目标（顺序执行，逐个返回结果）。
func (s *MachineService) DeployAll(machineID uint, op Actor) ([]DeployAllResult, error) {
	targets, err := s.deploys.ListByMachine(machineID)
	if err != nil {
		return nil, err
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("该主机暂无关联的部署目标")
	}
	results := make([]DeployAllResult, 0, len(targets))
	for i := range targets {
		t := &targets[i]
		msg := s.deployer.execute(t) // 复用部署链路：状态回写 + 失败通知
		results = append(results, DeployAllResult{
			DeployID: t.ID, Name: t.Name, OK: msg == "", Message: msg,
		})
	}
	s.writeAudit(op.ID, op.Username, "machine.deploy_all", strconv.FormatUint(uint64(machineID), 10),
		map[string]any{"count": len(results)}, nil)
	return results, nil
}

// ListLogs 部署历史（machineID > 0 按主机过滤）。
func (s *MachineService) ListLogs(machineID uint, limit int) ([]model.DeployLog, error) {
	return s.logs.ListRecent(machineID, limit)
}

func (s *MachineService) writeAudit(userID uint, username, action, resource string, detail any, err error) {
	detailJSON, _ := json.Marshal(detail)
	log := model.AuditLog{
		UserID: userID, Username: username, Action: action, Resource: resource,
		Detail: string(detailJSON), Status: "success",
	}
	if err != nil {
		log.Status = "failed"
		log.Message = err.Error()
	}
	_ = s.audit.Create(&log)
}
