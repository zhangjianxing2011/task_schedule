<template>
  <div class="dashboard-page">
    <div class="welcome-banner">
      <div class="banner-text">
        <h2>欢迎回来，{{ userStore.profile?.username }} 👋</h2>
        <p>系统已持续为您监控域名证书及待办到期状态，如有到期将自动通过 Telegram 推送提醒。</p>
      </div>
      <div class="banner-actions">
        <el-button type="primary" :icon="Plus" @click="$router.push('/domains')">添加域名</el-button>
        <el-button type="info" :icon="Cpu" @click="$router.push('/api-monitors')">接口检测</el-button>
        <el-button type="success" :icon="Key" @click="$router.push('/totp')">谷歌验证器</el-button>
        <el-button type="warning" :icon="Calendar" @click="$router.push('/todos')">创建待办</el-button>
      </div>
    </div>

    <!-- Stat Cards -->
    <el-row :gutter="20" class="stat-cards">
      <el-col :xs="24" :sm="12" :md="8" :lg="4" class="stat-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon icon-blue"><Connection /></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.domainTotal }}</div>
            <div class="stat-label">监控域名</div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="8" :lg="5" class="stat-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon icon-orange"><WarningFilled /></div>
          <div class="stat-info">
            <div class="stat-value text-orange">{{ stats.domainExpiringSoon }}</div>
            <div class="stat-label">30天内到期域名</div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="8" :lg="5" class="stat-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon icon-purple"><Key /></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.totpCount }}</div>
            <div class="stat-label">谷歌双重验证器</div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="8" :lg="5" class="stat-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon icon-green"><Calendar /></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.todoPending }}</div>
            <div class="stat-label">待处理事项</div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :sm="12" :md="8" :lg="5" class="stat-col">
        <el-card shadow="hover" class="stat-card">
          <div class="stat-icon icon-cyan"><Bell /></div>
          <div class="stat-info">
            <div class="stat-value">{{ stats.notifyTodayCount }}</div>
            <div class="stat-label">今日推送提醒</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Content Sections -->
    <el-row :gutter="20" class="content-row">
      <el-col :xs="24" :lg="14">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span class="header-title">
                <el-icon><Connection /></el-icon>
                <span>域名与证书状态概览</span>
              </span>
              <el-button link type="primary" @click="$router.push('/domains')">查看全部</el-button>
            </div>
          </template>
          <el-table :data="recentDomains" stripe style="width: 100%" empty-text="暂无监控域名">
            <el-table-column prop="domain" label="域名" min-width="180">
              <template #default="{ row }">
                <span class="font-bold">{{ row.domain }}</span>
              </template>
            </el-table-column>
            <el-table-column label="SSL 证书到期" min-width="140">
              <template #default="{ row }">
                <span :class="getExpiryClass(row.sslExpireAt)">
                  {{ formatDate(row.sslExpireAt) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="域名注册到期" min-width="140">
              <template #default="{ row }">
                <span :class="getExpiryClass(row.domainExpireAt)">
                  {{ formatDate(row.domainExpireAt) }}
                </span>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="10">
        <el-card shadow="hover" class="section-card">
          <template #header>
            <div class="card-header">
              <span class="header-title">
                <el-icon><Calendar /></el-icon>
                <span>待办提醒 (近期到期)</span>
              </span>
              <el-button link type="primary" @click="$router.push('/todos')">查看全部</el-button>
            </div>
          </template>
          <el-table :data="recentTodos" stripe style="width: 100%" empty-text="暂无待办事项">
            <el-table-column prop="title" label="事项名称" min-width="140" />
            <el-table-column prop="category" label="分类" width="100">
              <template #default="{ row }">
                <el-tag size="small">{{ row.category || '默认' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="到期日期" width="120">
              <template #default="{ row }">
                <span :class="getExpiryClass(row.expireAt)">
                  {{ formatDateOnly(row.expireAt) }}
                </span>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import {
  Connection,
  WarningFilled,
  Key,
  Calendar,
  Bell,
  Plus,
  Cpu,
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { useUserStore } from '../../store/user'
import { getDashboardStatsApi, type DashboardStats } from '../../api/notification'
import { getDomainListApi, type DomainItem } from '../../api/domain'
import { getTodoListApi, type TodoItem } from '../../api/todo'

const userStore = useUserStore()

const stats = ref<DashboardStats>({
  domainTotal: 0,
  domainExpiringSoon: 0,
  todoPending: 0,
  todoExpiringSoon: 0,
  totpCount: 0,
  notifyTodayCount: 0,
})

const recentDomains = ref<DomainItem[]>([])
const recentTodos = ref<TodoItem[]>([])

async function loadData() {
  try {
    const s: any = await getDashboardStatsApi()
    if (s) stats.value = s

    const dRes: any = await getDomainListApi({ page: 1, pageSize: 5 })
    if (dRes && dRes.items) recentDomains.value = dRes.items

    const tRes: any = await getTodoListApi({ page: 1, pageSize: 5, status: 'pending' })
    if (tRes && tRes.items) recentTodos.value = tRes.items
  } catch (e) {
    // handled
  }
}

function formatDate(dateStr: string | null) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD')
}

function formatDateOnly(dateStr: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD')
}

function getExpiryClass(dateStr: string | null) {
  if (!dateStr) return ''
  const days = dayjs(dateStr).diff(dayjs(), 'day')
  if (days < 0) return 'text-danger'
  if (days <= 7) return 'text-danger'
  if (days <= 30) return 'text-warning'
  return 'text-success'
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.dashboard-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.welcome-banner {
  background: #ffffff;
  border-radius: 12px;
  padding: 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid #ebeef5;
}

.banner-text h2 {
  margin: 0 0 8px;
  font-size: 20px;
  color: #303133;
}

.banner-text p {
  margin: 0;
  color: #909399;
  font-size: 14px;
}

.banner-actions {
  display: flex;
  gap: 12px;
}

.stat-cards {
  margin-top: 4px;
}

.stat-col {
  margin-bottom: 12px;
}

.stat-card {
  border-radius: 10px;
  display: flex;
  align-items: center;
}

.stat-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 18px 20px;
  width: 100%;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  flex-shrink: 0;
}

.icon-blue { background: rgba(64, 158, 255, 0.12); color: #409eff; }
.icon-orange { background: rgba(230, 162, 60, 0.12); color: #e6a23c; }
.icon-purple { background: rgba(142, 68, 173, 0.12); color: #8e44ad; }
.icon-green { background: rgba(103, 194, 58, 0.12); color: #67c23a; }
.icon-cyan { background: rgba(22, 160, 133, 0.12); color: #16a085; }

.stat-info {
  display: flex;
  flex-direction: column;
}

.stat-value {
  font-size: 24px;
  font-weight: 700;
  color: #303133;
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.text-orange { color: #e6a23c; }
.text-danger { color: #f56c6c; font-weight: 600; }
.text-warning { color: #e6a23c; font-weight: 600; }
.text-success { color: #67c23a; }

.section-card {
  border-radius: 12px;
  min-height: 340px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 15px;
  color: #303133;
}

.font-bold {
  font-weight: 600;
}
</style>
