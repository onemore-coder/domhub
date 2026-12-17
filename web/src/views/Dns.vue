<template>
  <div class="dns-page">
    <el-card shadow="never" class="toolbar-card">
      <div class="toolbar">
        <el-select v-model="accountFilter" style="width: 190px">
          <el-option :value="0" label="全部账号" />
          <el-option v-for="a in accounts" :key="a.id" :value="a.id" :label="`${a.name}（${a.provider}）`" />
        </el-select>
        <el-input
          v-model="keyword" placeholder="搜索域名" style="width: 260px" clearable
          :prefix-icon="Search"
        />
        <el-button :icon="Refresh" :loading="refreshing" @click="doRefresh()">同步缓存</el-button>
        <div class="spacer" />
        <span v-if="!loading && zonesAll.length" class="zones-summary">
          共 {{ groupedZones.length }} 个托管域名（{{ filteredZones.length }} 个 Zone），来自 {{ zoneAccountCount }} 个云账号
          <template v-if="latestSyncedAt">· 缓存更新于 {{ relativeTime(latestSyncedAt) }}</template>
        </span>
      </div>
    </el-card>

    <el-card shadow="never">
      <el-table ref="zoneTableRef" :data="pagedZones" v-loading="loading" stripe row-key="key" @row-click="onRowClick">
        <el-table-column type="expand">
          <template #default="{ row }">
            <div class="zone-expand">
              <div v-for="z in row.accounts" :key="z.id" class="zone-expand-row">
                <span class="ze-account">{{ z.account_name }}</span>
                <el-tag size="small" effect="plain">{{ providerLabel(z.provider) }}</el-tag>
                <span class="ze-count">{{ z.record_count }} 条记录</span>
                <span class="synced-at">{{ formatTime(z.synced_at) }}</span>
                <span class="ze-actions">
                  <el-button link type="primary" size="small" @click.stop="goRecords(z)">解析</el-button>
                  <el-button link type="warning" size="small" @click.stop="goRecords(z, true)">快照</el-button>
                </span>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="托管域名" min-width="220">
          <template #default="{ row }">
            <el-link type="primary" :underline="false" @click.stop="onRowClick(row)">{{ row.name }}</el-link>
          </template>
        </el-table-column>
        <el-table-column label="云账号" min-width="160">
          <template #default="{ row }">
            <template v-if="row.multi">{{ row.accountNames.join(' / ') }}</template>
            <template v-else>{{ row.accounts[0].account_name }}</template>
          </template>
        </el-table-column>
        <el-table-column label="厂商" width="150">
          <template #default="{ row }">
            <el-tag v-for="p in row.providers" :key="p" size="small" effect="plain" class="kind-tag">
              {{ providerLabel(p) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="解析记录" width="100" align="center">
          <template #default="{ row }">{{ row.recordTotal }}</template>
        </el-table-column>
        <el-table-column label="缓存时间" width="170">
          <template #default="{ row }">
            <span class="synced-at">{{ formatTime(row.latestSynced) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="{ row }">
            <template v-if="!row.multi">
              <el-button link type="primary" @click.stop="goRecords(row.accounts[0])">解析</el-button>
              <el-button link type="warning" @click.stop="goRecords(row.accounts[0], true)">快照</el-button>
            </template>
            <el-button v-else link type="primary" @click.stop="toggleExpand(row)">展开选择</el-button>
          </template>
        </el-table-column>
        <template #empty>
          <el-empty
            :description="accounts.length
              ? (keyword || accountFilter ? '没有匹配的托管域名' : '暂无缓存数据，点击「同步缓存」从云厂商拉取')
              : '请先在「云账号」页接入云账号'"
          />
        </template>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="groupedZones.length"
        :page-sizes="[20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        class="pagination"
      />
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Refresh, Search } from '@element-plus/icons-vue'
import { listAccounts, listDNSZones, refreshDNSZones } from '../api/domhub'

const route = useRoute()
const router = useRouter()

const accounts = ref([])
const accountFilter = ref(0) // 0 = 全部账号
const keyword = ref('')
const zonesAll = ref([]) // 缓存视图：{ id, cloud_account_id, account_name, provider, name, record_count, synced_at }
const loading = ref(false)
const refreshing = ref(false)

const providerLabel = (p) => ({ aliyun: '阿里云', tencent: '腾讯云', aws: 'AWS', cloudflare: 'Cloudflare' }[p] || p)

const filteredZones = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return zonesAll.value
    .filter((z) => !accountFilter.value || z.cloud_account_id === accountFilter.value)
    .filter((z) => !kw || z.name.toLowerCase().includes(kw))
})

// 按域名聚合：同一域名托管在多个账号（双托管）时合并一行，展开后按账号操作
const groupedZones = computed(() => {
  const groups = new Map()
  for (const z of filteredZones.value) {
    let g = groups.get(z.name)
    if (!g) {
      g = {
        key: z.name, name: z.name, accounts: [],
        recordTotal: 0, providers: [], accountNames: [], latestSynced: '', multi: false,
      }
      groups.set(z.name, g)
    }
    g.accounts.push(z)
    g.recordTotal += z.record_count || 0
    if (!g.providers.includes(z.provider)) g.providers.push(z.provider)
    if (!g.accountNames.includes(z.account_name)) g.accountNames.push(z.account_name)
    if (z.synced_at > g.latestSynced) g.latestSynced = z.synced_at
  }
  const list = [...groups.values()]
  for (const g of list) g.multi = g.accounts.length > 1
  return list
})

// 本地分页（数据来自镜像缓存，过滤条件变化时回到第一页）
const page = ref(1)
const pageSize = ref(20)
const pagedZones = computed(() =>
  groupedZones.value.slice((page.value - 1) * pageSize.value, page.value * pageSize.value),
)
watch([keyword, accountFilter], () => {
  page.value = 1
})

const zoneAccountCount = computed(() => new Set(filteredZones.value.map((z) => z.cloud_account_id)).size)
const latestSyncedAt = computed(() =>
  filteredZones.value.reduce((acc, z) => (z.synced_at > acc ? z.synced_at : acc), ''))

const zoneTableRef = ref(null)

// 单账号行点击直接进入解析；多账号（双托管）行点击展开选择账号
function onRowClick(row) {
  if (row.multi) toggleExpand(row)
  else goRecords(row.accounts[0])
}

function toggleExpand(row) {
  zoneTableRef.value?.toggleRowExpansion(row)
}

onMounted(async () => {
  try {
    const res = await listAccounts()
    accounts.value = (res.data?.items || []).filter((a) => a.status === 1)
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '拉取云账号列表失败')
  }
  await loadCachedZones()
  // 从详情页改完记录跳回时，静默刷新该账号的记录数
  if (route.query.refresh_account) {
    doRefresh(Number(route.query.refresh_account), true)
  }
})

// 读取本地缓存（不发厂商 API 请求，秒开）
async function loadCachedZones() {
  loading.value = true
  try {
    const res = await listDNSZones()
    zonesAll.value = res.data || []
  } catch (e) {
    ElMessage.error(e.response?.data?.message || '拉取托管域名缓存失败')
  } finally {
    loading.value = false
  }
}

// 同步缓存：回源各厂商 API（后端串行限流），完成后重载列表。
// accountID=0 刷新全部；silent 用于返回页面时的静默单账号刷新。
async function doRefresh(accountID = 0, silent = false) {
  refreshing.value = true
  try {
    const res = await refreshDNSZones(accountID)
    const { accounts: accs, zones } = res.data || {}
    if (!silent) {
      ElMessage.success(`已同步 ${accs || 0} 个账号、${zones || 0} 个托管域名`)
    }
    await loadCachedZones()
  } catch (e) {
    if (!silent) {
      ElMessage.error(e.response?.data?.message || '同步缓存失败')
    }
    await loadCachedZones()
  } finally {
    refreshing.value = false
  }
}

function formatTime(t) {
  if (!t) return '—'
  return t.replace('T', ' ').slice(0, 19)
}

function relativeTime(t) {
  if (!t) return ''
  const diff = (Date.now() - new Date(t).getTime()) / 1000
  if (diff < 60) return '刚刚'
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  return `${Math.floor(diff / 86400)} 天前`
}

function goRecords(row, withSnapshot) {
  const query = { account_id: row.cloud_account_id, zone: row.name }
  if (withSnapshot) query.snapshot = '1'
  router.push({ path: '/dns/records', query })
}
</script>

<style scoped>
.toolbar-card {
  margin-bottom: 16px;
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
}
.spacer {
  flex: 1;
}
.zones-summary {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.synced-at {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}
.kind-tag {
  margin-right: 4px;
}
.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}
:deep(.el-table__row) {
  cursor: pointer;
}
.zone-expand {
  padding: 4px 12px;
}
.zone-expand-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 6px 0;
  border-bottom: 1px dashed var(--el-border-color-lighter);
}
.zone-expand-row:last-child {
  border-bottom: none;
}
.ze-account {
  min-width: 140px;
  font-size: 13px;
  color: var(--el-text-color-primary);
}
.ze-count {
  font-size: 13px;
  color: var(--el-text-color-regular);
}
.ze-actions {
  margin-left: auto;
}
</style>
