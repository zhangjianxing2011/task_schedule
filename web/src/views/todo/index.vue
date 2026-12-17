<template>
  <div class="todo-page">
    <el-row :gutter="16" class="todo-layout">
      <!-- 左侧: 待办分类栏 (Category Panel / Sidebar) -->
      <el-col :xs="24" :sm="8" :md="6" :lg="5">
        <el-card shadow="never" class="category-card">
          <div class="category-header">
            <div class="category-title">
              <el-icon :size="18"><Folder /></el-icon>
              <span>待办分类</span>
            </div>
            <el-button
              type="primary"
              link
              size="small"
              :icon="Plus"
              @click="showAddCategoryBar = !showAddCategoryBar"
            >
              新建分类
            </el-button>
          </div>

          <!-- 新建分类快捷输入栏 -->
          <transition name="el-zoom-in-top">
            <div v-if="showAddCategoryBar" class="add-category-bar">
              <el-input
                v-model="newCategoryInput"
                placeholder="输入分类名称..."
                size="small"
                clearable
                @keyup.enter="handleCreateCategoryInline"
              >
                <template #append>
                  <el-button
                    type="primary"
                    :loading="createCategoryLoading"
                    @click="handleCreateCategoryInline"
                  >
                    添加
                  </el-button>
                </template>
              </el-input>
              <div class="add-cat-actions">
                <el-button link size="small" type="info" @click="showAddCategoryBar = false">收起</el-button>
              </div>
            </div>
          </transition>

          <!-- 分类列表栏 -->
          <div v-loading="loadingCategories" class="category-list">
            <!-- 全部分类 -->
            <div
              class="category-item"
              :class="{ 'is-active': categoryFilter === 'all' || categoryFilter === '' }"
              @click="handleSelectCategory('all')"
            >
              <div class="cat-left">
                <el-icon><FolderOpened /></el-icon>
                <span class="cat-name">全部分类</span>
              </div>
              <el-tag size="small" effect="plain" round type="info">{{ totalTaskCount }}</el-tag>
            </div>

            <!-- 分类条目循环 -->
            <div
              v-for="cat in categories"
              :key="cat.name"
              class="category-item"
              :class="{ 'is-active': categoryFilter === cat.name }"
              @click="handleSelectCategory(cat.name)"
            >
              <div class="cat-left">
                <el-icon><PriceTag /></el-icon>
                <span class="cat-name" :title="cat.name">{{ cat.name }}</span>
              </div>
              <div class="cat-right">
                <el-tag size="small" effect="plain" round :type="categoryFilter === cat.name ? 'primary' : 'info'">
                  {{ cat.count }}
                </el-tag>
                <el-popconfirm
                  v-if="!cat.isDefault"
                  title="确定删除此分类吗？"
                  confirm-button-text="删除"
                  cancel-button-text="取消"
                  confirm-button-type="danger"
                  @confirm="handleDeleteCategory(cat)"
                >
                  <template #reference>
                    <el-button
                      class="cat-del-btn"
                      link
                      type="danger"
                      size="small"
                      :icon="Delete"
                      @click.stop
                    />
                  </template>
                </el-popconfirm>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>

      <!-- 右侧: 待办事项主体列表 -->
      <el-col :xs="24" :sm="16" :md="18" :lg="19">
        <el-card shadow="never" class="table-card">
          <div class="filter-bar">
            <div class="left-actions">
              <el-radio-group v-model="statusFilter" @change="loadTodos">
                <el-radio-button label="all">全部</el-radio-button>
                <el-radio-button label="pending">待处理</el-radio-button>
                <el-radio-button label="done">已完成</el-radio-button>
                <el-radio-button label="expired">已过期</el-radio-button>
              </el-radio-group>

              <el-input
                v-model="searchQuery"
                placeholder="搜索事项名称或描述..."
                clearable
                style="width: 220px"
                :prefix-icon="Search"
                @clear="loadTodos"
                @keyup.enter="loadTodos"
              />

              <!-- 当前选中的分类指示标签 -->
              <div v-if="categoryFilter && categoryFilter !== 'all'" class="active-category-tag">
                <el-tag closable type="primary" effect="light" @close="handleSelectCategory('all')">
                  分类: {{ categoryFilter }}
                </el-tag>
              </div>
            </div>
            <div class="right-actions">
              <el-button type="primary" :icon="Plus" @click="openAddDialog">新建事项</el-button>
            </div>
          </div>

          <el-table
            v-loading="loading"
            :data="todos"
            stripe
            style="width: 100%"
            empty-text="暂无待办事项"
          >
            <el-table-column prop="title" label="事项名称" min-width="180">
              <template #default="{ row }">
                <div class="todo-title-wrap">
                  <span class="todo-title" :class="{ 'is-done': row.status === 'done' }">
                    {{ row.title }}
                  </span>
                  <span v-if="row.description" class="todo-desc">{{ row.description }}</span>
                </div>
              </template>
            </el-table-column>

            <el-table-column prop="category" label="分类" width="120">
              <template #default="{ row }">
                <el-tag size="small" effect="plain">{{ row.category || '其他' }}</el-tag>
              </template>
            </el-table-column>

            <el-table-column label="单次提醒时间" min-width="190">
              <template #default="{ row }">
                <div v-if="row.remindAt" class="remind-col">
                  <span class="remind-time-text">{{ formatDateTime(row.remindAt) }}</span>
                  <el-tag v-if="row.remindedAt" size="small" type="info" effect="plain">
                    已提醒
                  </el-tag>
                  <el-tag v-else-if="row.status === 'pending'" size="small" type="warning" effect="light">
                    待提醒
                  </el-tag>
                </div>
                <div v-else class="remind-col">
                  <span class="remind-time-text">提前 {{ row.reminderDays }} 天</span>
                  <el-tag v-if="row.remindedAt" size="small" type="info" effect="plain">
                    已提醒
                  </el-tag>
                </div>
              </template>
            </el-table-column>

            <el-table-column label="到期截止时间" min-width="170">
              <template #default="{ row }">
                <div class="date-col">
                  <span class="date-text">{{ formatDateTime(row.expireAt) }}</span>
                  <el-tag :type="getExpiryTagType(row)" size="small">
                    {{ getExpiryText(row) }}
                  </el-tag>
                </div>
              </template>
            </el-table-column>

            <el-table-column label="状态" width="100" align="center">
              <template #default="{ row }">
                <el-tag :type="getStatusTagType(row.status)" size="small">
                  {{ getStatusText(row.status) }}
                </el-tag>
              </template>
            </el-table-column>

            <el-table-column label="操作" width="180" align="right" fixed="right">
              <template #default="{ row }">
                <el-button
                  v-if="row.status === 'pending'"
                  link
                  type="success"
                  size="small"
                  :icon="Check"
                  @click="handleMarkDone(row)"
                >
                  完成
                </el-button>
                <el-button link type="primary" size="small" @click="openEditDialog(row)">编辑</el-button>
                <el-popconfirm
                  title="确定要删除该待办事项吗？"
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
              @size-change="loadTodos"
              @current-change="loadTodos"
            />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- Create Dialog -->
    <el-dialog v-model="addDialogVisible" title="创建待办事项" width="520px">
      <el-form ref="addFormRef" :model="addForm" :rules="rules" label-position="top">
        <el-form-item label="事项名称" prop="title">
          <el-input v-model="addForm.title" placeholder="例如: 阿里云服务器续费" />
        </el-form-item>

        <el-form-item prop="category">
          <template #label>
            <div class="form-label-row">
              <span>分类</span>
              <el-button
                v-if="addForm.category !== '__CREATE_NEW__'"
                link
                type="primary"
                size="small"
                class="btn-new-cat"
                @click="addForm.category = '__CREATE_NEW__'"
              >
                + 新建分类
              </el-button>
            </div>
          </template>
          <el-select
            v-model="addForm.category"
            placeholder="选择已有分类"
            style="width: 100%"
          >
            <el-option
              v-for="cat in categories"
              :key="cat.name"
              :label="cat.name"
              :value="cat.name"
            />
            <el-option
              label="➕ 新建分类..."
              value="__CREATE_NEW__"
              style="color: #409eff; font-weight: 500; border-top: 1px dashed #dcdfe6;"
            />
          </el-select>
        </el-form-item>

        <!-- 新建分类专属输入栏 -->
        <transition name="el-zoom-in-top">
          <el-form-item
            v-if="addForm.category === '__CREATE_NEW__'"
            label="新建分类名称"
            required
            class="new-cat-form-item"
          >
            <el-input
              v-model="addForm.newCategoryName"
              placeholder="请输入新的分类名称（例如：域名续费、证书托管）"
              clearable
            >
              <template #suffix>
                <el-button
                  link
                  type="info"
                  size="small"
                  @click="addForm.category = categories[0]?.name || '其他'"
                >
                  取消新建
                </el-button>
              </template>
            </el-input>
          </el-form-item>
        </transition>

        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="单次提醒时间 (精确到分)" prop="remindAt">
              <el-date-picker
                v-model="addForm.remindAt"
                type="datetime"
                placeholder="选择具体几点几分"
                style="width: 100%"
                format="YYYY-MM-DD HH:mm"
                value-format="YYYY-MM-DD HH:mm:ss"
                @change="onAddRemindAtChange"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="到期截止时间" prop="expireAt">
              <el-date-picker
                v-model="addForm.expireAt"
                type="datetime"
                placeholder="选择截止到期时间"
                style="width: 100%"
                format="YYYY-MM-DD HH:mm"
                value-format="YYYY-MM-DD HH:mm:ss"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="详细说明 / 备注" prop="description">
          <el-input
            v-model="addForm.description"
            type="textarea"
            :rows="3"
            placeholder="填写相关服务器 IP、配置、账号等附加信息"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleAddSubmit">创建</el-button>
      </template>
    </el-dialog>

    <!-- Edit Dialog -->
    <el-dialog v-model="editDialogVisible" title="编辑待办事项" width="520px">
      <el-form label-position="top">
        <el-form-item label="事项名称">
          <el-input v-model="editForm.title" />
        </el-form-item>

        <el-form-item>
          <template #label>
            <div class="form-label-row">
              <span>分类</span>
              <el-button
                v-if="editForm.category !== '__CREATE_NEW__'"
                link
                type="primary"
                size="small"
                class="btn-new-cat"
                @click="editForm.category = '__CREATE_NEW__'"
              >
                + 新建分类
              </el-button>
            </div>
          </template>
          <el-select v-model="editForm.category" style="width: 100%">
            <el-option
              v-for="cat in categories"
              :key="cat.name"
              :label="cat.name"
              :value="cat.name"
            />
            <el-option
              label="➕ 新建分类..."
              value="__CREATE_NEW__"
              style="color: #409eff; font-weight: 500; border-top: 1px dashed #dcdfe6;"
            />
          </el-select>
        </el-form-item>

        <!-- 编辑弹窗中的新建分类输入栏 -->
        <transition name="el-zoom-in-top">
          <el-form-item
            v-if="editForm.category === '__CREATE_NEW__'"
            label="新建分类名称"
            required
            class="new-cat-form-item"
          >
            <el-input
              v-model="editForm.newCategoryName"
              placeholder="请输入新的分类名称"
              clearable
            >
              <template #suffix>
                <el-button
                  link
                  type="info"
                  size="small"
                  @click="editForm.category = currentEditItem?.category || '其他'"
                >
                  取消新建
                </el-button>
              </template>
            </el-input>
          </el-form-item>
        </transition>

        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="单次提醒时间 (精确到分)">
              <el-date-picker
                v-model="editForm.remindAt"
                type="datetime"
                placeholder="选择提醒时间"
                style="width: 100%"
                format="YYYY-MM-DD HH:mm"
                value-format="YYYY-MM-DD HH:mm:ss"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="到期截止时间">
              <el-date-picker
                v-model="editForm.expireAt"
                type="datetime"
                placeholder="选择截止到期时间"
                style="width: 100%"
                format="YYYY-MM-DD HH:mm"
                value-format="YYYY-MM-DD HH:mm:ss"
              />
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="状态">
          <el-select v-model="editForm.status" style="width: 100%">
            <el-option label="待处理" value="pending" />
            <el-option label="已完成" value="done" />
            <el-option label="已过期" value="expired" />
          </el-select>
        </el-form-item>
        <el-form-item label="详细说明 / 备注">
          <el-input v-model="editForm.description" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleEditSubmit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Search, Check, Folder, FolderOpened, PriceTag, Delete } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
  getTodoListApi,
  createTodoApi,
  updateTodoApi,
  markTodoDoneApi,
  deleteTodoApi,
  getTodoCategoriesApi,
  createTodoCategoryApi,
  deleteTodoCategoryApi,
  type TodoItem,
  type CategoryItem,
} from '../../api/todo'

const loading = ref(false)
const todos = ref<TodoItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const statusFilter = ref('all')
const categoryFilter = ref('all')
const searchQuery = ref('')

// Categories
const categories = ref<CategoryItem[]>([])
const loadingCategories = ref(false)
const showAddCategoryBar = ref(false)
const newCategoryInput = ref('')
const createCategoryLoading = ref(false)

const totalTaskCount = computed(() => {
  return categories.value.reduce((acc, cur) => acc + (cur.count || 0), 0)
})

async function loadCategories() {
  loadingCategories.value = true
  try {
    const res: any = await getTodoCategoriesApi()
    if (res) {
      categories.value = res || []
    }
  } catch (e) {
    // handled
  } finally {
    loadingCategories.value = false
  }
}

async function handleCreateCategoryInline() {
  const name = newCategoryInput.value.trim()
  if (!name) {
    ElMessage.warning('请输入分类名称')
    return
  }
  createCategoryLoading.value = true
  try {
    await createTodoCategoryApi(name)
    ElMessage.success('分类创建成功')
    newCategoryInput.value = ''
    showAddCategoryBar.value = false
    await loadCategories()
    categoryFilter.value = name
    currentPage.value = 1
    loadTodos()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || '创建分类失败')
  } finally {
    createCategoryLoading.value = false
  }
}

async function handleDeleteCategory(cat: CategoryItem) {
  try {
    await deleteTodoCategoryApi(cat.id)
    ElMessage.success('分类已删除')
    if (categoryFilter.value === cat.name) {
      categoryFilter.value = 'all'
    }
    await loadCategories()
    loadTodos()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.message || '删除分类失败')
  }
}

function handleSelectCategory(catName: string) {
  categoryFilter.value = catName
  currentPage.value = 1
  loadTodos()
}

// Add dialog
const addDialogVisible = ref(false)
const addFormRef = ref<FormInstance>()
const submitLoading = ref(false)
const addForm = reactive({
  title: '',
  description: '',
  category: '服务器续费',
  newCategoryName: '',
  remindAt: '',
  expireAt: '',
  reminderDays: 3,
})
const rules: FormRules = {
  title: [{ required: true, message: '请输入事项名称', trigger: 'blur' }],
  remindAt: [{ required: true, message: '请选择精准提醒时间', trigger: 'change' }],
}

// Edit dialog
const editDialogVisible = ref(false)
const currentEditItem = ref<TodoItem | null>(null)
const editForm = reactive({
  title: '',
  description: '',
  category: '',
  newCategoryName: '',
  remindAt: '',
  expireAt: '',
  reminderDays: 3,
  status: 'pending',
})

async function loadTodos() {
  loading.value = true
  try {
    const res: any = await getTodoListApi({
      page: currentPage.value,
      pageSize: pageSize.value,
      status: statusFilter.value,
      category: categoryFilter.value === 'all' ? '' : categoryFilter.value,
      search: searchQuery.value,
    })
    if (res) {
      todos.value = res.items || []
      total.value = res.total || 0
    }
  } catch (e) {
    // handled
  } finally {
    loading.value = false
  }
}

function openAddDialog() {
  addForm.title = ''
  addForm.description = ''
  addForm.category = (categoryFilter.value && categoryFilter.value !== 'all') ? categoryFilter.value : (categories.value[0]?.name || '服务器续费')
  addForm.newCategoryName = ''
  addForm.remindAt = dayjs().add(1, 'day').hour(9).minute(0).second(0).format('YYYY-MM-DD HH:mm:ss')
  onAddRemindAtChange(addForm.remindAt)
  addForm.reminderDays = 3
  addDialogVisible.value = true
}

function onAddRemindAtChange(val: string | null) {
  if (val) addForm.expireAt = dayjs(val).add(1, 'week').format('YYYY-MM-DD HH:mm:ss')
}

async function handleAddSubmit() {
  if (!addFormRef.value) return
  await addFormRef.value.validate(async (valid) => {
    if (!valid) return
    let targetCategory = addForm.category
    if (targetCategory === '__CREATE_NEW__') {
      const name = addForm.newCategoryName.trim()
      if (!name) {
        ElMessage.warning('请输入新建分类名称')
        return
      }
      targetCategory = name
    }
    submitLoading.value = true
    try {
      if (!addForm.expireAt) onAddRemindAtChange(addForm.remindAt)
      await createTodoApi({
        title: addForm.title,
        description: addForm.description,
        category: targetCategory,
        remindAt: dayjs(addForm.remindAt).toISOString(),
        expireAt: dayjs(addForm.expireAt).toISOString(),
        reminderDays: addForm.reminderDays,
      })
      ElMessage.success('创建成功')
      addDialogVisible.value = false
      await loadCategories()
      loadTodos()
    } catch (e) {
      // handled
    } finally {
      submitLoading.value = false
    }
  })
}

function openEditDialog(item: TodoItem) {
  currentEditItem.value = item
  editForm.title = item.title
  editForm.description = item.description
  editForm.category = item.category || '其他'
  editForm.newCategoryName = ''
  editForm.remindAt = item.remindAt ? dayjs(item.remindAt).format('YYYY-MM-DD HH:mm:ss') : ''
  editForm.expireAt = dayjs(item.expireAt).format('YYYY-MM-DD HH:mm:ss')
  editForm.reminderDays = item.reminderDays
  editForm.status = item.status
  editDialogVisible.value = true
}

async function handleEditSubmit() {
  if (!currentEditItem.value) return
  let targetCategory = editForm.category
  if (targetCategory === '__CREATE_NEW__') {
    const name = editForm.newCategoryName.trim()
    if (!name) {
      ElMessage.warning('请输入新建分类名称')
      return
    }
    targetCategory = name
  }
  submitLoading.value = true
  try {
    await updateTodoApi(currentEditItem.value.id, {
      title: editForm.title,
      description: editForm.description,
      category: targetCategory,
      remindAt: editForm.remindAt ? new Date(editForm.remindAt).toISOString() : null,
      expireAt: editForm.expireAt ? new Date(editForm.expireAt).toISOString() : undefined,
      reminderDays: editForm.reminderDays,
      status: editForm.status,
    })
    ElMessage.success('修改成功')
    editDialogVisible.value = false
    await loadCategories()
    loadTodos()
  } catch (e) {
    // handled
  } finally {
    submitLoading.value = false
  }
}

async function handleMarkDone(item: TodoItem) {
  try {
    await markTodoDoneApi(item.id)
    ElMessage.success('已标记为已完成')
    loadTodos()
    loadCategories()
  } catch (e) {
    // handled
  }
}

async function handleDelete(item: TodoItem) {
  try {
    await deleteTodoApi(item.id)
    ElMessage.success('删除成功')
    loadTodos()
    loadCategories()
  } catch (e) {
    // handled
  }
}

function formatDateTime(dateStr: string | null | undefined) {
  if (!dateStr) return '-'
  const d = dayjs(dateStr)
  if (!d.isValid()) return '-'
  if (d.hour() === 0 && d.minute() === 0 && d.second() === 0) {
    return d.format('YYYY-MM-DD')
  }
  return d.format('YYYY-MM-DD HH:mm')
}

function getExpiryText(row: TodoItem) {
  if (row.status === 'done') return '已完成'
  const days = dayjs(row.expireAt).diff(dayjs(), 'day')
  if (days < 0) return '已过期'
  return `剩 ${days} 天`
}

function getExpiryTagType(row: TodoItem) {
  if (row.status === 'done') return 'info'
  const days = dayjs(row.expireAt).diff(dayjs(), 'day')
  if (days < 0 || days <= 3) return 'danger'
  if (days <= 7) return 'warning'
  return 'success'
}

function getStatusTagType(status: string) {
  switch (status) {
    case 'done':
      return 'success'
    case 'expired':
      return 'danger'
    default:
      return 'warning'
  }
}

function getStatusText(status: string) {
  switch (status) {
    case 'done':
      return '已完成'
    case 'expired':
      return '已过期'
    default:
      return '待处理'
  }
}

onMounted(async () => {
  await loadCategories()
  loadTodos()
})
</script>

<style scoped>
.todo-page {
  display: flex;
  flex-direction: column;
}

.category-card {
  border-radius: 12px;
  background: #ffffff;
  margin-bottom: 16px;
}

.category-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-bottom: 12px;
  border-bottom: 1px solid #f0f2f5;
  margin-bottom: 12px;
}

.category-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  font-size: 15px;
  color: #303133;
}

.add-category-bar {
  margin-bottom: 12px;
  padding: 8px;
  background: #f8fafc;
  border-radius: 8px;
  border: 1px dashed #dcdfe6;
}

.add-cat-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 4px;
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.category-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 10px 12px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s ease;
  color: #606266;
}

.category-item:hover {
  background: #f0f7ff;
  color: #409eff;
}

.category-item.is-active {
  background: #ecf5ff;
  color: #409eff;
  font-weight: 600;
}

.cat-left {
  display: flex;
  align-items: center;
  gap: 8px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.cat-name {
  font-size: 14px;
}

.cat-right {
  display: flex;
  align-items: center;
  gap: 6px;
}

.cat-del-btn {
  opacity: 0;
  transition: opacity 0.2s;
  padding: 2px;
}

.category-item:hover .cat-del-btn {
  opacity: 1;
}

.active-category-tag {
  display: flex;
  align-items: center;
}

.table-card {
  border-radius: 12px;
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
  flex-wrap: wrap;
  gap: 12px;
}

.left-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.todo-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.todo-title {
  font-weight: 600;
  color: #303133;
}

.todo-title.is-done {
  text-decoration: line-through;
  color: #909399;
}

.todo-desc {
  font-size: 12px;
  color: #909399;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 320px;
}

.date-col {
  display: flex;
  align-items: center;
  gap: 8px;
}

.remind-col {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.remind-time-text {
  font-size: 13px;
  color: #303133;
  font-family: monospace;
}

.date-text {
  font-size: 13px;
  color: #606266;
}

.pagination-bar {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}

.form-label-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.btn-new-cat {
  font-size: 12px;
  padding: 0;
}

.new-cat-form-item {
  background: #f8fafc;
  padding: 12px;
  border-radius: 8px;
  border: 1px dashed #409eff;
  margin-top: -6px;
}
</style>
