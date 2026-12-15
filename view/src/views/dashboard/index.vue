<template>
  <div class="kami-page">
    <div class="kami-page-header">
      <div class="kami-page-header-left">
        <h1 class="kami-h1">
          欢迎回来，{{ userStore.user?.nickname || userStore.user?.username }}
        </h1>
        <p class="kami-subtext">
          当前拥有 {{ userStore.user?.roles?.length || 0 }} 个角色、{{ userStore.permsCodes.length }} 项按钮权限与 {{ userStore.apiOperations.length }} 项受控后端接口。
        </p>
      </div>
      <div class="kami-page-actions">
        <a-button type="secondary" @click="router.push('/profile')">个人中心</a-button>
        <a-button type="primary" :loading="loading" @click="loadOverview">刷新数据</a-button>
      </div>
    </div>

    <!-- Kami 四列关键指标条（垂直堆叠，墨蓝数字 + tabular-nums） -->
    <section class="metrics-grid">
      <div class="kami-panel-compact metric-tile">
        <div class="metric-label">系统用户总数</div>
        <div class="metric-value kami-num">{{ metrics.users }}</div>
        <div class="kami-meta">活跃账户（已过滤软删除）</div>
      </div>

      <div class="kami-panel-compact metric-tile">
        <div class="metric-label">RBAC 角色节点</div>
        <div class="metric-value kami-num">{{ metrics.roles }}</div>
        <div class="kami-meta">支持父子角色树与仓库数据权限</div>
      </div>

      <div class="kami-panel-compact metric-tile">
        <div class="metric-label">受控 API 资源</div>
        <div class="metric-value kami-num">{{ metrics.apis }}</div>
        <div class="kami-meta">以 Kratos Operation 精确鉴权</div>
      </div>

      <div class="kami-panel-compact metric-tile">
        <div class="metric-label">写操作审计记录</div>
        <div class="metric-value kami-num">{{ metrics.logs }}</div>
        <div class="kami-meta">异步落库并关联 Jaeger TraceID</div>
      </div>
    </section>

    <!-- 快捷入口与近期操作审计 -->
    <section class="dashboard-split">
      <div class="kami-panel">
        <div class="panel-head">
          <div>
            <h2 class="kami-h2">近期关键写操作审计</h2>
            <p class="kami-meta">展示最近 8 条 POST / PUT / PATCH / DELETE 请求与链路追踪 ID</p>
          </div>
          <a-button
            v-if="hasAuditRoute"
            type="text"
            size="small"
            @click="router.push('/system/operation-log')"
          >
            查看全部
          </a-button>
        </div>

        <a-table
          :data="recentLogs"
          :loading="loading"
          :pagination="false"
          row-key="id"
          size="small"
        >
          <template #columns>
            <a-table-column title="操作人" data-index="username" :width="110">
              <template #cell="{ record }">
                {{ record.username || '匿名' }}
              </template>
            </a-table-column>
            <a-table-column title="请求接口" data-index="path">
              <template #cell="{ record }">
                <span class="kami-tag kami-tag-neutral" style="margin-right: 6px">{{ record.method }}</span>
                <span class="kami-code">{{ record.path }}</span>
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
            <a-table-column title="耗时" :width="88">
              <template #cell="{ record }">
                <span class="kami-num kami-meta">{{ record.latencyMs || 0 }} ms</span>
              </template>
            </a-table-column>
            <a-table-column title="TraceID" :width="140">
              <template #cell="{ record }">
                <a-button
                  v-if="record.traceId"
                  type="text"
                  size="mini"
                  @click="copyTrace(record.traceId)"
                >
                  {{ record.traceId.slice(0, 12) }}…
                </a-button>
                <span v-else class="kami-meta">—</span>
              </template>
            </a-table-column>
          </template>
          <template #empty>
            <div class="empty-note">暂无审计记录或当前角色未授权查看审计日志</div>
          </template>
        </a-table>
      </div>

      <div class="kami-panel">
        <div class="panel-head">
          <div>
            <h2 class="kami-h2">基础模块导航</h2>
            <p class="kami-meta">基于当前登录角色的动态授权菜单</p>
          </div>
        </div>

        <div class="shortcut-list">
          <button
            v-for="item in quickEntries"
            :key="item.path"
            type="button"
            class="shortcut-item"
            @click="item.path && router.push(item.path)"
          >
            <div class="shortcut-icon">
              <component :is="resolveMenuIcon(item.icon)" />
            </div>
            <div class="shortcut-text">
              <div class="shortcut-title">{{ item.title }}</div>
              <div class="kami-meta">{{ item.path }}</div>
            </div>
            <icon-right class="shortcut-arrow" />
          </button>
        </div>

        <div class="arch-note">
          <div class="kami-h3" style="margin-bottom: 6px">底座运行时特性</div>
          <ul class="arch-list">
            <li>Token 过期自动无感刷新，被管理员禁用/改密立即秒踢</li>
            <li>所有写请求响应头均回传 <code class="kami-code">X-Trace-Id</code></li>
            <li>后续扩展 WMS 仓库/库存/出入库服务可直接沿用当前菜单与按钮体系</li>
          </ul>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Message } from '@arco-design/web-vue'
import { listApisApi, listOperationLogsApi, listRolesApi, listUsersApi } from '@/api/system'
import { useUserStore } from '@/stores/user'
import type { MenuInfo, OperationLogInfo, RoleInfo } from '@/types/iam'
import { toNum } from '@/types/iam'
import { resolveMenuIcon } from '@/utils/icon'

defineOptions({ name: 'Dashboard' })

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const recentLogs = ref<OperationLogInfo[]>([])

const metrics = reactive<{
  users: string | number
  roles: string | number
  apis: string | number
  logs: string | number
}>({
  users: '—',
  roles: '—',
  apis: '—',
  logs: '—',
})

function countRoleTree(nodes: RoleInfo[]): number {
  return nodes.reduce((sum, n) => sum + 1 + countRoleTree(n.children || []), 0)
}

const quickEntries = computed(() => {
  const flat: MenuInfo[] = []
  const walk = (nodes: MenuInfo[]) => {
    for (const n of nodes) {
      if (n.type === 2 && !n.hidden && n.path && n.path !== '/dashboard') {
        flat.push(n)
      }
      if (n.children?.length) walk(n.children)
    }
  }
  walk(userStore.menus)
  return flat.slice(0, 6)
})

const hasAuditRoute = computed(() => quickEntries.value.some((m) => m.path === '/system/operation-log'))

async function loadOverview() {
  loading.value = true
  try {
    const [uRes, rRes, aRes, lRes] = await Promise.allSettled([
      listUsersApi({ page: 1, page_size: 1 }, true),
      listRolesApi(undefined, true),
      listApisApi({ page: 1, page_size: 1 }, true),
      listOperationLogsApi({ page: 1, page_size: 8 }, true),
    ])

    metrics.users = uRes.status === 'fulfilled' ? toNum(uRes.value.total, 0) : '—'
    metrics.roles = rRes.status === 'fulfilled' ? countRoleTree(rRes.value.items || []) : '—'
    metrics.apis = aRes.status === 'fulfilled' ? toNum(aRes.value.total, 0) : '—'
    if (lRes.status === 'fulfilled') {
      metrics.logs = toNum(lRes.value.total, 0)
      recentLogs.value = lRes.value.items || []
    } else {
      metrics.logs = '—'
      recentLogs.value = []
    }
  } finally {
    loading.value = false
  }
}

async function copyTrace(traceId: string) {
  try {
    await navigator.clipboard.writeText(traceId)
    Message.success(`已复制 TraceID: ${traceId}`)
  } catch {
    Message.info(traceId)
  }
}

onMounted(() => {
  loadOverview()
})
</script>

<style scoped>
.metrics-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.metric-tile {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.metric-label {
  font-size: 12.5px;
  color: var(--kami-olive);
}

.metric-value {
  font-family: var(--kami-serif);
  font-size: 28px;
  font-weight: 500;
  color: var(--kami-brand);
  line-height: 1.2;
}

.dashboard-split {
  display: grid;
  grid-template-columns: 1.45fr 0.85fr;
  gap: 16px;
  align-items: start;
}

.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.empty-note {
  padding: 28px 0;
  text-align: center;
  color: var(--kami-stone);
  font-size: 13px;
}

.shortcut-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.shortcut-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--kami-border-soft);
  border-radius: 6px;
  background-color: var(--kami-parchment);
  cursor: pointer;
  text-align: left;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.shortcut-item:hover {
  border-color: var(--kami-brand);
  background-color: var(--kami-quiet-fill);
}

.shortcut-icon {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  background-color: var(--kami-ivory);
  color: var(--kami-brand);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.shortcut-text {
  flex: 1;
  min-width: 0;
}

.shortcut-title {
  font-size: 13.5px;
  font-weight: 500;
  color: var(--kami-ink);
}

.shortcut-arrow {
  color: var(--kami-stone);
  font-size: 12px;
}

.arch-note {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid var(--kami-border);
}

.arch-list {
  margin: 0;
  padding-left: 18px;
  color: var(--kami-olive);
  font-size: 13px;
  line-height: 1.75;
}

@media (max-width: 1100px) {
  .metrics-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .dashboard-split {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 600px) {
  .metrics-grid {
    grid-template-columns: 1fr;
  }
}
</style>
