<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">操作审计日志</h1>
        <p class="kami-subtext">自动异步记录所有 POST / PUT / PATCH / DELETE 写操作，支持按 OpenTelemetry TraceID 一键追溯 Jaeger 调用链</p>
      </div>
    </div>

    <div class="kami-panel">
      <div class="kami-filter-bar">
        <div class="kami-filter-inputs">
          <a-input
            v-model="query.username"
            placeholder="操作员用户名"
            style="width: 150px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-input
            v-model="query.operation"
            placeholder="Operation 关键词"
            style="width: 210px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-input
            v-model="query.traceId"
            placeholder="精确 TraceID"
            style="width: 210px"
            allow-clear
            @press-enter="handleSearch"
          />
          <a-select
            v-model="query.statusCode"
            placeholder="状态码"
            style="width: 120px"
            allow-clear
            @change="handleSearch"
          >
            <a-option :value="200">200 成功</a-option>
            <a-option :value="400">400 参数错</a-option>
            <a-option :value="401">401 未认证</a-option>
            <a-option :value="403">403 无权限</a-option>
            <a-option :value="429">429 限流/锁</a-option>
            <a-option :value="500">500 服务端</a-option>
          </a-select>
          <a-button type="primary" @click="handleSearch">查询</a-button>
          <a-button type="secondary" @click="handleReset">重置</a-button>
        </div>
        <span class="kami-meta kami-num">共 {{ pagination.total }} 条记录</span>
      </div>

      <a-table
        :data="rows"
        :loading="loading"
        :pagination="false"
        row-key="id"
        :scroll="{ x: 1120 }"
      >
        <template #columns>
          <a-table-column title="操作时间" :width="168">
            <template #cell="{ record }">
              <span class="kami-meta kami-num">{{ formatTime(record.createdAt) }}</span>
            </template>
          </a-table-column>

          <a-table-column title="操作员" :width="125">
            <template #cell="{ record }">
              <div>{{ record.username || '匿名' }}</div>
              <div v-if="record.operatorId && record.operatorId !== '0'" class="kami-meta kami-num">
                UID: {{ record.operatorId }}
              </div>
            </template>
          </a-table-column>

          <a-table-column title="请求接口" :width="260">
            <template #cell="{ record }">
              <span class="kami-tag kami-tag-neutral" style="margin-right: 6px">
                {{ record.method }}
              </span>
              <code class="kami-code">{{ record.path }}</code>
              <div class="kami-meta" style="margin-top: 2px">{{ record.operation }}</div>
            </template>
          </a-table-column>

          <a-table-column title="客户端 IP" data-index="clientIp" :width="128">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.clientIp || '—' }}</span>
            </template>
          </a-table-column>

          <a-table-column title="状态" :width="84">
            <template #cell="{ record }">
              <span
                class="kami-tag kami-num"
                :class="toNum(record.statusCode, 200) >= 400 ? 'kami-tag-danger' : 'kami-tag-success'"
              >
                {{ record.statusCode || 200 }}
              </span>
            </template>
          </a-table-column>

          <a-table-column title="耗时" :width="84">
            <template #cell="{ record }">
              <span class="kami-num kami-meta">{{ record.latencyMs || 0 }} ms</span>
            </template>
          </a-table-column>

          <a-table-column title="TraceID" :width="175">
            <template #cell="{ record }">
              <a-space v-if="record.traceId" size="mini">
                <code class="kami-code clickable" @click="copyTrace(record.traceId)">
                  {{ record.traceId.slice(0, 12) }}…
                </code>
                <a-button
                  v-if="jaegerBaseUrl"
                  type="text"
                  size="mini"
                  @click="openJaeger(record.traceId)"
                >
                  Jaeger
                </a-button>
              </a-space>
              <span v-else class="kami-meta">—</span>
            </template>
          </a-table-column>

          <a-table-column title="详情" fixed="right" :width="72">
            <template #cell="{ record }">
              <a-button type="text" size="mini" @click="openDetail(record)">查看</a-button>
            </template>
          </a-table-column>
        </template>
      </a-table>

      <div class="pagination-wrap">
        <a-pagination
          v-model:current="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          show-total
          show-page-size
          @change="fetchList"
          @page-size-change="handlePageSizeChange"
        />
      </div>
    </div>

    <!-- 审计详情抽屉 -->
    <a-drawer
      v-model:visible="detailVisible"
      title="操作审计详情"
      width="500px"
      :footer="false"
    >
      <a-descriptions v-if="activeLog" :column="1" bordered>
        <a-descriptions-item label="日志 ID">{{ activeLog.id }}</a-descriptions-item>
        <a-descriptions-item label="操作时间">{{ formatTime(activeLog.createdAt) }}</a-descriptions-item>
        <a-descriptions-item label="操作员">
          {{ activeLog.username || '匿名' }} (ID: {{ activeLog.operatorId || 0 }})
        </a-descriptions-item>
        <a-descriptions-item label="客户端 IP">{{ activeLog.clientIp || '—' }}</a-descriptions-item>
        <a-descriptions-item label="HTTP 路径">
          <code class="kami-code">{{ activeLog.method }} {{ activeLog.path }}</code>
        </a-descriptions-item>
        <a-descriptions-item label="Kratos Operation">
          <code class="kami-code">{{ activeLog.operation }}</code>
        </a-descriptions-item>
        <a-descriptions-item label="响应状态 / 耗时">
          {{ activeLog.statusCode || 200 }} · {{ activeLog.latencyMs || 0 }} ms
        </a-descriptions-item>
        <a-descriptions-item label="OpenTelemetry TraceID">
          <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
            <code class="kami-code">{{ activeLog.traceId || '—' }}</code>
            <a-button
              v-if="activeLog.traceId"
              type="secondary"
              size="mini"
              @click="copyTrace(activeLog.traceId)"
            >
              复制
            </a-button>
            <a-button
              v-if="activeLog.traceId && jaegerBaseUrl"
              type="primary"
              size="mini"
              @click="openJaeger(activeLog.traceId)"
            >
              在 Jaeger 中打开
            </a-button>
          </div>
        </a-descriptions-item>
        <a-descriptions-item label="错误信息">
          <span :style="activeLog.errorMessage ? 'color: var(--kami-danger)' : ''">
            {{ activeLog.errorMessage || '无' }}
          </span>
        </a-descriptions-item>
      </a-descriptions>
    </a-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Message } from '@arco-design/web-vue'
import { listOperationLogsApi } from '@/api/system'
import type { OperationLogInfo } from '@/types/iam'
import { toNum } from '@/types/iam'

defineOptions({ name: 'OperationLog' })

const jaegerBaseUrl = (import.meta.env.VITE_JAEGER_URL || '').replace(/\/+$/, '')

const loading = ref(false)
const rows = ref<OperationLogInfo[]>([])
const detailVisible = ref(false)
const activeLog = ref<OperationLogInfo | null>(null)

const query = reactive<{
  username: string
  operation: string
  traceId: string
  statusCode?: number
}>({
  username: '',
  operation: '',
  traceId: '',
  statusCode: undefined,
})

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
})

function formatTime(iso?: string): string {
  if (!iso) return '—'
  return iso.replace('T', ' ').replace(/Z|\+\d{2}:\d{2}$/, '').slice(0, 19)
}

async function fetchList() {
  loading.value = true
  try {
    const res = await listOperationLogsApi({
      username: query.username.trim() || undefined,
      operation: query.operation.trim() || undefined,
      trace_id: query.traceId.trim() || undefined,
      status_code: query.statusCode,
      page: pagination.page,
      page_size: pagination.pageSize,
    })
    rows.value = res.items || []
    pagination.total = toNum(res.total, 0)
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  fetchList()
}

function handleReset() {
  query.username = ''
  query.operation = ''
  query.traceId = ''
  query.statusCode = undefined
  handleSearch()
}

function handlePageSizeChange(size: number) {
  pagination.pageSize = size
  pagination.page = 1
  fetchList()
}

function openDetail(log: OperationLogInfo) {
  activeLog.value = log
  detailVisible.value = true
}

async function copyTrace(traceId: string) {
  try {
    await navigator.clipboard.writeText(traceId)
    Message.success(`已复制 TraceID: ${traceId}`)
  } catch {
    Message.info(traceId)
  }
}

function openJaeger(traceId: string) {
  if (!jaegerBaseUrl || !traceId) return
  window.open(`${jaegerBaseUrl}/trace/${encodeURIComponent(traceId)}`, '_blank', 'noopener')
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.pagination-wrap {
  margin-top: 16px;
  display: flex;
  justify-content: flex-end;
}

.clickable {
  cursor: pointer;
}
</style>
