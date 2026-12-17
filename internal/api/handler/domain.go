package handler

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/onemore-coder/domhub/internal/model"
	"github.com/onemore-coder/domhub/internal/repo"
	"github.com/onemore-coder/domhub/internal/service"
)

// DomainHandler 域名台账接口。
type DomainHandler struct {
	domains    *repo.DomainRepo
	accountSvc *service.CloudAccountService
	zones      *repo.ZoneRepo // 域名↔Zone 关联视图：解析归属标注
}

func NewDomainHandler(domains *repo.DomainRepo, accountSvc *service.CloudAccountService, zones *repo.ZoneRepo) *DomainHandler {
	return &DomainHandler{domains: domains, accountSvc: accountSvc, zones: zones}
}

// MergedDomain 按域名聚合的台账行（展示层合并；原始行仍按账号/类型各自存储）。
// 同一域名同时来自注册商账号（kind=domain，有到期时间/注册商）与 DNS 账号
// （kind=zone）时，列表合并为一行：注册商/到期取注册行，类型/厂商多 tag 展示。
type MergedDomain struct {
	ID      uint     `json:"id"` // 主行 ID（编辑标签/备注写回目标：domain 行优先）
	Name    string   `json:"name"`
	Kind    string   `json:"kind"` // 主行 kind（兼容旧字段）
	Kinds   []string `json:"kinds"`
	Provider string  `json:"provider"` // 主行 provider（兼容旧字段）
	Providers []string `json:"providers"`
	Registrar    string     `json:"registrar"`
	Status       string     `json:"status"`
	RegisteredAt *time.Time `json:"registered_at"`
	ExpireAt     *time.Time `json:"expire_at"`
	Tags         string     `json:"tags"`
	Remark       string     `json:"remark"`
	LastSyncedAt time.Time  `json:"last_synced_at"`
}

// mergeDomains 按 name 聚合；kindFilter 非空时只保留类型集合包含该值的行组。
func mergeDomains(list []model.Domain, kindFilter string) []MergedDomain {
	groups := map[string][]model.Domain{}
	names := []string{}
	for _, d := range list {
		if _, ok := groups[d.Name]; !ok {
			names = append(names, d.Name)
		}
		groups[d.Name] = append(groups[d.Name], d)
	}

	out := make([]MergedDomain, 0, len(groups))
	for _, name := range names {
		rows := groups[name]
		kindSet := map[string]bool{}
		for _, d := range rows {
			kindSet[d.Kind] = true
		}
		if kindFilter != "" && !kindSet[kindFilter] {
			continue
		}

		// 主行：domain 行优先（同域名多注册商账号时取最早到期的那条）；
		// 无 domain 行则保持首条（zone）行
		primary := rows[0]
		earliest := (*time.Time)(nil)
		for _, d := range rows {
			if d.Kind == "domain" {
				if earliest == nil || (d.ExpireAt != nil && d.ExpireAt.Before(*earliest)) {
					primary, earliest = d, d.ExpireAt
				}
			}
		}

		kinds := make([]string, 0, 2)
		if kindSet["domain"] {
			kinds = append(kinds, "domain")
		}
		if kindSet["zone"] {
			kinds = append(kinds, "zone")
		}
		provSet := map[string]bool{}
		providers := []string{}
		for _, d := range rows {
			if !provSet[d.Provider] {
				provSet[d.Provider] = true
				providers = append(providers, d.Provider)
			}
		}

		out = append(out, MergedDomain{
			ID: primary.ID, Name: name, Kind: primary.Kind, Kinds: kinds,
			Provider: primary.Provider, Providers: providers,
			Registrar: primary.Registrar, Status: primary.Status,
			RegisteredAt: primary.RegisteredAt, ExpireAt: primary.ExpireAt,
			Tags: primary.Tags, Remark: primary.Remark,
			LastSyncedAt: primary.LastSyncedAt,
		})
	}

	// 到期时间升序（空值靠后），同到期按名称
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].ExpireAt, out[j].ExpireAt
		if (a == nil) != (b == nil) {
			return a == nil
		}
		if a != nil && !a.Equal(*b) {
			return a.Before(*b)
		}
		return strings.Compare(out[i].Name, out[j].Name) < 0
	})
	return out
}

// List GET /api/v1/domains
// 默认（merge=1）按域名聚合输出：同一域名来自注册商账号与 DNS 账号时合并一行；
// merge=0 返回原始存储行（排查同步问题用）。响应同时附带 zone_owners：
// 域名 → 托管其解析的账号列表，用于标注解析归属。
func (h *DomainHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.Query("page"))
	pageSize, _ := strconv.Atoi(c.Query("page_size"))
	expiring, _ := strconv.Atoi(c.Query("expiring_days"))
	accountID, _ := strconv.ParseUint(c.Query("account_id"), 10, 64)
	merge := c.DefaultQuery("merge", "1") != "0"

	filter := repo.DomainFilter{
		Keyword:        c.Query("keyword"),
		Provider:       c.Query("provider"),
		CloudAccountID: uint(accountID),
		Kind:           c.Query("kind"),
		Tag:            c.Query("tag"),
		ExpiringDays:   expiring,
	}

	var items any
	var total int64
	if merge {
		// 聚合模式：全量取行 → 按 name 合并 → 内存分页
		all, err := h.domains.ListAll(repo.DomainFilter{
			Keyword: filter.Keyword, Provider: filter.Provider,
			CloudAccountID: filter.CloudAccountID, Tag: filter.Tag,
			ExpiringDays: filter.ExpiringDays,
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		merged := mergeDomains(all, filter.Kind)
		total = int64(len(merged))
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 || pageSize > 200 {
			pageSize = 20
		}
		start, end := (page-1)*pageSize, (page)*pageSize
		if start > len(merged) {
			start = len(merged)
		}
		if end > len(merged) {
			end = len(merged)
		}
		items = merged[start:end]
	} else {
		list, t, err := h.domains.List(filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
			return
		}
		items, total = list, t
	}

	// 解析归属映射：zone 名 → [{account_name, provider}]
	type zoneOwner struct {
		CloudAccountID uint   `json:"cloud_account_id"`
		AccountName    string `json:"account_name"`
		Provider       string `json:"provider"`
		RecordCount    int    `json:"record_count"`
	}
	owners := map[string][]zoneOwner{}
	if views, err := h.zones.ListViews(); err == nil {
		for _, v := range views {
			owners[v.Name] = append(owners[v.Name], zoneOwner{
				CloudAccountID: v.CloudAccountID,
				AccountName:    v.AccountName,
				Provider:       v.Provider,
				RecordCount:    v.RecordCount,
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{
		"items": items, "total": total, "zone_owners": owners, "merged": merge,
	}})
}

// SyncAll POST /api/v1/domains/sync 全量同步所有账号。
func (h *DomainHandler) SyncAll(c *gin.Context) {
	go h.accountSvc.SyncAll()
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "同步任务已触发"})
}

// UpdateMeta PATCH /api/v1/domains/:id —— 更新本地标签/备注。
func (h *DomainHandler) UpdateMeta(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	if id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效 ID"})
		return
	}
	var req struct {
		Tags   *string `json:"tags"` // 逗号分隔；传空串清空
		Remark *string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	if err := h.domains.UpdateMeta(uint(id), req.Tags, req.Remark); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已保存"})
}
