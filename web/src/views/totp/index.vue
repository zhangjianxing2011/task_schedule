<template>
  <div class="totp-page">
    <div class="top-bar">
      <div class="top-title">
        <el-icon :size="20"><Key /></el-icon>
        <span>谷歌身份验证器 (TOTP)</span>
      </div>
      <div class="top-actions">
        <el-button type="success" :icon="Upload" @click="importDialogVisible = true">
          导入 / 扫码 (Google Authenticator)
        </el-button>
        <el-button type="primary" :icon="Plus" @click="openManualDialog">
          手动添加
        </el-button>
      </div>
    </div>

    <div v-loading="loading" class="totp-grid">
      <el-empty
        v-if="!loading && accounts.length === 0"
        description="暂无验证器，请点击右上角导入或添加"
      />

      <el-card
        v-for="acc in accounts"
        :key="acc.id"
        shadow="hover"
        class="totp-card"
      >
        <div class="card-top">
          <div class="issuer-info">
            <div class="badge-row">
              <span class="issuer-badge">{{ acc.issuer || 'TOTP' }}</span>
            </div>
            <span class="account-name" :title="acc.name">{{ acc.name }}</span>
            <div v-if="acc.remark" class="account-remark" :title="acc.remark">
              <el-icon :size="12"><Notebook /></el-icon>
              <span>{{ acc.remark }}</span>
            </div>
          </div>
          <div class="card-actions">
            <el-tooltip content="编辑验证器" placement="top">
              <el-button link type="primary" size="small" :icon="Edit" @click="handleOpenEdit(acc)" />
            </el-tooltip>
            <el-popconfirm
              title="确定要删除该验证器吗？"
              confirm-button-text="删除"
              cancel-button-text="取消"
              confirm-button-type="danger"
              @confirm="handleDelete(acc.id)"
            >
              <template #reference>
                <el-button link type="danger" size="small" :icon="Delete" />
              </template>
            </el-popconfirm>
          </div>
        </div>

        <!-- Code and Countdown Display -->
        <div class="code-box">
          <div class="code-text" @click="acc.currentCode && copyText(acc.currentCode, '验证码已复制')">
            <span>{{ formatCode(acc.currentCode) }}</span>
            <el-icon class="copy-icon" :size="18"><CopyDocument /></el-icon>
          </div>
          <div class="progress-wrap">
            <el-progress
              :percentage="Math.round((acc.remaining / (acc.period || 60)) * 100)"
              :status="acc.remaining <= 5 ? 'exception' : 'success'"
              :stroke-width="6"
              :show-text="false"
            />
            <span class="countdown-text">{{ acc.remaining }}s</span>
          </div>
        </div>

        <!-- Share Link Bar -->
        <div class="share-section">
          <div class="share-switch">
            <span class="share-label">公开免登录查看:</span>
            <el-switch
              v-model="acc.shareEnabled"
              size="small"
              @change="(val: boolean) => handleToggleShare(acc, val)"
            />
          </div>

          <div v-if="acc.shareEnabled" class="share-link-row">
            <el-input
              :value="getPublicUrl(acc.shareToken)"
              readonly
              size="small"
              class="share-input"
            >
              <template #append>
                <el-button @click="copyText(getPublicUrl(acc.shareToken), '公开访问链接已复制')">
                  复制链接
                </el-button>
              </template>
            </el-input>
            <el-tooltip content="重置并失效旧链接" placement="top">
              <el-button
                link
                type="warning"
                size="small"
                :icon="Refresh"
                @click="handleRegenerateToken(acc)"
              />
            </el-tooltip>
          </div>
        </div>
      </el-card>
    </div>

    <!-- Import Dialog -->
    <el-dialog
      v-model="importDialogVisible"
      title="导入 Google Authenticator 验证器"
      width="580px"
      :before-close="handleCloseImportDialog"
    >
      <el-tabs v-model="importTab" class="import-tabs">
        <!-- Tab 1: 二维码识别 -->
        <el-tab-pane label="识别二维码图片" name="qrcode">
          <el-alert
            title="手机 Google 身份验证器「转移账号」->「导出账号」生成的二维码，拍照或截图后可直接在此处上传或粘贴！"
            type="info"
            show-icon
            :closable="false"
            style="margin-bottom: 14px"
          />

          <div
            v-loading="isDecoding"
            element-loading-text="正在识别二维码..."
            class="qr-upload-area"
            :class="{ 'is-dragover': isDragOver }"
            @dragover.prevent="isDragOver = true"
            @dragleave.prevent="isDragOver = false"
            @drop.prevent="handleDropImage"
            @click="triggerFileInput"
            @paste="handlePasteImage"
            tabindex="0"
          >
            <input
              ref="fileInputRef"
              type="file"
              accept="image/*"
              style="display: none"
              @change="handleFileChange"
            />
            <div v-if="!qrPreviewUrl" class="upload-placeholder">
              <el-icon :size="48" color="#409EFF"><Camera /></el-icon>
              <div class="upload-text">
                <span class="main-tip">点击上传图片 或 拖拽二维码图片至此处</span>
                <span class="sub-tip">💡 支持直接截屏后按 <kbd>Ctrl+V</kbd> 快速粘贴</span>
              </div>
            </div>
            <div v-else class="preview-wrap">
              <img :src="qrPreviewUrl" class="qr-preview-img" alt="二维码预览" />
              <div class="reupload-tip">点击或拖拽新图片可重新识别</div>
            </div>
          </div>

          <div v-if="decodedResult" class="decode-result-box">
            <el-alert
              :title="decodeTypeTitle"
              :type="decodeTypeStatus"
              show-icon
              :closable="false"
            >
              <template #default>
                <div class="result-content">{{ decodedResult }}</div>
              </template>
            </el-alert>
          </div>
        </el-tab-pane>

        <!-- Tab 2: 文本链接导入 -->
        <el-tab-pane label="粘贴迁移链接" name="text">
          <el-alert
            title="手机 Google 身份验证器中导出账号时提取的 otpauth-migration:// 链接粘贴在此处"
            type="info"
            show-icon
            :closable="false"
            style="margin-bottom: 14px"
          />
          <el-form label-position="top">
            <el-form-item label="迁移链接 (otpauth-migration:// 或 otpauth://)">
              <el-input
                v-model="importUri"
                type="textarea"
                :rows="4"
                placeholder="粘贴 otpauth-migration://offline?data=... 或 otpauth://totp/... 链接"
              />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>

      <template #footer>
        <el-button @click="handleCloseImportDialog">取消</el-button>
        <el-button
          type="primary"
          :loading="importLoading"
          :disabled="!canSubmitImport"
          @click="handleImportSubmit"
        >
          立即导入
        </el-button>
      </template>
    </el-dialog>

    <!-- Manual Add Dialog -->
    <el-dialog v-model="manualDialogVisible" title="添加身份验证器" width="500px">
      <el-form
        ref="manualFormRef"
        :model="manualForm"
        :rules="manualRules"
        label-position="top"
      >
        <el-form-item label="账号名称" prop="name">
          <el-input v-model="manualForm.name" placeholder="例如: user@github.com" />
        </el-form-item>
        <el-form-item label="发行方 (可选)" prop="issuer">
          <el-input v-model="manualForm.issuer" placeholder="例如: GitHub" />
        </el-form-item>
        <el-form-item label="备注 (可选)" prop="remark">
          <el-input
            v-model="manualForm.remark"
            type="textarea"
            :rows="2"
            placeholder="例如: 财务主账号、备用登录、阿里云控制台等"
          />
        </el-form-item>
        <el-form-item label="密钥 (Base32 或 otpauth:// 链接)" prop="secret">
          <el-input
            v-model="manualForm.secret"
            placeholder="例如: JBSWY3DPEHPK3PXP 或完整 otpauth:// 链接"
          />
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="8">
            <el-form-item label="位数">
              <el-select v-model="manualForm.digits">
                <el-option :value="6" label="6 位" />
                <el-option :value="8" label="8 位" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="刷新周期">
              <el-select v-model="manualForm.period">
                <el-option :value="60" label="60 秒 (默认)" />
                <el-option :value="30" label="30 秒" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="算法">
              <el-select v-model="manualForm.algorithm">
                <el-option value="SHA1" label="SHA1" />
                <el-option value="SHA256" label="SHA256" />
                <el-option value="SHA512" label="SHA512" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="同时开启免登录公开访问">
          <el-switch v-model="manualForm.shareEnabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="manualDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="manualLoading" @click="handleManualSubmit">
          确认添加
        </el-button>
      </template>
    </el-dialog>

    <!-- Edit Dialog -->
    <el-dialog v-model="editDialogVisible" title="编辑身份验证器" width="500px">
      <el-form
        ref="editFormRef"
        :model="editForm"
        :rules="editRules"
        label-position="top"
      >
        <el-form-item label="账号名称" prop="name">
          <el-input v-model="editForm.name" placeholder="例如: user@github.com" />
        </el-form-item>
        <el-form-item label="发行方 (可选)" prop="issuer">
          <el-input v-model="editForm.issuer" placeholder="例如: GitHub" />
        </el-form-item>
        <el-form-item label="备注 (可选)" prop="remark">
          <el-input
            v-model="editForm.remark"
            type="textarea"
            :rows="2"
            placeholder="例如: 财务主账号、备用登录、阿里云控制台等"
          />
        </el-form-item>
        <el-row :gutter="12">
          <el-col :span="12">
            <el-form-item label="位数">
              <el-select v-model="editForm.digits">
                <el-option :value="6" label="6 位" />
                <el-option :value="8" label="8 位" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="刷新周期">
              <el-select v-model="editForm.period">
                <el-option :value="60" label="60 秒" />
                <el-option :value="30" label="30 秒" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="editLoading" @click="handleEditSubmit">
          保存修改
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import {
  Key,
  Plus,
  Upload,
  CopyDocument,
  Delete,
  Edit,
  Refresh,
  Notebook,
  Camera,
} from '@element-plus/icons-vue'
import {
  getTotpListApi,
  createTotpApi,
  updateTotpApi,
  importGoogleAuthApi,
  toggleTotpShareApi,
  regenerateTotpTokenApi,
  deleteTotpApi,
  type TotpItem,
} from '../../api/totp'
import { decodeQrFromImage } from '../../utils/qrcode'

const loading = ref(true)
const accounts = ref<TotpItem[]>([])
const lifetime = new AbortController()
let timer: ReturnType<typeof setTimeout> | undefined
let refreshing = false
let refreshQueued = false
let lastTick = 0
let retryAt = 0

// Import dialog & QR scanning
const importDialogVisible = ref(false)
const importLoading = ref(false)
const importTab = ref('qrcode')
const importUri = ref('')
const fileInputRef = ref<HTMLInputElement>()
const isDragOver = ref(false)
const qrPreviewUrl = ref('')
const decodedResult = ref('')
const isDecoding = ref(false)

const decodeTypeStatus = computed(() => {
  if (!decodedResult.value) return 'info'
  if (decodedResult.value.startsWith('otpauth-migration://') || decodedResult.value.startsWith('otpauth://')) {
    return 'success'
  }
  return 'warning'
})

const decodeTypeTitle = computed(() => {
  if (!decodedResult.value) return ''
  if (decodedResult.value.startsWith('otpauth-migration://')) {
    return '已识别到 Google Authenticator 批量迁移二维码'
  }
  if (decodedResult.value.startsWith('otpauth://')) {
    return '已识别到 2FA 身份验证器二维码'
  }
  return '已提取二维码文本内容'
})

const canSubmitImport = computed(() => {
  return !!importUri.value.trim()
})

// Manual add dialog
const manualDialogVisible = ref(false)
const manualLoading = ref(false)
const manualFormRef = ref<FormInstance>()
const manualForm = ref({
  name: '',
  issuer: '',
  remark: '',
  secret: '',
  algorithm: 'SHA1',
  digits: 6,
  period: 60,
  shareEnabled: false,
})

function openManualDialog() {
  manualForm.value = {
    name: '',
    issuer: '',
    remark: '',
    secret: '',
    algorithm: 'SHA1',
    digits: 6,
    period: 60,
    shareEnabled: false,
  }
  manualDialogVisible.value = true
}

const manualRules: FormRules = {
  name: [{ required: true, message: '请输入账号名称', trigger: 'blur' }],
  secret: [{ required: true, message: '请输入密钥或 otpauth 链接', trigger: 'blur' }],
}

// Edit dialog
const editDialogVisible = ref(false)
const editLoading = ref(false)
const editFormRef = ref<FormInstance>()
const currentEditId = ref<number>(0)
const editForm = ref({
  name: '',
  issuer: '',
  remark: '',
  digits: 6,
  period: 60,
  algorithm: 'SHA1',
  shareEnabled: false,
})
const editRules: FormRules = {
  name: [{ required: true, message: '请输入账号名称', trigger: 'blur' }],
}

// A write can finish while a GET is pending. Discard that stale response and
// fetch once more after it settles, even if several changes finished together.
async function loadAccounts() {
  if (lifetime.signal.aborted) return
  if (refreshing || document.hidden) {
    refreshQueued = true
    return
  }

  clearTimeout(timer)
  refreshing = true
  refreshQueued = false
  try {
    const items = await getTotpListApi(lifetime.signal)
    if (!lifetime.signal.aborted && !refreshQueued) {
      accounts.value = items
      lastTick = Date.now()
      retryAt = 0
    }
  } catch {
    // The request interceptor reports errors. Avoid polling once per second.
    retryAt = Date.now() + 5000
  } finally {
    refreshing = false
    if (!lifetime.signal.aborted) {
      loading.value = false
      tick()
    }
  }
}

function tick() {
  clearTimeout(timer)
  if (lifetime.signal.aborted || document.hidden || refreshing) return

  const now = Date.now()
  const elapsed = Math.max(0, Math.floor((now - lastTick) / 1000))
  lastTick += elapsed * 1000
  let expired = false
  let counting = false
  for (const account of accounts.value) {
    // A row whose code could not be generated arrives with remaining = 0.
    if (account.remaining <= 0) continue
    account.remaining = Math.max(0, account.remaining - elapsed)
    if (account.remaining === 0) {
      expired = true
      account.currentCode = ''
    } else {
      counting = true
    }
  }

  if (refreshQueued || (retryAt ? now >= retryAt : expired)) {
    void loadAccounts()
  } else if (counting || retryAt) {
    const nextTick = counting ? lastTick + 1000 : Infinity
    timer = setTimeout(tick, Math.min(nextTick, retryAt || Infinity) - now)
  }
}

function formatCode(code: string) {
  if (!code) return '------'
  if (code.length === 6) {
    return `${code.slice(0, 3)} ${code.slice(3)}`
  }
  if (code.length === 8) {
    return `${code.slice(0, 4)} ${code.slice(4)}`
  }
  return code
}

function getPublicUrl(token: string) {
  return `${window.location.origin}/totp/view/${token}`
}

async function copyText(text: string, successMsg: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success(successMsg)
  } catch (e) {
    const input = document.createElement('input')
    input.value = text
    document.body.appendChild(input)
    input.select()
    document.execCommand('copy')
    document.body.removeChild(input)
    ElMessage.success(successMsg)
  }
}

function handleOpenEdit(acc: TotpItem) {
  currentEditId.value = acc.id
  editForm.value = {
    name: acc.name,
    issuer: acc.issuer || '',
    remark: acc.remark || '',
    digits: acc.digits || 6,
    period: acc.period || 60,
    algorithm: acc.algorithm || 'SHA1',
    shareEnabled: acc.shareEnabled || false,
  }
  editDialogVisible.value = true
}

async function handleEditSubmit() {
  if (!editFormRef.value) return
  await editFormRef.value.validate(async (valid) => {
    if (!valid) return
    editLoading.value = true
    try {
      await updateTotpApi(currentEditId.value, editForm.value)
      ElMessage.success('修改成功')
      editDialogVisible.value = false
      loadAccounts()
    } catch (e) {
      // handled
    } finally {
      editLoading.value = false
    }
  })
}

async function handleToggleShare(acc: TotpItem, enabled: boolean) {
  try {
    await toggleTotpShareApi(acc.id, enabled)
    ElMessage.success(enabled ? '已开启免登录公开访问' : '已关闭公开访问')
  } catch (e) {
    acc.shareEnabled = !enabled
  }
}

async function handleRegenerateToken(acc: TotpItem) {
  try {
    const res: any = await regenerateTotpTokenApi(acc.id)
    if (res && res.shareToken) {
      acc.shareToken = res.shareToken
      ElMessage.success('访问链接已重置，旧链接已失效')
    }
  } catch (e) {
    // handled
  }
}

async function handleDelete(id: number) {
  try {
    await deleteTotpApi(id)
    ElMessage.success('删除成功')
    loadAccounts()
  } catch (e) {
    // handled
  }
}

function triggerFileInput() {
  fileInputRef.value?.click()
}

function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement
  if (target.files && target.files.length > 0) {
    handleProcessImage(target.files[0])
    target.value = ''
  }
}

function handleDropImage(e: DragEvent) {
  isDragOver.value = false
  if (e.dataTransfer && e.dataTransfer.files.length > 0) {
    handleProcessImage(e.dataTransfer.files[0])
  }
}

function handlePasteImage(e: ClipboardEvent) {
  if (!e.clipboardData || !e.clipboardData.items) return
  for (let i = 0; i < e.clipboardData.items.length; i++) {
    const item = e.clipboardData.items[i]
    if (item.type.indexOf('image') !== -1) {
      const file = item.getAsFile()
      if (file) {
        handleProcessImage(file)
        e.preventDefault()
        return
      }
    }
  }
}

function handleGlobalPaste(e: ClipboardEvent) {
  if (importDialogVisible.value && importTab.value === 'qrcode') {
    handlePasteImage(e)
  }
}

async function handleProcessImage(file: File) {
  if (!file.type.startsWith('image/')) {
    ElMessage.warning('请上传图片文件 (PNG/JPG/WEBP 等)')
    return
  }

  if (qrPreviewUrl.value) {
    URL.revokeObjectURL(qrPreviewUrl.value)
  }
  qrPreviewUrl.value = URL.createObjectURL(file)

  isDecoding.value = true
  try {
    const text = await decodeQrFromImage(file)
    decodedResult.value = text
    importUri.value = text
    ElMessage.success('二维码识别成功！')
  } catch (err: any) {
    decodedResult.value = ''
    ElMessage.error(err.message || '二维码识别失败，请确保图片清晰')
  } finally {
    isDecoding.value = false
  }
}

function handleCloseImportDialog() {
  importDialogVisible.value = false
  importUri.value = ''
  decodedResult.value = ''
  if (qrPreviewUrl.value) {
    URL.revokeObjectURL(qrPreviewUrl.value)
    qrPreviewUrl.value = ''
  }
}

async function handleImportSubmit() {
  const uri = importUri.value.trim()
  if (!uri) {
    ElMessage.warning('请先识别二维码或输入迁移链接')
    return
  }
  importLoading.value = true
  try {
    if (uri.startsWith('otpauth-migration://')) {
      const res: any = await importGoogleAuthApi({ migrationUri: uri })
      ElMessage.success(`导入成功，共批量导入 ${res?.length || 0} 个验证器`)
    } else if (uri.startsWith('otpauth://')) {
      await createTotpApi({ secret: uri, name: '' })
      ElMessage.success('导入成功，已添加 1 个验证器')
    } else {
      const res: any = await importGoogleAuthApi({ migrationUri: uri })
      ElMessage.success(`导入成功，共导入 ${res?.length || 0} 个验证器`)
    }
    handleCloseImportDialog()
    loadAccounts()
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.message || '导入失败，请检查二维码内容是否有效')
  } finally {
    importLoading.value = false
  }
}

async function handleManualSubmit() {
  if (!manualFormRef.value) return
  await manualFormRef.value.validate(async (valid) => {
    if (!valid) return
    manualLoading.value = true
    try {
      await createTotpApi(manualForm.value)
      ElMessage.success('添加成功')
      manualDialogVisible.value = false
      manualForm.value.name = ''
      manualForm.value.issuer = ''
      manualForm.value.remark = ''
      manualForm.value.secret = ''
      manualForm.value.period = 60
      loadAccounts()
    } catch (e) {
      // handled
    } finally {
      manualLoading.value = false
    }
  })
}

onMounted(() => {
  document.addEventListener('visibilitychange', tick)
  window.addEventListener('paste', handleGlobalPaste)
  void loadAccounts()
})

onUnmounted(() => {
  lifetime.abort()
  clearTimeout(timer)
  document.removeEventListener('visibilitychange', tick)
  window.removeEventListener('paste', handleGlobalPaste)
})
</script>

<style scoped>
.totp-page {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-radius: 12px;
  padding: 16px 20px;
  border: 1px solid #ebeef5;
}

.top-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.top-actions {
  display: flex;
  gap: 12px;
}

.totp-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 20px;
}

.totp-card {
  border-radius: 12px;
  transition: all 0.2s ease;
}

.totp-card:hover {
  transform: translateY(-2px);
}

.card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 16px;
}

.issuer-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  overflow: hidden;
  max-width: 260px;
}

.badge-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.issuer-badge {
  font-size: 12px;
  font-weight: 600;
  color: #409eff;
  background: rgba(64, 158, 255, 0.1);
  padding: 2px 8px;
  border-radius: 4px;
  width: fit-content;
}

.account-name {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.account-remark {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #64748b;
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  width: fit-content;
  max-width: 250px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 4px;
}

.code-box {
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  cursor: pointer;
  transition: background 0.15s;
}

.code-box:hover {
  background: #f1f5f9;
}

.code-text {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 32px;
  font-weight: 700;
  font-family: 'Consolas', 'Courier New', monospace;
  color: #1e293b;
  letter-spacing: 2px;
}

.copy-icon {
  color: #94a3b8;
  transition: color 0.15s;
}

.code-box:hover .copy-icon {
  color: #409eff;
}

.progress-wrap {
  display: flex;
  align-items: center;
  gap: 10px;
}

.progress-wrap :deep(.el-progress) {
  flex: 1;
}

.countdown-text {
  font-size: 12px;
  color: #64748b;
  font-weight: 600;
  min-width: 24px;
}

.share-section {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px dashed #e2e8f0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.share-switch {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.share-label {
  font-size: 13px;
  color: #64748b;
}

.share-link-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.share-input {
  flex: 1;
}

/* QR Code Upload & Scanning Styles */
.qr-upload-area {
  border: 2px dashed #cbd5e1;
  border-radius: 12px;
  background: #f8fafc;
  padding: 32px 20px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s ease;
  outline: none;
  min-height: 190px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.qr-upload-area:hover,
.qr-upload-area.is-dragover {
  border-color: #409eff;
  background: rgba(64, 158, 255, 0.04);
}

.upload-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
}

.upload-text {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.upload-text .main-tip {
  font-size: 15px;
  font-weight: 600;
  color: #334155;
}

.upload-text .sub-tip {
  font-size: 13px;
  color: #64748b;
}

.upload-text kbd {
  background: #e2e8f0;
  border-radius: 4px;
  padding: 1px 6px;
  font-family: monospace;
  font-size: 12px;
  color: #1e293b;
  border: 1px solid #cbd5e1;
}

.preview-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}

.qr-preview-img {
  max-width: 180px;
  max-height: 180px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  object-fit: contain;
}

.reupload-tip {
  font-size: 12px;
  color: #94a3b8;
}

.decode-result-box {
  margin-top: 16px;
}

.result-content {
  font-size: 12px;
  font-family: monospace;
  word-break: break-all;
  max-height: 70px;
  overflow-y: auto;
  margin-top: 4px;
  color: #475569;
}
</style>
