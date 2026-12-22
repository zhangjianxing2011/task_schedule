<template>
  <div class="domain-page">
    <el-card shadow="never" class="table-card">
      <div class="filter-bar">
        <div class="left-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索域名..."
            clearable
            style="width: 200px"
            :prefix-icon="Search"
            @clear="handleSearch"
            @keyup.enter="handleSearch"
          />
          <el-select
            v-model="statusFilter"
            placeholder="监控状态"
            clearable
            style="width: 140px"
            @change="handleSearch"
          >
            <el-option label="全部状态" value="" />
            <el-option label="🟢 监控中" value="enabled" />
            <el-option label="⚪ 已暂停" value="disabled" />
            <el-option label="⚠️ SSL 即将到期" value="ssl_expiring" />
            <el-option label="🔴 SSL 已过期" value="ssl_expired" />
          </el-select>
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="证书到期开始"
            end-placeholder="证书到期结束"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 260px"
            @change="handleSearch"
          />
          <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </div>
        <div class="right-actions">
          <el-button type="primary" :icon="Plus" @click="openAddDialog">添加域名</el-button>
        </div>
      </div>

      <el-table
        v-loading="loading"
        :data="domains"
        stripe
        style="width: 100%"
        empty-text="暂无域名数据"
      >
        <el-table-column prop="domain" label="域名" min-width="180">
          <template #default="{ row }">
            <span class="domain-name">{{ row.domain }}</span>
          </template>
        </el-table-column>

        <el-table-column prop="remark" label="备注" min-width="150" show-overflow-tooltip>
          <template #default="{ row }">
            <span v-if="row.remark">{{ row.remark }}</span>
            <span v-else class="text-muted">—</span>
          </template>
        </el-table-column>

        <el-table-column label="SSL 证书到期" min-width="170">
          <template #default="{ row }">
            <div v-if="row.sslExpireAt" class="expire-col">
              <el-tag :type="getDaysTagType(row.sslExpireAt)" size="small">
                {{ formatRemainingDays(row.sslExpireAt) }}
              </el-tag>
              <span class="date-text">{{ formatDate(row.sslExpireAt) }}</span>
            </div>
            <span v-else class="text-muted">未获取</span>
          </template>
        </el-table-column>

        <el-table-column label="WHOIS 到期时间" min-width="170">
          <template #default="{ row }">
            <div v-if="row.domainExpireAt" class="expire-col">
              <el-tag :type="getDaysTagType(row.domainExpireAt)" size="small">
                {{ formatRemainingDays(row.domainExpireAt) }}
              </el-tag>
              <span class="date-text">{{ formatDate(row.domainExpireAt) }}</span>
            </div>
            <span v-else class="text-muted">未开放或不支持</span>
          </template>
        </el-table-column>

        <el-table-column label="提前提醒天数" width="130" align="center">
          <template #default="{ row }">
            <span>提前 {{ row.reminderDays }} 天</span>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="100" align="center">
          <template #default="{ row }">
            <el-switch
              v-model="row.enabled"
              size="small"
              @change="(val: boolean) => handleToggleEnabled(row, val)"
            />
          </template>
        </el-table-column>

        <el-table-column label="上次检测" min-width="160">
          <template #default="{ row }">
            <div class="check-time">
              <span>{{ formatDateTime(row.lastCheckedAt) }}</span>
              <el-tooltip
                v-if="row.checkError"
                :content="row.checkError"
                placement="top"
              >
                <el-icon color="#E6A23C" class="warn-icon"><WarningFilled /></el-icon>
              </el-tooltip>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="160" align="right" fixed="right">
          <template #default="{ row }">
            <el-button
              link
              type="primary"
              size="small"
              :loading="checkingMap[row.id]"
              @click="handleCheck(row)"
            >
              检测
            </el-button>
            <el-button link type="primary" size="small" @click="openEditDialog(row)">编辑</el-button>
            <el-popconfirm
              title="确定要删除该域名监控吗？"
              confirm-button-text="删除"
              cancel-button-text="取消"
              confirm-button-type="danger"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button link type="danger" size="small">删除</el-button>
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
          @size-change="loadDomains"
          @current-change="loadDomains"
        />
      </div>
    </el-card>

    <!-- Add Dialog -->
    <el-dialog v-model="addDialogVisible" title="添加监控域名" width="460px">
      <el-form ref="addFormRef" :model="addForm" :rules="addRules" label-position="top">
        <el-form-item label="域名" prop="domain">
          <el-input
            v-model="addForm.domain"
            placeholder="例如: example.com 或 api.example.com"
          />
        </el-form-item>
        <el-form-item label="备注（选填）" prop="remark">
          <el-input
            v-model="addForm.remark"
            type="textarea"
            :rows="2"
            :maxlength="500"
            show-word-limit
            placeholder="例如：客户门户、生产环境"
          />
        </el-form-item>
        <el-form-item label="提前提醒天数" prop="reminderDays">
          <el-input-number
            v-model="addForm.reminderDays"
            :min="1"
            :max="90"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleAddSubmit">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- Edit Dialog -->
    <el-dialog v-model="editDialogVisible" title="修改域名配置" width="460px">
      <el-form ref="editFormRef" :model="editForm" :rules="editRules" label-position="top">
        <el-form-item label="域名" prop="domain">
          <el-input
            v-model="editForm.domain"
            placeholder="例如: example.com 或 api.example.com"
          />
        </el-form-item>
        <el-form-item label="备注（选填）" prop="remark">
          <el-input
            v-model="editForm.remark"
            type="textarea"
            :rows="2"
            :maxlength="500"
            show-word-limit
            placeholder="例如：客户门户、生产环境"
          />
        </el-form-item>
        <el-form-item label="提前提醒天数" prop="reminderDays">
          <el-input-number
            v-model="editForm.reminderDays"
            :min="1"
            :max="90"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="启用监控">
          <el-switch v-model="editForm.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleEditSubmit">保存修改</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, WarningFilled } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getDomainListApi,
  createDomainApi,
  updateDomainApi,
  deleteDomainApi,
  checkDomainApi,
  type DomainItem,
} from '../../api/domain'

const loading = ref(false)
const domains = ref<DomainItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const searchQuery = ref('')
const statusFilter = ref('')
const dateRange = ref<[string, string] | null>(null)
const checkingMap = reactive<Record<number, boolean>>({})

// Add Form
const addDialogVisible = ref(false)
const addFormRef = ref<FormInstance>()
const submitLoading = ref(false)
const addForm = reactive({
  domain: '',
  remark: '',
  reminderDays: 7,
})
const addRules: FormRules = {
  domain: [{ required: true, message: '请输入域名', trigger: 'blur' }],
}

// Edit Form
const editDialogVisible = ref(false)
const editFormRef = ref<FormInstance>()
const currentEditItem = ref<DomainItem | null>(null)
const editForm = reactive({
  domain: '',
  remark: '',
  reminderDays: 7,
  enabled: true,
})
const editRules: FormRules = {
  domain: [
    {
      required: true,
      validator: (_rule, value, callback) => {
        if (!value || !String(value).trim()) {
          callback(new Error('请输入域名'))
          return
        }
        callback()
      },
      trigger: 'blur',
    },
  ],
}

function handleSearch() {
  currentPage.value = 1
  loadDomains()
}

function handleReset() {
  searchQuery.value = ''
  statusFilter.value = ''
  dateRange.value = null
  currentPage.value = 1
  loadDomains()
}

async function loadDomains() {
  loading.value = true
  try {
    const [startTime, endTime] = dateRange.value || []
    const res: any = await getDomainListApi({
      page: currentPage.value,
      pageSize: pageSize.value,
      search: searchQuery.value,
      status: statusFilter.value,
      startTime,
      endTime,
    })
    if (res) {
      domains.value = res.items || []
      total.value = res.total || 0
    }
  } catch (e) {
    // handled
  } finally {
    loading.value = false
  }
}

function openAddDialog() {
  addForm.domain = ''
  addForm.remark = ''
  addForm.reminderDays = 7
  addDialogVisible.value = true
}

async function handleAddSubmit() {
  if (!addFormRef.value) return
  await addFormRef.value.validate(async (valid) => {
    if (!valid) return
    submitLoading.value = true
    try {
      await createDomainApi(addForm)
      ElMessage.success('添加成功，已在后台启动首次检测')
      addDialogVisible.value = false
      loadDomains()
    } catch (e) {
      // handled
    } finally {
      submitLoading.value = false
    }
  })
}

function openEditDialog(item: DomainItem) {
  currentEditItem.value = item
  editForm.domain = item.domain
  editForm.remark = item.remark ?? ''
  editForm.reminderDays = item.reminderDays
  editForm.enabled = item.enabled
  editDialogVisible.value = true
  editFormRef.value?.clearValidate()
}

async function handleEditSubmit() {
  if (!currentEditItem.value || !editFormRef.value) return
  await editFormRef.value.validate(async (valid) => {
    if (!valid || !currentEditItem.value) return
    submitLoading.value = true
    try {
      const updated = await updateDomainApi(currentEditItem.value.id, {
        domain: editForm.domain,
        remark: editForm.remark,
        reminderDays: editForm.reminderDays,
        enabled: editForm.enabled,
      })
      const domainChanged = Boolean(updated?.domain && updated.domain !== currentEditItem.value.domain)
      ElMessage.success(
        domainChanged && editForm.enabled
          ? '修改成功，已在后台重新启动检测'
          : '修改成功'
      )
      editDialogVisible.value = false
      loadDomains()
    } catch (e) {
      // handled
    } finally {
      submitLoading.value = false
    }
  })
}

async function handleToggleEnabled(item: DomainItem, enabled: boolean) {
  try {
    await updateDomainApi(item.id, { enabled })
    ElMessage.success(enabled ? '已启用监控' : '已暂停监控')
  } catch (e) {
    item.enabled = !enabled
  }
}

async function handleCheck(item: DomainItem) {
  checkingMap[item.id] = true
  try {
    const result = await checkDomainApi(item.id)
    if (result.checkError) {
      ElMessage.warning(`${item.domain} 检测异常：${result.checkError}`)
    } else {
      ElMessage.success(`${item.domain} 检测完成`)
    }
    loadDomains()
  } catch (e) {
    // handled
  } finally {
    checkingMap[item.id] = false
  }
}

async function handleDelete(item: DomainItem) {
  try {
    await deleteDomainApi(item.id)
    ElMessage.success('删除成功')
    loadDomains()
  } catch (e) {
    // handled
  }
}

function formatDate(dateStr: string | null) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD')
}

function formatDateTime(dateStr: string | null) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

function formatRemainingDays(dateStr: string | null) {
  if (!dateStr) return '-'
  const days = dayjs(dateStr).diff(dayjs(), 'day')
  if (days < 0) return '已过期'
  return `剩 ${days} 天`
}

function getDaysTagType(dateStr: string | null) {
  if (!dateStr) return 'info'
  const days = dayjs(dateStr).diff(dayjs(), 'day')
  if (days < 0 || days <= 7) return 'danger'
  if (days <= 30) return 'warning'
  return 'success'
}

onMounted(() => {
  loadDomains()
})
</script>

<style scoped>
.domain-page {
  display: flex;
  flex-direction: column;
}

.table-card {
  border-radius: 12px;
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 20px;
}

.left-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.domain-name {
  font-weight: 600;
  color: #303133;
}

.expire-col {
  display: flex;
  align-items: center;
  gap: 8px;
}

.date-text {
  font-size: 13px;
  color: #606266;
}

.text-muted {
  color: #909399;
  font-size: 13px;
}

.check-time {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #606266;
}

.warn-icon {
  cursor: pointer;
}

.pagination-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}
</style>
