<template>
  <div class="api-monitor-page">
    <!-- Header Stats Cards -->
    <el-row :gutter="16" class="stats-row">
      <el-col :xs="12" :sm="6">
        <el-card
          shadow="hover"
          class="stat-card"
          :class="{ 'stat-active': statusFilter === '' && !dateRange && !keyword }"
          @click="handleQuickFilterStatus('')"
        >
          <div class="stat-value">{{ allStats.total }}</div>
          <div class="stat-label">监控接口总数</div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card
          shadow="hover"
          class="stat-card stat-healthy"
          :class="{ 'stat-active': statusFilter === 'healthy' }"
          @click="handleQuickFilterStatus('healthy')"
        >
          <div class="stat-value">{{ allStats.healthy }}</div>
          <div class="stat-label">正常运行</div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card
          shadow="hover"
          class="stat-card stat-failed"
          :class="{ 'stat-active': statusFilter === 'failed' }"
          @click="handleQuickFilterStatus('failed')"
        >
          <div class="stat-value">{{ allStats.failed }}</div>
          <div class="stat-label">异常告警 (已推送)</div>
        </el-card>
      </el-col>
      <el-col :xs="12" :sm="6">
        <el-card
          shadow="hover"
          class="stat-card stat-disabled"
          :class="{ 'stat-active': statusFilter === 'disabled' }"
          @click="handleQuickFilterStatus('disabled')"
        >
          <div class="stat-value">{{ allStats.disabled }}</div>
          <div class="stat-label">已停用</div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Main Content Card -->
    <el-card shadow="never" class="table-card">
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <el-input
              v-model="keyword"
              placeholder="搜索接口名称或 URL..."
              clearable
              style="width: 210px"
              @clear="loadData"
              @keyup.enter="loadData"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <el-select
              v-model="statusFilter"
              placeholder="状态筛选"
              clearable
              style="width: 120px"
              @change="loadData"
            >
              <el-option label="全部状态" value="" />
              <el-option label="🟢 正常" value="healthy" />
              <el-option label="🔴 失败" value="failed" />
              <el-option label="⚪ 待检测" value="pending" />
              <el-option label="已停用" value="disabled" />
            </el-select>
            <el-date-picker
              v-model="dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始时间"
              end-placeholder="结束时间"
              value-format="YYYY-MM-DD HH:mm:ss"
              style="width: 260px"
              @change="loadData"
            />
            <el-button type="primary" plain :icon="Search" @click="loadData">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </div>
          <div class="header-right">
            <el-button type="primary" :icon="Plus" @click="handleOpenCreate">
              新建接口检测
            </el-button>
            <el-button :icon="Refresh" @click="loadData" :loading="loading">
              刷新
            </el-button>
          </div>
        </div>
      </template>

      <!-- Monitor List Table -->
      <el-table :data="list" v-loading="loading" stripe style="width: 100%">
        <!-- Status -->
        <el-table-column label="状态" width="110" align="center">
          <template #default="{ row }">
            <el-tag v-if="!row.enabled" type="info" size="small" effect="plain">
              已停用
            </el-tag>
            <el-tag
              v-else-if="row.lastStatus === 'healthy'"
              type="success"
              size="small"
            >
              🟢 正常
            </el-tag>
            <el-tag
              v-else-if="row.lastStatus === 'failed'"
              type="danger"
              size="small"
            >
              🔴 失败
            </el-tag>
            <el-tag v-else type="warning" size="small" effect="plain">
              ⚪ 待检测
            </el-tag>
          </template>
        </el-table-column>

        <!-- Method & Name -->
        <el-table-column label="接口名称" min-width="170">
          <template #default="{ row }">
            <div class="name-col">
              <el-tag :type="getMethodTagType(row.method)" size="small" effect="dark" class="method-tag">
                {{ row.method }}
              </el-tag>
              <span class="monitor-name" :title="row.name">{{ row.name }}</span>
            </div>
            <div class="monitor-url" :title="row.url">{{ row.url }}</div>
          </template>
        </el-table-column>

        <!-- Schedule -->
        <el-table-column label="执行周期" width="145" align="center">
          <template #default="{ row }">
            <el-tooltip v-if="row.useCron" :content="'Cron 表达式: ' + row.cronSpec + (row.nextCheckAt ? (' | 下次: ' + formatTime(row.nextCheckAt)) : '')" placement="top">
              <el-tag size="small" type="warning" effect="plain" class="cron-tag">
                ⏱️ {{ row.cronSpec }}
              </el-tag>
            </el-tooltip>
            <el-tag v-else size="small" type="info" effect="plain">
              每 {{ formatInterval(row.intervalMinutes) }}
            </el-tag>
          </template>
        </el-table-column>

        <!-- Response Time -->
        <el-table-column label="耗时" width="100" align="center">
          <template #default="{ row }">
            <span v-if="row.lastLatencyMs > 0" :class="getLatencyClass(row.lastLatencyMs)">
              ⚡ {{ row.lastLatencyMs }}ms
            </span>
            <span v-else style="color: #909399">-</span>
          </template>
        </el-table-column>

        <!-- Assertion Rule -->
        <el-table-column label="校验规则" min-width="180">
          <template #default="{ row }">
            <div class="rule-box">
              <div v-if="row.expectedStatus > 0" class="rule-item">
                <span>状态码: </span>
                <el-tag size="small" effect="plain" type="success">{{ row.expectedStatus }}</el-tag>
              </div>
              <div v-if="row.assertTarget" class="rule-item">
                <span class="assert-type-text">{{ getAssertTypeLabel(row.assertType) }}:</span>
                <code class="assert-code" :title="row.assertTarget">{{ row.assertTarget }}</code>
              </div>
            </div>
          </template>
        </el-table-column>

        <!-- Last Checked At -->
        <el-table-column label="最近检测时间" width="165" align="center">
          <template #default="{ row }">
            <span v-if="row.lastCheckAt" style="font-size: 13px; color: #606266">
              {{ formatTime(row.lastCheckAt) }}
            </span>
            <span v-else style="color: #909399">未检测</span>
          </template>
        </el-table-column>

        <!-- Enable Switch -->
        <el-table-column label="启用" width="80" align="center">
          <template #default="{ row }">
            <el-switch
              v-model="row.enabled"
              size="small"
              @change="handleToggleEnabled(row)"
            />
          </template>
        </el-table-column>

        <!-- Operations -->
        <el-table-column label="操作" width="230" fixed="right" align="center">
          <template #default="{ row }">
            <el-button
              type="primary"
              link
              size="small"
              :icon="CaretRight"
              :loading="checkingId === row.id"
              @click="handleCheckNow(row)"
            >
              立即检测
            </el-button>
            <el-button
              type="info"
              link
              size="small"
              :icon="Document"
              @click="handleViewDetail(row)"
            >
              日志快照
            </el-button>
            <el-button
              type="primary"
              link
              size="small"
              :icon="Edit"
              @click="handleEdit(row)"
            >
              编辑
            </el-button>
            <el-popconfirm
              title="确定删除该接口监控任务吗？"
              @confirm="handleDelete(row.id)"
            >
              <template #reference>
                <el-button type="danger" link size="small" :icon="Delete">
                  删除
                </el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Create / Edit Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑接口检测任务' : '新建接口检测任务'"
      width="680px"
      destroy-on-close
    >
      <el-form label-position="top">
        <el-tabs v-model="activeTab">
          <!-- Tab 1: Basic Config -->
          <el-tab-pane label="基本信息" name="basic">
            <el-row :gutter="16">
              <el-col :span="16">
                <el-form-item label="监控任务名称" required>
                  <el-input
                    v-model="form.name"
                    placeholder="例如: 用户登录服务接口健康检查"
                  />
                </el-form-item>
              </el-col>
              <el-col :span="8">
                <el-form-item label="请求方式" required>
                  <el-select v-model="form.method" style="width: 100%">
                    <el-option label="GET" value="GET" />
                    <el-option label="POST" value="POST" />
                    <el-option label="PUT" value="PUT" />
                    <el-option label="DELETE" value="DELETE" />
                    <el-option label="PATCH" value="PATCH" />
                    <el-option label="HEAD" value="HEAD" />
                  </el-select>
                </el-form-item>
              </el-col>
            </el-row>

            <el-form-item label="目标请求 URL" required>
              <el-input
                v-model="form.url"
                placeholder="https://api.example.com/health（省略协议时默认使用 HTTPS）"
              />
            </el-form-item>

            <!-- Schedule Execution Rules -->
            <div class="schedule-section">
              <div class="schedule-header">
                <span class="schedule-title">调度执行规则</span>
                <el-checkbox v-model="form.useCron" label="使用 Cron 表达式自定义调度" />
              </div>

              <!-- Option A: Fixed Interval -->
              <div v-if="!form.useCron" class="schedule-mode-body">
                <el-form-item label="执行周期 (固定时间间隔)">
                  <el-select v-model="form.intervalMinutes" style="width: 100%">
                    <el-option :value="1" label="每 1 分钟 (调试用)" />
                    <el-option :value="3" label="每 3 分钟" />
                    <el-option :value="5" label="每 5 分钟 (高频)" />
                    <el-option :value="10" label="每 10 分钟 (推荐)" />
                    <el-option :value="15" label="每 15 分钟" />
                    <el-option :value="30" label="每 30 分钟" />
                    <el-option :value="60" label="每 1 小时" />
                    <el-option :value="120" label="每 2 小时" />
                    <el-option :value="360" label="每 6 小时" />
                    <el-option :value="720" label="每 12 小时" />
                    <el-option :value="1440" label="每 24 小时 (每天一次)" />
                  </el-select>
                </el-form-item>
              </div>

              <!-- Option B: Cron Expression -->
              <div v-else class="schedule-mode-body cron-mode-box">
                <el-form-item label="Cron 表达式" required>
                  <el-input
                    v-model="form.cronSpec"
                    placeholder="例如: */5 * * * * (每5分钟) 或 0 9 * * 1-5 (工作日早9点)"
                    clearable
                  />
                  <div class="cron-presets">
                    <span class="presets-title">快捷填入常用示例:</span>
                    <el-tag size="small" class="clickable-tag" @click="form.cronSpec = '*/5 * * * *'">每 5 分钟 (*/5 * * * *)</el-tag>
                    <el-tag size="small" class="clickable-tag" @click="form.cronSpec = '*/10 * * * *'">每 10 分钟 (*/10 * * * *)</el-tag>
                    <el-tag size="small" class="clickable-tag" @click="form.cronSpec = '0 * * * *'">每小时整点 (0 * * * *)</el-tag>
                    <el-tag size="small" class="clickable-tag" @click="form.cronSpec = '0 9 * * 1-5'">工作日早 9 点 (0 9 * * 1-5)</el-tag>
                    <el-tag size="small" class="clickable-tag" @click="form.cronSpec = '0 2 * * *'">每天凌晨 2 点 (0 2 * * *)</el-tag>
                  </div>
                  <div class="cron-tip">
                    ℹ️ 支持标准 5 位 Unix Cron 表达式（分 时 日 月 周），系统已集成防注入白名单安全校验。
                  </div>
                </el-form-item>
              </div>
            </div>

            <el-row :gutter="16">
              <el-col :span="12">
                <el-form-item label="请求超时时间 (秒)">
                  <el-input-number
                    v-model="form.timeoutSeconds"
                    :min="1"
                    :max="180"
                    style="width: 100%"
                  />
                </el-form-item>
              </el-col>
              <el-col :span="12">
                <el-form-item label="任务状态">
                  <el-switch
                    v-model="form.enabled"
                    active-text="启用"
                    inactive-text="停用"
                  />
                </el-form-item>
              </el-col>
            </el-row>
          </el-tab-pane>

          <!-- Tab 2: Request Parameters (Headers & Body) -->
          <el-tab-pane label="请求传参 (Headers & Body)" name="params">
            <el-form-item label="请求头 Headers (JSON 格式或 Key: Value 换行)">
              <el-input
                v-model="form.headers"
                type="textarea"
                :rows="4"
                placeholder='例如:
{"Authorization": "Bearer your_token", "X-Custom-Header": "value"}'
              />
              <div class="dialog-tip">
                支持标准 JSON 键值对或普通 <code>Key: Value</code> 换行格式。
              </div>
            </el-form-item>

            <el-form-item label="请求体 Body (用于 POST / PUT 传参)">
              <el-input
                v-model="form.body"
                type="textarea"
                :rows="5"
                placeholder='例如:
{"action": "ping", "query": "status"}'
              />
              <div class="dialog-tip">
                支持 JSON、表单字符串或普通文本。若输入为 JSON 格式将自动追加 <code>Content-Type: application/json</code>。
              </div>
            </el-form-item>
          </el-tab-pane>

          <!-- Tab 3: Response Assertions -->
          <el-tab-pane label="返回校验规则" name="assert">
            <el-alert
              type="info"
              :closable="false"
              show-icon
              style="margin-bottom: 16px"
            >
              <template #title>
                <b>推送策略说明</b>：系统将在检测<b>失败时自动向 Telegram 推送告警</b>，检测成功时保持静默不打扰。
              </template>
            </el-alert>

            <el-form-item label="期望 HTTP 状态码">
              <el-input-number
                v-model="form.expectedStatus"
                :min="0"
                :max="599"
                placeholder="200"
              />
              <div class="dialog-tip">
                填 200 即要求状态码必须为 200；填 0 表示不限制状态码。
              </div>
            </el-form-item>

            <el-form-item label="响应内容校验模式">
              <el-select v-model="form.assertType" style="width: 100%">
                <el-option label="包含指定参数/文本 (contains)" value="contains" />
                <el-option label="不得包含指定文本 (not_contains)" value="not_contains" />
                <el-option label="JSON 字段等值匹配 (json_path)" value="json_path" />
                <el-option label="正则表达式匹配 (regex)" value="regex" />
              </el-select>
            </el-form-item>

            <el-form-item label="校验内容 / 目标参数">
              <el-input
                v-model="form.assertTarget"
                placeholder='例如: "code": 0 或 "status": "ok" 或 success'
              />
              <div class="dialog-tip">
                <span v-if="form.assertType === 'contains'">
                  检查返回的 Body 中是否包含该文本或参数片段（如 <code>"code": 0</code> 或 <code>success</code>）。
                </span>
                <span v-else-if="form.assertType === 'not_contains'">
                  检查返回的 Body 中是否<b>没有</b>出现错误标识（如 <code>error</code> 或 <code>502</code>）。
                </span>
                <span v-else-if="form.assertType === 'json_path'">
                  JSON 键值校验，例如 <code>code=0</code>、<code>status=UP</code> 或 <code>data.success=true</code>。
                </span>
                <span v-else-if="form.assertType === 'regex'">
                  正则表达式模式匹配。
                </span>
              </div>
            </el-form-item>
          </el-tab-pane>
        </el-tabs>

        <!-- Live Direct Test Result (if tested) -->
        <div v-if="testResult" class="test-result-box" :class="testResult.success ? 'test-pass' : 'test-fail'">
          <div class="test-result-header">
            <span class="test-title">
              {{ testResult.success ? '✅ 测试通过 (校验成功)' : '❌ 测试未通过 (校验失败)' }}
            </span>
            <span class="test-meta">
              状态码: <b>{{ testResult.statusCode }}</b> | 耗时: <b>{{ testResult.latencyMs }}ms</b>
            </span>
          </div>
          <div v-if="testResult.errorMsg" class="test-error-msg">
            原因: {{ testResult.errorMsg }}
          </div>
          <div class="test-body-preview">
            <div style="font-size: 11px; color: #909399; margin-bottom: 4px;">返回响应片段:</div>
            <pre>{{ testResult.responseText || '(空响应体)' }}</pre>
          </div>
        </div>
      </el-form>

      <template #footer>
        <div class="dialog-footer">
          <div class="footer-left">
            <el-button
              type="warning"
              plain
              :icon="Promotion"
              :loading="testingDirect"
              @click="handleTestDirect"
            >
              发送实时测试
            </el-button>
          </div>
          <div class="footer-right">
            <el-button @click="dialogVisible = false">取消</el-button>
            <el-button type="primary" :loading="saving" @click="handleSave">
              保存
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>

    <!-- Detail / Response Snapshot Dialog -->
    <el-dialog
      v-model="detailVisible"
      title="接口最近执行快照与排查日志"
      width="700px"
      destroy-on-close
    >
      <div v-if="currentDetail" class="detail-container">
        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="监控名称">{{ currentDetail.name }}</el-descriptions-item>
          <el-descriptions-item label="请求方式">
            <el-tag :type="getMethodTagType(currentDetail.method)" size="small">
              {{ currentDetail.method }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="目标 URL" :span="2">
            <code>{{ currentDetail.url }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="最近检测时间">
            {{ currentDetail.lastCheckAt ? formatTime(currentDetail.lastCheckAt) : '未检测' }}
          </el-descriptions-item>
          <el-descriptions-item label="运行状态">
            <el-tag :type="currentDetail.lastStatus === 'healthy' ? 'success' : (currentDetail.lastStatus === 'failed' ? 'danger' : 'info')" size="small">
              {{ currentDetail.lastStatus === 'healthy' ? '正常' : (currentDetail.lastStatus === 'failed' ? '异常告警' : '待检测') }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="响应耗时">
            {{ currentDetail.lastLatencyMs }} ms
          </el-descriptions-item>
          <el-descriptions-item label="连续失败次数">
            <span :style="{ color: currentDetail.failCount > 0 ? '#f56c6c' : '#67c23a', fontWeight: 'bold' }">
              {{ currentDetail.failCount }} 次
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="期望状态码">
            {{ currentDetail.expectedStatus || '不限制' }}
          </el-descriptions-item>
          <el-descriptions-item label="断言规则">
            {{ getAssertTypeLabel(currentDetail.assertType) }}: <code>{{ currentDetail.assertTarget || '无' }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="调度规则">
            <span v-if="currentDetail.useCron" style="color: #e6a23c; font-weight: 600;">
              ⏱️ Cron: <code>{{ currentDetail.cronSpec }}</code>
            </span>
            <span v-else>
              固定间隔: 每 {{ formatInterval(currentDetail.intervalMinutes) }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="下次计划执行">
            {{ currentDetail.nextCheckAt ? formatTime(currentDetail.nextCheckAt) : '-' }}
          </el-descriptions-item>
        </el-descriptions>

        <!-- Error message banner if failed -->
        <div v-if="currentDetail.lastError" class="error-banner">
          <el-alert
            type="error"
            :closable="false"
            show-icon
            :title="'失败原因: ' + currentDetail.lastError"
          />
        </div>

        <!-- Response Body Snapshot -->
        <div class="snapshot-section">
          <div class="snapshot-title">
            <span>最近返回响应体内容 (Response Body):</span>
            <el-button size="small" link @click="copyText(currentDetail.lastResponse)">复制内容</el-button>
          </div>
          <pre class="response-pre">{{ currentDetail.lastResponse || '(暂无返回内容或未检测)' }}</pre>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  Search,
  Plus,
  Refresh,
  CaretRight,
  Document,
  Edit,
  Delete,
  Promotion,
} from '@element-plus/icons-vue'
import {
  getApiMonitorsApi,
  createApiMonitorApi,
  updateApiMonitorApi,
  deleteApiMonitorApi,
  checkApiMonitorApi,
  testDirectApi,
  type ApiMonitor,
  type CheckResult,
} from '../../api/api_monitor'

const list = ref<ApiMonitor[]>([])
const loading = ref(false)
const keyword = ref('')
const statusFilter = ref('')
const dateRange = ref<[string, string] | null>(null)
const checkingId = ref<number | null>(null)

// Stats
const allStats = ref({ total: 0, healthy: 0, failed: 0, disabled: 0 })

async function updateGlobalStats() {
  try {
    const all: any = (await getApiMonitorsApi()) || []
    allStats.value = {
      total: all.length,
      healthy: all.filter((i: any) => i.enabled && i.lastStatus === 'healthy').length,
      failed: all.filter((i: any) => i.enabled && i.lastStatus === 'failed').length,
      disabled: all.filter((i: any) => !i.enabled).length,
    }
  } catch (e) {
    // ignore
  }
}

function handleQuickFilterStatus(val: string) {
  if (statusFilter.value === val) {
    statusFilter.value = ''
  } else {
    statusFilter.value = val
  }
  loadData()
}

function handleReset() {
  keyword.value = ''
  statusFilter.value = ''
  dateRange.value = null
  loadData()
}

// Dialog states
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref<number | null>(null)
const activeTab = ref('basic')
const saving = ref(false)
const testingDirect = ref(false)
const testResult = ref<CheckResult | null>(null)

// Detail dialog
const detailVisible = ref(false)
const currentDetail = ref<ApiMonitor | null>(null)

// Form
const form = ref({
  name: '',
  url: '',
  method: 'GET',
  headers: '',
  body: '',
  timeoutSeconds: 60,
  expectedStatus: 200,
  assertType: 'contains',
  assertTarget: '',
  intervalMinutes: 10,
  cronSpec: '*/10 * * * *',
  useCron: false,
  enabled: true,
})

function getMethodTagType(method: string) {
  switch (method?.toUpperCase()) {
    case 'GET':
      return 'primary'
    case 'POST':
      return 'success'
    case 'PUT':
      return 'warning'
    case 'DELETE':
      return 'danger'
    default:
      return 'info'
  }
}

function getLatencyClass(latency: number) {
  if (latency < 300) return 'latency-fast'
  if (latency < 1000) return 'latency-medium'
  return 'latency-slow'
}

function getAssertTypeLabel(type: string) {
  switch (type) {
    case 'contains':
      return '包含文本'
    case 'not_contains':
      return '不得包含'
    case 'json_path':
      return 'JSON字段匹配'
    case 'regex':
      return '正则匹配'
    default:
      return '包含文本'
  }
}

function formatInterval(minutes: number) {
  if (!minutes || minutes < 60) return `${minutes || 10} 分钟`
  const hours = Math.floor(minutes / 60)
  const remainMins = minutes % 60
  return remainMins > 0 ? `${hours} 小时 ${remainMins} 分钟` : `${hours} 小时`
}

function formatTime(str: string) {
  if (!str) return '-'
  const d = new Date(str)
  return d.toLocaleString('zh-CN', { hour12: false })
}

function copyText(txt: string) {
  if (!txt) return
  navigator.clipboard.writeText(txt).then(() => {
    ElMessage.success('已复制到剪贴板')
  })
}

async function loadData() {
  loading.value = true
  try {
    const [startTime, endTime] = dateRange.value || []
    const res: any = await getApiMonitorsApi({
      keyword: keyword.value,
      status: statusFilter.value,
      startTime,
      endTime,
    })
    list.value = res || []
  } catch (e: any) {
    ElMessage.error(e.message || '加载接口监控列表失败')
  } finally {
    loading.value = false
  }
}

function handleOpenCreate() {
  isEdit.value = false
  editId.value = null
  activeTab.value = 'basic'
  testResult.value = null
  form.value = {
    name: '',
    url: '',
    method: 'GET',
    headers: '',
    body: '',
    timeoutSeconds: 60,
    expectedStatus: 200,
    assertType: 'contains',
    assertTarget: '',
    intervalMinutes: 10,
    cronSpec: '*/10 * * * *',
    useCron: false,
    enabled: true,
  }
  dialogVisible.value = true
}

function handleEdit(row: ApiMonitor) {
  isEdit.value = true
  editId.value = row.id
  activeTab.value = 'basic'
  testResult.value = null
  form.value = {
    name: row.name,
    url: row.url,
    method: row.method || 'GET',
    headers: row.headers || '',
    body: row.body || '',
    timeoutSeconds: row.timeoutSeconds || 60,
    expectedStatus: row.expectedStatus,
    assertType: row.assertType || 'contains',
    assertTarget: row.assertTarget || '',
    intervalMinutes: row.intervalMinutes || 10,
    cronSpec: row.cronSpec || '*/10 * * * *',
    useCron: !!row.useCron,
    enabled: row.enabled,
  }
  dialogVisible.value = true
}

async function handleTestDirect() {
  form.value.url = form.value.url.trim()
  if (!form.value.url) {
    ElMessage.warning('请先输入目标请求 URL')
    return
  }

  testingDirect.value = true
  testResult.value = null
  try {
    const res: any = await testDirectApi({
      name: form.value.name || '调试请求',
      url: form.value.url,
      method: form.value.method,
      headers: form.value.headers,
      body: form.value.body,
      timeoutSeconds: form.value.timeoutSeconds,
      expectedStatus: form.value.expectedStatus,
      assertType: form.value.assertType,
      assertTarget: form.value.assertTarget,
    })
    testResult.value = res
    if (res?.success) {
      ElMessage.success('测试成功！接口响应正常且通过所有断言规则。')
    } else {
      ElMessage.warning(`测试未通过: ${res?.errorMsg || '返回参数或状态码不匹配'}`)
    }
  } catch {
    // The request interceptor already shows the validation or network error.
  } finally {
    testingDirect.value = false
  }
}

async function handleSave() {
  form.value.url = form.value.url.trim()
  if (!form.value.name || !form.value.url) {
    ElMessage.warning('监控名称与目标 URL 为必填项')
    return
  }

  if (form.value.useCron && !form.value.cronSpec?.trim()) {
    ElMessage.warning('启用 Cron 表达式调度时，请输入有效的 Cron 表达式')
    return
  }

  saving.value = true
  try {
    if (isEdit.value && editId.value) {
      await updateApiMonitorApi(editId.value, {
        name: form.value.name,
        url: form.value.url,
        method: form.value.method,
        headers: form.value.headers,
        body: form.value.body,
        timeoutSeconds: form.value.timeoutSeconds,
        expectedStatus: form.value.expectedStatus,
        assertType: form.value.assertType,
        assertTarget: form.value.assertTarget,
        intervalMinutes: form.value.intervalMinutes,
        cronSpec: form.value.cronSpec,
        useCron: form.value.useCron,
        enabled: form.value.enabled,
      })
      ElMessage.success('接口监控任务更新成功')
    } else {
      await createApiMonitorApi({
        name: form.value.name,
        url: form.value.url,
        method: form.value.method,
        headers: form.value.headers,
        body: form.value.body,
        timeoutSeconds: form.value.timeoutSeconds,
        expectedStatus: form.value.expectedStatus,
        assertType: form.value.assertType,
        assertTarget: form.value.assertTarget,
        intervalMinutes: form.value.intervalMinutes,
        cronSpec: form.value.cronSpec,
        useCron: form.value.useCron,
        enabled: form.value.enabled,
      })
      ElMessage.success('接口监控任务创建成功，已启动后台调度检测')
    }
    dialogVisible.value = false
    loadData()
    updateGlobalStats()
  } catch {
    // The request interceptor already shows the validation or network error.
  } finally {
    saving.value = false
  }
}

async function handleToggleEnabled(row: ApiMonitor) {
  try {
    await updateApiMonitorApi(row.id, { enabled: row.enabled })
    ElMessage.success(row.enabled ? '已启用监控' : '已停用监控')
    updateGlobalStats()
  } catch (e: any) {
    row.enabled = !row.enabled
    ElMessage.error('修改启用状态失败')
  }
}

async function handleCheckNow(row: ApiMonitor) {
  checkingId.value = row.id
  try {
    const res: any = await checkApiMonitorApi(row.id)
    if (res?.success) {
      ElMessage.success(`[${row.name}] 检测通过！耗时: ${res.latencyMs}ms`)
    } else {
      ElMessage.error(`[${row.name}] 检测失败: ${res?.errorMsg || '响应不符'}`)
    }
    loadData()
    updateGlobalStats()
  } catch (e: any) {
    ElMessage.error(e.message || '立即检测失败')
  } finally {
    checkingId.value = null
  }
}

function handleViewDetail(row: ApiMonitor) {
  currentDetail.value = row
  detailVisible.value = true
}

async function handleDelete(id: number) {
  try {
    await deleteApiMonitorApi(id)
    ElMessage.success('删除成功')
    loadData()
    updateGlobalStats()
  } catch (e: any) {
    ElMessage.error(e.message || '删除失败')
  }
}

onMounted(() => {
  loadData()
  updateGlobalStats()
})
</script>

<style scoped>
.api-monitor-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.stats-row {
  margin-bottom: 4px;
}

.stat-card {
  border-radius: 10px;
  text-align: center;
  padding: 8px 0;
  cursor: pointer;
  transition: all 0.2s ease;
}

.stat-card:hover {
  transform: translateY(-2px);
}

.stat-card.stat-active {
  box-shadow: 0 0 0 2px #409eff;
}

.stat-value {
  font-size: 26px;
  font-weight: 700;
  color: #303133;
}

.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}

.stat-healthy .stat-value {
  color: #67c23a;
}

.stat-failed .stat-value {
  color: #f56c6c;
}

.stat-disabled .stat-value {
  color: #909399;
}

.table-card {
  border-radius: 12px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.name-col {
  display: flex;
  align-items: center;
  gap: 8px;
}

.method-tag {
  font-weight: 700;
  min-width: 46px;
  text-align: center;
}

.monitor-name {
  font-weight: 600;
  color: #1e293b;
}

.monitor-url {
  font-size: 12px;
  color: #64748b;
  margin-top: 4px;
  font-family: monospace;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 380px;
}

.latency-fast {
  color: #67c23a;
  font-weight: 600;
  font-size: 12px;
}

.latency-medium {
  color: #e6a23c;
  font-weight: 600;
  font-size: 12px;
}

.latency-slow {
  color: #f56c6c;
  font-weight: 600;
  font-size: 12px;
}

.rule-box {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.rule-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #475569;
}

.assert-type-text {
  font-weight: 500;
  color: #3b82f6;
}

.assert-code {
  background: #f1f5f9;
  padding: 1px 6px;
  border-radius: 4px;
  color: #0f172a;
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dialog-tip {
  font-size: 12px;
  color: #94a3b8;
  margin-top: 4px;
  line-height: 1.4;
}

.dialog-tip code {
  background: #f1f5f9;
  padding: 1px 4px;
  border-radius: 3px;
  color: #2563eb;
}

.dialog-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.test-result-box {
  margin-top: 16px;
  padding: 12px;
  border-radius: 8px;
  font-size: 13px;
  border: 1px solid transparent;
}

.test-pass {
  background: #f0fdf4;
  border-color: #bbf7d0;
}

.test-fail {
  background: #fef2f2;
  border-color: #fecaca;
}

.test-result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
}

.test-meta {
  font-size: 12px;
  color: #64748b;
}

.test-error-msg {
  color: #dc2626;
  font-size: 12px;
  margin-top: 6px;
  font-weight: 500;
}

.test-body-preview {
  margin-top: 8px;
}

.test-body-preview pre,
.response-pre {
  background: #0f172a;
  color: #f8fafc;
  padding: 8px 12px;
  border-radius: 6px;
  font-family: monospace;
  font-size: 12px;
  max-height: 220px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}

.detail-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.error-banner {
  margin-top: 4px;
}

.snapshot-section {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.snapshot-title {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13px;
  font-weight: 600;
  color: #334155;
}

.schedule-section {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 8px;
  padding: 12px 14px;
  margin-bottom: 16px;
}

.schedule-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  border-bottom: 1px dashed #e2e8f0;
  padding-bottom: 8px;
}

.schedule-title {
  font-weight: 600;
  font-size: 14px;
  color: #334155;
}

.schedule-mode-body {
  margin-top: 6px;
}

.cron-mode-box {
  background: #fff;
  border: 1px solid #f1f5f9;
  border-radius: 6px;
  padding: 10px 12px;
}

.cron-presets {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
}

.presets-title {
  font-size: 12px;
  color: #64748b;
  margin-right: 4px;
}

.clickable-tag {
  cursor: pointer;
  transition: all 0.2s;
  user-select: none;
}

.clickable-tag:hover {
  background-color: #e0f2fe;
  border-color: #38bdf8;
  color: #0284c7;
}

.cron-tip {
  font-size: 12px;
  color: #94a3b8;
  margin-top: 6px;
  line-height: 1.5;
}

.cron-tag {
  font-family: monospace;
  font-weight: 600;
}
</style>
