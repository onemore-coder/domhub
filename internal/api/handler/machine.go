package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/onemore-coder/domhub/internal/service"
)

// MachineHandler SSH 主机管理接口。
type MachineHandler struct {
	svc *service.MachineService
}

func NewMachineHandler(svc *service.MachineService) *MachineHandler {
	return &MachineHandler{svc: svc}
}

// List GET /machines
func (h *MachineHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		c.JSON(502, gin.H{"code": 502, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": list})
}

type machineReq struct {
	ID       uint           `json:"id"`
	Name     string         `json:"name"`
	Host     string         `json:"host"`
	Port     int            `json:"port"`
	User     string         `json:"user"`
	AuthType string         `json:"auth_type"`
	Secret   map[string]any `json:"secret"` // password / private_key（编辑留空沿用旧值）
}

// Save POST /machines（创建）；PUT /machines/:id（更新）
func (h *MachineHandler) Save(c *gin.Context) {
	var req machineReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if id := reqID(c); id > 0 {
		req.ID = id
	}
	m, err := h.svc.Save(service.MachineInput{
		ID: req.ID, Name: req.Name, Host: req.Host, Port: req.Port,
		User: req.User, AuthType: req.AuthType, Secret: req.Secret,
	})
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "已保存", "data": m})
}

// Delete DELETE /machines/:id
func (h *MachineHandler) Delete(c *gin.Context) {
	id := reqID(c)
	if id == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "无效主机 ID"})
		return
	}
	if err := h.svc.Delete(id, ctxActor(c)); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "已删除"})
}

// Test POST /machines/:id/test
func (h *MachineHandler) Test(c *gin.Context) {
	id := reqID(c)
	if id == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "无效主机 ID"})
		return
	}
	if err := h.svc.Test(id, ctxActor(c)); err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "连接成功"})
}

// Targets GET /machines/:id/targets —— 主机关联的部署目标
func (h *MachineHandler) Targets(c *gin.Context) {
	id := reqID(c)
	if id == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "无效主机 ID"})
		return
	}
	list, err := h.svc.ListTargets(id)
	if err != nil {
		c.JSON(502, gin.H{"code": 502, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": list})
}

// DeployAll POST /machines/:id/deploy-all —— 一键部署全部关联目标
func (h *MachineHandler) DeployAll(c *gin.Context) {
	id := reqID(c)
	if id == 0 {
		c.JSON(400, gin.H{"code": 400, "message": "无效主机 ID"})
		return
	}
	results, err := h.svc.DeployAll(id, ctxActor(c))
	if err != nil {
		c.JSON(400, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "已执行", "data": results})
}

// Logs GET /deploy-logs?machine_id=&limit= —— 部署历史
func (h *MachineHandler) Logs(c *gin.Context) {
	machineID, _ := strconv.ParseUint(c.Query("machine_id"), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit > 200 {
		limit = 200
	}
	list, err := h.svc.ListLogs(uint(machineID), limit)
	if err != nil {
		c.JSON(502, gin.H{"code": 502, "message": err.Error()})
		return
	}
	c.JSON(200, gin.H{"code": 0, "message": "ok", "data": list})
}
