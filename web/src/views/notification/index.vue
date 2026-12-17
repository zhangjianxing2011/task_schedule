<template>
  <div class="notification-page">
    <el-card shadow="never" class="table-card">
      <div class="card-header">
        <div class="header-left">
          <el-icon :size="18"><Bell /></el-icon>
          <span>Telegram 推送记录</span>
        </div>
        <div class="header-right">
          <el-button type="primary" plain :icon="Refresh" :loading="loading" @click="loadLogs">
            刷新记录
          </el-button>
        </div>
      </div>

      <!-- Filter Bar -->
      <div class="filter-bar">
        <el-input
          v-model="keyword"
          placeholder="搜索目标名称或推送详情..."
          clearable
          style="width: 220px"
          @clear="handleSearch"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>

        <el-select
          v-model="statusFilter"
          placeholder="推送状态"
          clearable
          style="width: 120px"
          @change="handleSearch"
        >
          <el-option label="全部状态" value="" />
          <el-option label="🟢 推送成功" value="success" />
          <el-option label="🔴 推送失败" value="failed" />
        </el-select>

        <el-select
          v-model="typeFilter"
          placeholder="提醒类型"
          clearable
          style="width: 130px"
          @change="handleSearch"
        >
          <el-option label="全部类型" value="" />
          <el-option label="🔒 SSL 证书" value="domain_ssl" />
          <el-option label="🌐 域名注册" value="domain_whois" />
          <el-option label="⚠️ 域名检测失败" value="domain_check_failed" />
          <el-option label="📋 待办事项" value="todo" />
          <el-option label="⚡ 接口检测" value="api_monitor" />
          <el-option label="🔔 测试消息" value="test" />
        </el-select>

        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="推送开始时间"
          end-placeholder="推送结束时间"
          value-format="YYYY-MM-DD HH:mm:ss"
          style="width: 260px"
          @change="handleSearch"
        />

        <el-button type="primary" plain :icon="Search" @click="handleSearch">查询</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>

      <el-table
        v-loading="loading"
        :data="logs"
        stripe
        style="width: 100%"
        empty-text="暂无推送记录"
      >
        <el-table-column label="提醒类型" width="140">
          <template #default="{ row }">
            <el-tag :type="getTypeTag(row.type)" size="small">
              {{ getTypeText(row.type) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column prop="targetName" label="目标名称" width="200">
          <template #default="{ row }">
            <span class="target-name">{{ row.targetName }}</span>
          </template>
        </el-table-column>

        <el-table-column prop="message" label="推送内容详情" min-width="260">
          <template #default="{ row }">
            <div class="message-preview" :title="row.message">
              {{ row.message }}
            </div>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="120" align="center">
          <template #default="{ row }">
            <el-tag v-if="row.success" type="success" size="small">推送成功</el-tag>
            <el-tooltip v-else :content="row.errorMsg" placement="top">
              <el-tag type="danger" size="small" class="clickable">失败(查看原因)</el-tag>
            </el-tooltip>
          </template>
        </el-table-column>

        <el-table-column label="推送时间" width="180">
          <template #default="{ row }">
            <span>{{ formatDateTime(row.sentAt) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="86" align="center" fixed="right">
          <template #default="{ row }">
            <el-popconfirm
              title="确定从列表中删除这条记录吗？推送统计和提醒去重会保留。"
              width="260"
              confirm-button-text="删除"
              cancel-button-text="取消"
              confirm-button-type="danger"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button
                  link
                  type="danger"
                  :loading="deletingId === row.id"
                  :disabled="deletingId !== null"
                >删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-bar">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadLogs"
          @current-change="loadLogs"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Bell, Refresh, Search } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { deleteNotificationLogApi, getNotificationLogsApi, type NotificationLogItem } from '../../api/notification'

const loading = ref(false)
const deletingId = ref<number | null>(null)
let latestRequest = 0
const logs = ref<NotificationLogItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)

const keyword = ref('')
const statusFilter = ref('')
const typeFilter = ref('')
const dateRange = ref<[string, string] | null>(null)

function handleSearch() {
  currentPage.value = 1
  loadLogs()
}

function handleReset() {
  keyword.value = ''
  statusFilter.value = ''
  typeFilter.value = ''
  dateRange.value = null
  currentPage.value = 1
  loadLogs()
}

async function handleDelete(row: NotificationLogItem) {
  if (deletingId.value !== null) return
  deletingId.value = row.id
  try {
    await deleteNotificationLogApi(row.id)
    ElMessage.success('推送记录已删除')
    await loadLogs()
  } catch {
    // API errors are displayed by the request interceptor.
  } finally {
    deletingId.value = null
  }
}

async function loadLogs(): Promise<void> {
  const requestId = ++latestRequest
  loading.value = true
  try {
    const [startTime, endTime] = dateRange.value || []
    const res: any = await getNotificationLogsApi({
      page: currentPage.value,
      pageSize: pageSize.value,
      keyword: keyword.value,
      status: statusFilter.value,
      type: typeFilter.value,
      startTime,
      endTime,
    })
    if (res && requestId === latestRequest) {
      const lastPage = Math.max(1, Math.ceil(res.total / pageSize.value))
      if (currentPage.value > lastPage) {
        currentPage.value = lastPage
        return await loadLogs()
      }
      logs.value = res.items || []
      total.value = res.total || 0
    }
  } catch (e) {
    // handled
  } finally {
    if (requestId === latestRequest) loading.value = false
  }
}

function getTypeTag(type: string) {
  switch (type) {
    case 'domain_ssl':
      return 'warning'
    case 'domain_whois':
    case 'domain_check_failed':
      return 'danger'
    case 'todo':
      return 'primary'
    case 'api_monitor':
      return 'danger'
    default:
      return 'info'
  }
}

function getTypeText(type: string) {
  switch (type) {
    case 'domain_ssl':
      return 'SSL 证书'
    case 'domain_whois':
      return '域名注册'
    case 'domain_check_failed':
      return '域名检测失败'
    case 'todo':
      return '待办事项'
    case 'api_monitor':
      return '接口检测'
    case 'test':
      return '测试消息'
    default:
      return type
  }
}

function formatDateTime(dateStr: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm:ss')
}

onMounted(() => {
  loadLogs()
})
</script>

<style scoped>
.notification-page {
  display: flex;
  flex-direction: column;
}

.table-card {
  border-radius: 12px;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
}

.target-name {
  font-weight: 600;
  color: #303133;
}

.message-preview {
  font-size: 13px;
  color: #606266;
  white-space: pre-wrap;
  word-break: break-all;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.clickable {
  cursor: pointer;
}

.pagination-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}
</style>
