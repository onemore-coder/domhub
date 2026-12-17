<template>
  <div>
    <el-card shadow="never">
      <template #header>
        <div class="section-header">
          <span>SSH 主机（证书部署目标）</span>
          <div class="toolbar">
            <span class="snap-hint">主机连接信息集中维护，证书部署目标引用这里的主机；凭证加密存储</span>
            <el-button type="primary" size="small" @click="openForm()">添加主机</el-button>
          </div>
        </div>
      </template>

      <el-empty v-if="!machines.length" description="还没有主机，先添加一台（如部署 Nginx 的服务器）" :image-size="90" />
      <el-table v-else :data="machines" stripe size="small">
        <el-table-column prop="name" label="名称" min-width="130" show-overflow-tooltip />
        <el-table-column label="地址" min-width="170" show-overflow-tooltip>
          <template #default="{ row }">
            <code class="addr">{{ row.user }}@{{ row.host }}:{{ row.port || 22 }}</code>
          </template>
        </el-table-column>
        <el-table-column label="认证方式" width="100">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ row.auth_type === 'private_key' ? '私钥' : '密码' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="指纹" min-width="150" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.host_key_fp" class="fp">{{ row.host_key_fp.slice(0, 24) }}…</span>
            <span v-else class="hint-text">未固化（首次连接/测试后记录）</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="statusTag(row.status)">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最近测试" width="150">
          <template #default="{ row }">
            <span v-if="row.last_tested_at">{{ (row.last_tested_at || '').replace('T', ' ').slice(0, 16) }}</span>
            <span v-else class="hint-text">未测试</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" size="small" :loading="testing === row.id" @click="test(row)">测试</el-button>
            <el-button link type="primary" size="small" @click="openDetail(row)">详情</el-button>
            <el-button link size="small" @click="openForm(row)">编辑</el-button>
            <el-button link type="danger" size="small" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑 -->
    <el-dialog v-model="formVisible" :title="form.id ? '编辑主机' : '添加主机'" width="520px">
      <el-form :model="form" label-width="90px">
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="便于识别，如 官网主站 / 网关机" maxlength="64" />
        </el-form-item>
        <el-form-item label="地址" required>
          <el-input v-model="form.host" placeholder="IP 或主机名" style="width: 65%" />
          <el-input-number v-model="form.port" :min="1" :max="65535" controls-position="right" style="width: 30%; margin-left: 5%" />
        </el-form-item>
        <el-form-item label="用户名" required>
          <el-input v-model="form.user" placeholder="root" />
        </el-form-item>
        <el-form-item label="认证方式">
          <el-radio-group v-model="form.auth_type">
            <el-radio value="password">密码</el-radio>
            <el-radio value="private_key">私钥</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="登录密码" v-if="form.auth_type === 'password'">
          <el-input v-model="form.secret.password" type="password" show-password
            :placeholder="form.id ? '留空沿用原密码' : '必填'" />
        </el-form-item>
        <el-form-item label="SSH 私钥" v-else>
          <el-input v-model="form.secret.private_key" type="textarea" :rows="5"
            :placeholder="form.id ? '留空沿用原私钥' : '-----BEGIN OPENSSH PRIVATE KEY-----'" />
        </el-form-item>
        <div class="form-hint dialog-hint">
          <template v-if="!tested">请先点击「测试连接」，通过后才能保存（避免存进一台连不上的主机）。</template>
          <template v-else>连接成功，服务器指纹已记录，点击「保存」完成添加。</template>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="formVisible = false">取消</el-button>
        <el-button :loading="testing" @click="testConn">测试连接</el-button>
        <el-button type="primary" :disabled="!tested" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <!-- 详情：关联目标 + 一键部署 + 部署历史 -->
    <el-drawer v-model="detailVisible" :title="`主机详情 · ${current?.name || ''}`" size="58%">
      <div class="section-header detail-head">
        <div class="detail-meta">
          <code class="addr">{{ current?.user }}@{{ current?.host }}:{{ current?.port || 22 }}</code>
          <el-tag size="small" :type="statusTag(current?.status)">{{ statusLabel(current?.status) }}</el-tag>
        </div>
        <el-button type="primary" size="small" :loading="deployingAll" @click="deployAll">一键部署全部</el-button>
      </div>
      <div v-if="deployAllResults.length" class="deploy-all-result">
        <el-alert v-for="r in deployAllResults" :key="r.deploy_id"
          :title="`${r.name}：${r.ok ? '部署成功' : '失败'}`"
          :type="r.ok ? 'success' : 'error'" :description="r.message || undefined"
          :closable="true" class="result-item" />
      </div>

      <h4 class="sub-title">关联的部署目标</h4>
      <el-empty v-if="!targets.length" description="暂无部署目标引用此主机（在证书申请页的「部署」里添加）" :image-size="70" />
      <el-table v-else :data="targets" size="small">
        <el-table-column prop="cert_domain" label="证书" min-width="150" show-overflow-tooltip />
        <el-table-column prop="name" label="目标名称" min-width="120" show-overflow-tooltip />
        <el-table-column label="类型" width="110">
          <template #default="{ row }">
            <el-tag size="small" effect="plain">{{ typeLabel(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="证书路径" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            <code class="addr">{{ parseCfg(row).cert_path || '—' }}</code>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag size="small" :type="row.status === 'success' ? 'success' : row.status === 'failed' ? 'danger' : 'info'">
              {{ row.status === 'success' ? '成功' : row.status === 'failed' ? '失败' : '未执行' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最近部署" width="150">
          <template #default="{ row }">{{ (row.last_deployed_at || '').replace('T', ' ').slice(0, 16) || '—' }}</template>
        </el-table-column>
      </el-table>

      <h4 class="sub-title">部署历史</h4>
      <el-table :data="logs" size="small" v-loading="logsLoading">
        <el-table-column label="时间" width="150">
          <template #default="{ row }">{{ (row.created_at || '').replace('T', ' ').slice(0, 16) }}</template>
        </el-table-column>
        <el-table-column prop="cert_domain" label="证书" min-width="140" show-overflow-tooltip />
        <el-table-column prop="name" label="目标" min-width="120" show-overflow-tooltip />
        <el-table-column label="结果" width="80">
          <template #default="{ row }">
            <el-tag size="small" :type="row.status === 'success' ? 'success' : 'danger'">
              {{ row.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="message" label="信息" min-width="180" show-overflow-tooltip />
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  listMachines, createMachine, updateMachine, deleteMachine, testMachine,
  testMachineConnection, listMachineTargets, deployMachineAll, listDeployLogs,
} from '../api/domhub'

const machines = ref([])
const formVisible = ref(false)
const saving = ref(false)
const testing = ref(null)

const emptyForm = () => ({
  id: 0, name: '', host: '', port: 22, user: 'root',
  auth_type: 'password', secret: {},
})
const form = ref(emptyForm())

// 测试门禁：连接通过后才能保存；表单关键字段变更后需重新测试
const tested = ref(false)
const pendingFP = ref('')
const testedSig = ref('')
const formSig = () => JSON.stringify([form.value.host, form.value.port, form.value.user, form.value.auth_type, form.value.secret.password || '', form.value.secret.private_key || ''])
watch(formSig, (sig) => {
  if (tested.value && sig !== testedSig.value) {
    tested.value = false
    pendingFP.value = ''
  }
})

const detailVisible = ref(false)
const current = ref(null)
const targets = ref([])
const logs = ref([])
const logsLoading = ref(false)
const deployingAll = ref(false)
const deployAllResults = ref([])

const statusLabel = (s) => ({ never: '未测试', ok: '正常', failed: '异常' }[s] || s || '未测试')
const statusTag = (s) => ({ ok: 'success', failed: 'danger' }[s] || 'info')
const typeLabel = (t) => ({ aliyun_cdn: '阿里云 CDN', tencent_cdn: '腾讯云 CDN', ssh_host: 'SSH 主机' }[t] || t)
const parseCfg = (row) => {
  try { return typeof row.config === 'string' ? JSON.parse(row.config) : row.config || {} } catch { return {} }
}

onMounted(load)

async function load() {
  try {
    const res = await listMachines()
    machines.value = res.data || []
  } catch { /* 拦截器已提示 */ }
}

function openForm(row) {
  if (row) {
    form.value = {
      id: row.id, name: row.name, host: row.host, port: row.port || 22,
      user: row.user, auth_type: row.auth_type || 'password', secret: {},
    }
  } else {
    form.value = emptyForm()
  }
  tested.value = false
  pendingFP.value = ''
  testedSig.value = ''
  formVisible.value = true
}

// 表单直连测试（不落库）：通过后解锁保存按钮
async function testConn() {
  const f = form.value
  if (!f.host.trim() || !f.user.trim()) {
    return ElMessage.warning('地址/用户名为必填')
  }
  testing.value = true
  try {
    const res = await testMachineConnection({
      id: f.id || 0, host: f.host.trim(), port: f.port || 22,
      user: f.user.trim(), auth_type: f.auth_type, secret: f.secret,
    })
    tested.value = true
    testedSig.value = formSig()
    pendingFP.value = res.data?.fingerprint || ''
    ElMessage.success('SSH 连接成功，现在可以保存了')
    await load() // 已有主机时后端顺带回写了测试状态
  } catch { /* 拦截器已提示（含指纹变更警告） */ } finally {
    testing.value = false
  }
}

async function save() {
  const f = form.value
  if (!f.name.trim() || !f.host.trim() || !f.user.trim()) {
    return ElMessage.warning('名称/地址/用户名均为必填')
  }
  if (!tested.value) return ElMessage.warning('请先点击「测试连接」，通过后才能保存')
  saving.value = true
  try {
    const payload = {
      name: f.name.trim(), host: f.host.trim(), port: f.port || 22,
      user: f.user.trim(), auth_type: f.auth_type, secret: f.secret,
      host_key_fp: pendingFP.value || undefined,
    }
    if (f.id) await updateMachine(f.id, payload)
    else await createMachine(payload)
    ElMessage.success('已保存')
    formVisible.value = false
    await load()
  } catch { /* 拦截器已提示 */ } finally {
    saving.value = false
  }
}

async function test(row) {
  testing.value = row.id
  try {
    await testMachine(row.id)
    ElMessage.success('连接成功，指纹已固化')
  } catch { /* 拦截器已提示（含指纹变更警告） */ } finally {
    testing.value = null
    await load()
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(
      `确定删除主机「${row.name}」？仍被部署目标引用时将被拒绝。`,
      '删除主机', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' },
    )
  } catch { return }
  try {
    await deleteMachine(row.id)
    ElMessage.success('已删除')
    await load()
  } catch { /* 拦截器已提示 */ }
}

async function openDetail(row) {
  current.value = row
  deployAllResults.value = []
  detailVisible.value = true
  await loadDetail()
}

async function loadDetail() {
  if (!current.value) return
  logsLoading.value = true
  try {
    const [t, l] = await Promise.all([
      listMachineTargets(current.value.id),
      listDeployLogs({ machine_id: current.value.id, limit: 20 }),
    ])
    targets.value = t.data || []
    logs.value = l.data || []
  } catch { /* 拦截器已提示 */ } finally {
    logsLoading.value = false
  }
}

async function deployAll() {
  deployingAll.value = true
  deployAllResults.value = []
  try {
    const res = await deployMachineAll(current.value.id)
    deployAllResults.value = res.data || []
    const ok = deployAllResults.value.filter((r) => r.ok).length
    ElMessage.success(`部署完成：${ok}/${deployAllResults.value.length} 成功`)
    await load()
    await loadDetail()
  } catch { /* 拦截器已提示 */ } finally {
    deployingAll.value = false
  }
}
</script>

<style scoped>
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
}
.snap-hint {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.addr {
  font-family: ui-monospace, Menlo, Consolas, monospace;
  font-size: 13px;
}
.fp {
  font-family: ui-monospace, Menlo, Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.hint-text {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.form-hint.dialog-hint {
  margin: 0 0 0 90px;
}
.detail-head {
  margin-bottom: 12px;
}
.detail-meta {
  display: flex;
  align-items: center;
  gap: 10px;
}
.deploy-all-result {
  margin-bottom: 12px;
}
.result-item {
  margin-bottom: 6px;
}
.sub-title {
  margin: 18px 0 10px;
  font-size: 14px;
  color: var(--el-text-color-primary);
}
</style>
