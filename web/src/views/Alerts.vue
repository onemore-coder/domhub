<template>
  <div>
    <el-card shadow="never" class="section">
      <el-tabs v-model="activeTab">
        <!-- 渠道 -->
        <el-tab-pane label="告警渠道" name="channels">
          <div class="tab-toolbar">
            <el-button size="small" type="primary" @click="openChannelDialog()">新增渠道</el-button>
          </div>
          <el-table v-loading="loading" :data="pagedChannels" stripe size="small">
            <el-table-column prop="id" label="ID" width="60" />
            <el-table-column prop="name" label="名称" min-width="140" />
            <el-table-column label="类型" width="110">
              <template #default="{ row }">
                <el-tag size="small">{{ channelLabels[row.type] || row.type }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="启用" width="80">
              <template #default="{ row }">
                <el-tag size="small" :type="row.enabled ? 'success' : 'info'">{{ row.enabled ? '是' : '否' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="200">
              <template #default="{ row }">
                <el-button size="small" :loading="testingId === row.id" @click="doTestChannel(row)">测试</el-button>
                <el-button size="small" @click="openChannelDialog(row)">编辑</el-button>
                <el-button size="small" type="danger" plain @click="doDeleteChannel(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="pager">
            <el-pagination
              v-model:current-page="chPage.page" :page-size="chPage.size"
              :total="channels.length" layout="total, prev, pager, next" background small
            />
          </div>
        </el-tab-pane>

        <!-- 规则 -->
        <el-tab-pane label="告警规则" name="rules">
          <div class="tab-toolbar">
            <el-button size="small" :loading="checking" @click="doRunCheck">立即检查</el-button>
            <el-button size="small" type="primary" @click="openRuleDialog()">新增规则</el-button>
          </div>
          <el-table v-loading="loading" :data="pagedRules" stripe size="small">
            <el-table-column prop="id" label="ID" width="60" />
            <el-table-column prop="name" label="名称" min-width="140" />
            <el-table-column label="类型" width="120">
              <template #default="{ row }">
                <el-tag size="small" :type="row.kind === 'cert_expire' ? 'warning' : 'primary'" effect="plain">
                  {{ kindLabels[row.kind] || row.kind }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="offsets" label="提前天数" width="160" />
            <el-table-column label="通知渠道" min-width="160">
              <template #default="{ row }">
                <el-tag v-for="cid in parseChannelIDs(row.channel_ids)" :key="cid" size="small" class="tag-item">
                  {{ channelName(cid) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="启用" width="80">
              <template #default="{ row }">
                <el-switch :model-value="row.enabled" @change="(v) => toggleRule(row, v)" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="140">
              <template #default="{ row }">
                <el-button size="small" @click="openRuleDialog(row)">编辑</el-button>
                <el-button size="small" type="danger" plain @click="doDeleteRule(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="pager">
            <el-pagination
              v-model:current-page="ruPage.page" :page-size="ruPage.size"
              :total="rules.length" layout="total, prev, pager, next" background small
            />
          </div>
        </el-tab-pane>

        <!-- 记录 -->
        <el-tab-pane label="告警记录" name="logs">
          <el-empty v-if="!logs.length" description="暂无告警记录" :image-size="60" />
          <template v-else>
            <el-timeline>
              <el-timeline-item v-for="log in pagedLogs" :key="log.id" :timestamp="formatTime(log.sent_at)">
                <b>{{ log.domain_name }}</b>（提前 {{ log.offset }} 天档）— {{ log.message }}
              </el-timeline-item>
            </el-timeline>
            <div class="pager">
              <el-pagination
                v-model:current-page="lgPage.page" v-model:page-size="lgPage.size"
                :page-sizes="[10, 20, 50, 100]" :total="logs.length"
                layout="total, sizes, prev, pager, next" background small
              />
            </div>
          </template>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 渠道编辑 -->
    <el-dialog v-model="channelDialog" :title="channelForm.id ? '编辑渠道' : '新增渠道'" width="520">
      <el-form :model="channelForm" label-width="90px">
        <el-form-item label="名称" required>
          <el-input v-model="channelForm.name" placeholder="如：运维钉钉群" />
        </el-form-item>
        <el-form-item label="类型" required>
          <el-select v-model="channelForm.type" style="width: 100%" @change="onTypeChange">
            <el-option v-for="(label, key) in channelLabels" :key="key" :value="key" :label="label" />
          </el-select>
        </el-form-item>
        <el-form-item label="渠道配置" required>
          <template v-if="channelForm.type === 'dingtalk'">
            <el-input v-model="dingtalkCfg.webhook" placeholder="钉钉机器人 Webhook 地址（含 access_token）" style="margin-bottom: 8px" />
            <el-input v-model="dingtalkCfg.secret" placeholder="加签密钥 SECxxxx（安全设置选「加签」时必填）" style="margin-bottom: 8px" />
            <el-input v-model="dingtalkCfg.keyword" placeholder="自定义关键词（安全设置选「自定义关键词」时必填）" />
            <div class="config-hint">钉钉机器人安全设置三选一：加签 → 填加签密钥；自定义关键词 → 填关键词（自动附带在消息开头）；IP 白名单 → 请将部署机出口 IP 加入白名单，此处两项留空即可</div>
          </template>
          <template v-else-if="channelForm.type === 'email'">
            <el-select v-model="emailPreset" placeholder="快速填充：选择常用邮箱服务商（可选）" clearable style="width: 100%; margin-bottom: 8px" @change="applyEmailPreset">
              <el-option v-for="p in emailPresets" :key="p.label" :value="p.label" :label="p.label" />
            </el-select>
            <el-input v-model="emailCfg.host" placeholder="SMTP 服务器，如 smtp.qq.com" style="margin-bottom: 8px" />
            <div style="display: flex; gap: 8px; margin-bottom: 8px">
              <el-select v-model="emailCfg.port" style="width: 180px; flex-shrink: 0" filterable allow-create>
                <el-option :value="465" label="465（SSL，推荐）" />
                <el-option :value="587" label="587（STARTTLS）" />
              </el-select>
              <el-input v-model="emailCfg.username" placeholder="发件邮箱账号" />
            </div>
            <el-input v-model="emailCfg.password" type="password" show-password placeholder="授权码 / 客户端专用密码（非邮箱登录密码）" style="margin-bottom: 8px" />
            <el-input v-model="emailCfg.to" placeholder="收件人邮箱，多个用逗号分隔" />
            <div class="config-hint">QQ / 163 等邮箱需先在邮箱设置中开启 SMTP 服务并生成「授权码」；465 为加密端口（推荐），587 需服务器支持 STARTTLS</div>
          </template>
          <template v-else-if="channelForm.type === 'telegram'">
            <el-input v-model="telegramCfg.bot_token" placeholder="Bot Token（找 @BotFather 创建机器人获取）" style="margin-bottom: 8px" />
            <el-input v-model="telegramCfg.chat_id" placeholder="Chat ID（向 @userinfobot 发消息可查询）" />
            <div class="config-hint">先给你的机器人发送任意一条消息，然后向 @userinfobot 查询 Chat ID；群组 Chat ID 通常以 -100 开头</div>
          </template>
          <template v-else>
            <el-input
              v-model="channelForm.config"
              type="textarea" :rows="3"
              :placeholder="configPlaceholder"
            />
            <div class="config-hint">{{ configHint }}</div>
          </template>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="channelForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="channelDialog = false">取消</el-button>
        <el-button :loading="testingForm" @click="doTestChannelForm">发送测试</el-button>
        <el-button type="primary" @click="saveChannel">保存</el-button>
      </template>
    </el-dialog>

    <!-- 规则编辑 -->
    <el-dialog v-model="ruleDialog" :title="ruleForm.id ? '编辑规则' : '新增规则'" width="520">
      <el-form :model="ruleForm" label-width="90px">
        <el-form-item label="名称" required>
          <el-input v-model="ruleForm.name" placeholder="如：域名到期提醒" />
        </el-form-item>
        <el-form-item label="类型" required>
          <el-radio-group v-model="ruleForm.kind">
            <el-radio value="domain_expire">域名到期</el-radio>
            <el-radio value="cert_expire">SSL 证书到期</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="提前天数" required>
          <el-checkbox-group v-model="ruleForm.offsetList">
            <el-checkbox :value="60">60 天</el-checkbox>
            <el-checkbox :value="30">30 天</el-checkbox>
            <el-checkbox :value="7">7 天</el-checkbox>
            <el-checkbox :value="1">1 天</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="通知渠道" required>
          <el-select v-model="ruleForm.channelIdList" multiple style="width: 100%" placeholder="选择渠道">
            <el-option v-for="ch in channels" :key="ch.id" :value="ch.id" :label="ch.name" />
          </el-select>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="ruleForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ruleDialog = false">取消</el-button>
        <el-button type="primary" @click="saveRule">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listChannels, createChannel, updateChannel, deleteChannel,
  testChannel, testChannelByID,
  listRules, createRule, updateRule, deleteRule,
  runAlertCheck, listAlertLogs,
} from '../api/domhub'

const channelLabels = {
  webhook: 'Webhook',
  dingtalk: '钉钉机器人',
  wecom: '企业微信机器人',
  email: '邮件',
  telegram: 'Telegram',
}

const kindLabels = { domain_expire: '域名到期', cert_expire: '证书到期' }

const loading = ref(false)
const checking = ref(false)
const channels = ref([])
const rules = ref([])
const logs = ref([])

// Tab 切换 + 各列表客户端分页（数据来自接口全量返回，翻页零延迟）
const activeTab = ref('channels')
const chPage = ref({ page: 1, size: 20 })
const ruPage = ref({ page: 1, size: 20 })
const lgPage = ref({ page: 1, size: 20 })
const pagedChannels = computed(() => channels.value.slice((chPage.value.page - 1) * chPage.value.size, chPage.value.page * chPage.value.size))
const pagedRules = computed(() => rules.value.slice((ruPage.value.page - 1) * ruPage.value.size, ruPage.value.page * ruPage.value.size))
const pagedLogs = computed(() => logs.value.slice((lgPage.value.page - 1) * lgPage.value.size, lgPage.value.page * lgPage.value.size))

const channelDialog = ref(false)
const channelForm = ref({ id: 0, name: '', type: 'webhook', config: '', enabled: true })
// 钉钉渠道专用字段：安全设置三选一（加签 / 自定义关键词 / IP 白名单）
const dingtalkCfg = ref({ webhook: '', secret: '', keyword: '' })
// 邮件渠道专用字段（to 以逗号分隔的字符串呈现，提交时转数组）
const emailCfg = ref({ host: '', port: 465, username: '', password: '', to: '' })
const emailPreset = ref('')
const emailPresets = [
  { label: 'QQ 邮箱（smtp.qq.com）', host: 'smtp.qq.com', port: 465 },
  { label: '网易 163（smtp.163.com）', host: 'smtp.163.com', port: 465 },
  { label: '网易 126（smtp.126.com）', host: 'smtp.126.com', port: 465 },
  { label: 'Gmail（smtp.gmail.com）', host: 'smtp.gmail.com', port: 465 },
  { label: 'Outlook / Microsoft 365（587）', host: 'smtp.office365.com', port: 587 },
]
// Telegram 渠道专用字段
const telegramCfg = ref({ bot_token: '', chat_id: '' })
const testingId = ref(0)
const testingForm = ref(false)

const ruleDialog = ref(false)
const ruleForm = ref({ id: 0, name: '', kind: 'domain_expire', offsetList: [60, 30, 7, 1], channelIdList: [], enabled: true })

const configPlaceholder = computed(() => ({
  webhook: 'https://your-server.com/hook（接收 {"title","content"} JSON）',
  wecom: '企业微信群机器人 Webhook 地址',
}[channelForm.value.type] || '{}'))

const configHint = computed(() => '直接填写 Webhook 地址即可')

const channelName = (id) => channels.value.find((c) => c.id === id)?.name || `#${id}`
const parseChannelIDs = (s) => {
  try { return JSON.parse(s) || [] } catch { return [] }
}
const formatTime = (t) => (t ? new Date(t).toLocaleString('zh-CN') : '—')

async function load() {
  loading.value = true
  try {
    const [ch, ru, lg] = await Promise.all([
      listChannels(), listRules(), listAlertLogs(200),
    ])
    channels.value = ch.data.items
    rules.value = ru.data.items
    logs.value = lg.data.items
  } finally {
    loading.value = false
  }
}

// 打开弹窗：编辑时把已存 config 反解到各渠道专用表单（钉钉兼容裸 URL 旧数据）
function openChannelDialog(row) {
  if (row) {
    channelForm.value = { ...row }
    syncConfigToForm(row)
  } else {
    channelForm.value = { id: 0, name: '', type: 'webhook', config: '', enabled: true }
    resetCfgs()
  }
  channelDialog.value = true
}

const emptyEmailCfg = () => ({ host: '', port: 465, username: '', password: '', to: '' })

// 把存储的 config 字符串反解到对应渠道的专用表单
function syncConfigToForm(row) {
  if (row.type === 'dingtalk') {
    syncConfigToDingtalk(row)
  } else if (row.type === 'email') {
    try {
      const cfg = JSON.parse(row.config)
      emailCfg.value = {
        host: cfg.host || '',
        port: Number(cfg.port) || 465,
        username: cfg.username || '',
        password: cfg.password || '',
        to: (cfg.to || []).join(','),
      }
    } catch {
      emailCfg.value = emptyEmailCfg()
    }
    emailPreset.value = ''
  } else if (row.type === 'telegram') {
    try {
      const cfg = JSON.parse(row.config)
      telegramCfg.value = { bot_token: cfg.bot_token || '', chat_id: cfg.chat_id || '' }
    } catch {
      telegramCfg.value = { bot_token: '', chat_id: '' }
    }
  }
}

function resetCfgs() {
  dingtalkCfg.value = { webhook: '', secret: '', keyword: '' }
  emailCfg.value = emptyEmailCfg()
  telegramCfg.value = { bot_token: '', chat_id: '' }
  emailPreset.value = ''
}

// 快速填充常用邮箱服务商的 SMTP 地址与端口
function applyEmailPreset(label) {
  const p = emailPresets.find((x) => x.label === label)
  if (p) {
    emailCfg.value.host = p.host
    emailCfg.value.port = p.port
  }
}

// 把存储的 config 字符串解析到钉钉专用字段
function syncConfigToDingtalk(row) {
  if (row.type !== 'dingtalk') return
  try {
    const cfg = JSON.parse(row.config)
    dingtalkCfg.value = {
      webhook: cfg.webhook || '',
      secret: cfg.secret || '',
      keyword: cfg.keyword || '',
    }
  } catch {
    dingtalkCfg.value = { webhook: row.config || '', secret: '', keyword: '' }
  }
}

// 把钉钉专用字段序列化回 config JSON
function dingtalkConfigString() {
  return JSON.stringify({
    webhook: dingtalkCfg.value.webhook.trim(),
    secret: dingtalkCfg.value.secret.trim(),
    keyword: dingtalkCfg.value.keyword.trim(),
  })
}

async function doTestChannel(row) {
  testingId.value = row.id
  try {
    const res = await testChannelByID(row.id)
    res.code === 0 ? ElMessage.success(res.message) : ElMessage.error(res.message)
  } catch {
    // 拦截器已弹出错误提示
  } finally {
    testingId.value = 0
  }
}

// 切换渠道类型：清空已有配置
function onTypeChange() {
  channelForm.value.config = ''
  resetCfgs()
}

// 渠道最终配置串：钉钉/邮件/Telegram 从专用字段组装，其余直接用文本框内容
function effectiveConfig() {
  const type = channelForm.value.type
  if (type === 'dingtalk') {
    if (!dingtalkCfg.value.webhook.trim()) {
      ElMessage.warning('请先填写钉钉机器人 Webhook 地址')
      return ''
    }
    return dingtalkConfigString()
  }
  if (type === 'email') {
    const e = emailCfg.value
    if (!e.host.trim() || !e.to.trim()) {
      ElMessage.warning('请填写 SMTP 服务器与收件人邮箱')
      return ''
    }
    if (!e.username.trim()) {
      ElMessage.warning('请填写发件邮箱账号')
      return ''
    }
    return JSON.stringify({
      host: e.host.trim(),
      port: Number(e.port) || 465,
      username: e.username.trim(),
      password: e.password,
      to: e.to.split(/[,，]/).map((s) => s.trim()).filter(Boolean),
    })
  }
  if (type === 'telegram') {
    const t = telegramCfg.value
    if (!t.bot_token.trim() || !t.chat_id.trim()) {
      ElMessage.warning('请填写 Bot Token 与 Chat ID')
      return ''
    }
    return JSON.stringify({ bot_token: t.bot_token.trim(), chat_id: t.chat_id.trim() })
  }
  return channelForm.value.config
}

async function doTestChannelForm() {
  const f = channelForm.value
  const config = effectiveConfig()
  if (!config) return
  testingForm.value = true
  try {
    const res = await testChannel({ type: f.type, config })
    res.code === 0 ? ElMessage.success(res.message) : ElMessage.error(res.message)
  } catch {
    // 拦截器已弹出错误提示
  } finally {
    testingForm.value = false
  }
}

async function saveChannel() {
  const f = channelForm.value
  const config = effectiveConfig()
  if (!f.name || !config) {
    ElMessage.warning('请完整填写名称与渠道配置')
    return
  }
  const payload = { ...f, config }
  if (f.id) {
    await updateChannel(f.id, payload)
  } else {
    await createChannel(payload)
  }
  ElMessage.success('已保存')
  channelDialog.value = false
  await load()
}

function safeParse(s) {
  try { return JSON.parse(s) } catch { return null }
}
// safeParse 保留供后续渠道配置校验使用
void safeParse

async function doDeleteChannel(row) {
  await ElMessageBox.confirm(`确定删除渠道「${row.name}」？`, '删除确认', { type: 'warning' })
  await deleteChannel(row.id)
  await load()
}

function openRuleDialog(row) {
  if (row) {
    ruleForm.value = {
      id: row.id,
      name: row.name,
      kind: row.kind || 'domain_expire',
      offsetList: (row.offsets || '').split(',').map(Number).filter(Boolean),
      channelIdList: parseChannelIDs(row.channel_ids),
      enabled: row.enabled,
    }
  } else {
    ruleForm.value = { id: 0, name: '', kind: 'domain_expire', offsetList: [60, 30, 7, 1], channelIdList: [], enabled: true }
  }
  ruleDialog.value = true
}

async function saveRule() {
  const f = ruleForm.value
  if (!f.name || !f.offsetList.length || !f.channelIdList.length) {
    ElMessage.warning('请完整填写名称、提前天数与通知渠道')
    return
  }
  const payload = {
    id: f.id,
    name: f.name,
    kind: f.kind || 'domain_expire',
    offsets: [...f.offsetList].sort((a, b) => b - a).join(','),
    channel_ids: JSON.stringify(f.channelIdList),
    enabled: f.enabled,
  }
  if (f.id) {
    await updateRule(f.id, payload)
  } else {
    await createRule(payload)
  }
  ElMessage.success('已保存')
  ruleDialog.value = false
  await load()
}

async function toggleRule(row, v) {
  await updateRule(row.id, { ...row, enabled: v, channel_ids: row.channel_ids })
  await load()
}

async function doDeleteRule(row) {
  await ElMessageBox.confirm(`确定删除规则「${row.name}」？`, '删除确认', { type: 'warning' })
  await deleteRule(row.id)
  await load()
}

async function doRunCheck() {
  checking.value = true
  try {
    const res = await runAlertCheck()
    ElMessage.success(`检查完成，本次发送 ${res.data.alerts_sent} 条告警`)
    await load()
  } finally {
    checking.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.section {
  margin-bottom: 16px;
}
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.tab-toolbar {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-bottom: 10px;
}
.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
}
.tag-item {
  margin-right: 4px;
}
.config-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}
</style>
