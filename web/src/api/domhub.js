import http from './http'

// 云账号
export const listAccounts = () => http.get('/accounts')
export const createAccount = (data) => http.post('/accounts', data)
export const updateAccount = (id, data) => http.put(`/accounts/${id}`, data)
export const deleteAccount = (id) => http.delete(`/accounts/${id}`)
export const checkAccount = (id) => http.post(`/accounts/${id}/check`)
export const syncAccount = (id) => http.post(`/accounts/${id}/sync`)

// 域名列表
export const listDomains = (params) => http.get('/domains', { params })
export const syncAllDomains = () => http.post('/domains/sync')
export const updateDomainMeta = (id, data) => http.patch(`/domains/${id}`, data)

// 告警
export const runCertCheck = (data = {}) => http.post('/certs/check', data)
export const checkCertByID = (id) => http.post(`/certs/${id}/check`)
export const listCerts = () => http.get('/certs')
export const addCertHost = (data) => http.post('/certs', data)
export const deleteCert = (id) => http.delete(`/certs/${id}`)
export const setCertExcluded = (id, excluded) => http.put(`/certs/${id}/excluded`, { excluded })
export const listChannels = () => http.get('/channels')
export const createChannel = (data) => http.post('/channels', data)
export const updateChannel = (id, data) => http.put(`/channels/${id}`, data)
export const deleteChannel = (id) => http.delete(`/channels/${id}`)
export const testChannel = (data) => http.post('/channels/test', data)
export const testChannelByID = (id) => http.post(`/channels/${id}/test`)
export const listRules = () => http.get('/alert-rules')
export const createRule = (data) => http.post('/alert-rules', data)
export const updateRule = (id, data) => http.put(`/alert-rules/${id}`, data)
export const deleteRule = (id) => http.delete(`/alert-rules/${id}`)
export const runAlertCheck = () => http.post('/alerts/check')
export const listAlertLogs = (limit = 50) => http.get('/alerts/logs', { params: { limit } })

// DNS 解析管理
export const listDNSZones = () => http.get('/dns/zones') // 走本地缓存，秒开
export const refreshDNSZones = (accountId = 0) => http.post('/dns/zones/refresh', { account_id: accountId })
export const listDNSRecords = (accountId, zone) => http.get('/dns/records', { params: { account_id: accountId, zone } })
export const listDNSRecordsCached = (accountId, zone) => http.get('/dns/records-cached', { params: { account_id: accountId, zone } })
export const syncDNSRecords = (accountId, zone) => http.post('/dns/records/sync', { account_id: accountId, zone })
export const createDNSRecord = (data) => http.post('/dns/records', data)
export const updateDNSRecord = (data) => http.put('/dns/records', data)
export const deleteDNSRecord = (data) => http.delete('/dns/records', { data })
export const planDNS = (data) => http.post('/dns/plan', data)
export const pushDNS = (data) => http.post('/dns/push', data)

// 解析记录模板
export const listRecordTemplates = () => http.get('/record-templates')
export const createRecordTemplate = (data) => http.post('/record-templates', data)
export const updateRecordTemplate = (id, data) => http.put(`/record-templates/${id}`, data)
export const deleteRecordTemplate = (id) => http.delete(`/record-templates/${id}`)
export const applyRecordTemplate = (id, data) => http.post(`/record-templates/${id}/apply`, data)

// 跨 Zone 全局搜索
export const globalSearch = (q) => http.get('/search', { params: { q } })

// 解析记录快照
export const listSnapshots = (accountId, zone, limit = 50) => http.get('/dns/snapshots', { params: { account_id: accountId, zone, limit } })
export const captureSnapshot = (data) => http.post('/dns/snapshots', data)
export const getSnapshot = (id) => http.get(`/dns/snapshots/${id}`)
export const diffSnapshots = (baseId, targetId) => http.post('/dns/snapshots/diff', { base_id: baseId, target_id: targetId })
export const restorePlan = (data) => http.post('/dns/snapshots/restore-plan', data)

// 系统设置
export const getSettings = () => http.get('/settings')
export const updateSchedules = (specs) => http.put('/settings/schedules', specs)

// API Token（个人管理）
export const listTokens = () => http.get('/tokens')
export const createToken = (data) => http.post('/tokens', data)
export const revokeToken = (id) => http.delete(`/tokens/${id}`)

// 审计日志
export const listAuditLogs = (params) => http.get('/audit-logs', { params })

// 用户管理
export const listUsers = () => http.get('/users')
export const createUser = (data) => http.post('/users', data)
export const updateUser = (id, data) => http.put(`/users/${id}`, data)
export const deleteUser = (id) => http.delete(`/users/${id}`)
export const getUserZones = (id) => http.get(`/users/${id}/zones`)
export const setUserZones = (id, grants) => http.put(`/users/${id}/zones`, { grants })
export const changeMyPassword = (data) => http.post('/users/me/password', data)
export const resetUser2FA = (id) => http.post(`/users/${id}/2fa/reset`)

// ---- 两步验证（TOTP） ----
export const verify2FA = (data) => http.post('/auth/2fa/verify', data)
export const setup2FA = () => http.post('/auth/2fa/setup')
export const enable2FA = (code) => http.post('/auth/2fa/enable', { code })
export const disable2FA = (code) => http.post('/auth/2fa/disable', { code })

// ---- 证书申请（ACME 免费证书） ----
export const listCertCAs = () => http.get('/certs-issued/cas')
export const listIssuedCerts = (params) => http.get('/certs-issued', { params })
export const applyCert = (data) => http.post('/certs-issued/apply', data)
export const getIssuedCert = (id) => http.get(`/certs-issued/${id}`)
export const renewIssuedCert = (id) => http.post(`/certs-issued/${id}/renew`)
export const setIssuedCertAutoRenew = (id, autoRenew) => http.put(`/certs-issued/${id}/auto-renew`, { auto_renew: autoRenew })
export const deleteIssuedCert = (id) => http.delete(`/certs-issued/${id}`)
export const downloadIssuedCert = (id, type) => `/api/v1/certs-issued/${id}/download?type=${type}`

// 证书部署（CDN / SSH 主机下发）
export const listCertDeploys = (certId) => http.get(`/certs-issued/${certId}/deploys`)
export const createCertDeploy = (certId, data) => http.post(`/certs-issued/${certId}/deploys`, data)
export const updateCertDeploy = (id, data) => http.put(`/certs/deploys/${id}`, data)
export const deleteCertDeploy = (id) => http.delete(`/certs/deploys/${id}`)
export const runCertDeploy = (id) => http.post(`/certs/deploys/${id}/run`)

// SSH 主机管理（证书机器部署）
export const listMachines = () => http.get('/machines')
export const createMachine = (data) => http.post('/machines', data)
export const updateMachine = (id, data) => http.put(`/machines/${id}`, data)
export const deleteMachine = (id) => http.delete(`/machines/${id}`)
export const testMachine = (id) => http.post(`/machines/${id}/test`)
export const testMachineConnection = (data) => http.post('/machines/test-connection', data)
export const listMachineTargets = (id) => http.get(`/machines/${id}/targets`)
export const deployMachineAll = (id) => http.post(`/machines/${id}/deploy-all`)
export const listDeployLogs = (params) => http.get('/deploy-logs', { params })
