<template>
  <div class="public-totp-container">
    <div v-if="loading" class="loading-box">
      <el-icon class="is-loading" :size="36" color="#409EFF"><Loading /></el-icon>
      <p>正在获取动态验证码...</p>
    </div>

    <div v-else-if="errorMsg" class="error-box">
      <el-icon :size="48" color="#F56C6C"><CircleClose /></el-icon>
      <h3>无法访问该验证码</h3>
      <p class="error-detail">{{ errorMsg }}</p>
      <el-button type="primary" plain @click="fetchCode">重试</el-button>
    </div>

    <div v-else class="code-card">
      <div class="card-header">
        <div class="key-icon-wrap">
          <el-icon :size="28" color="#409EFF"><Key /></el-icon>
        </div>
        <h2 class="issuer-title">{{ data?.issuer || '双重身份验证 (2FA)' }}</h2>
        <p class="account-subtitle">{{ data?.name }}</p>
        <div v-if="data?.remark" class="account-remark-pill">
          <el-icon :size="13"><Notebook /></el-icon>
          <span>{{ data.remark }}</span>
        </div>
      </div>

      <!-- Large Digits Display -->
      <div class="digit-display" @click="handleCopy">
        <div v-for="(char, idx) in formattedCode" :key="idx" class="digit-box" :class="{ space: char === ' ' }">
          <span v-if="char !== ' '">{{ char }}</span>
        </div>
      </div>

      <!-- Countdown Bar -->
      <div class="timer-section">
        <div class="timer-bar">
          <el-progress
            :percentage="percentage"
            :status="remaining <= 5 ? 'exception' : 'success'"
            :stroke-width="8"
            :show-text="false"
          />
        </div>
        <div class="timer-label">
          <span>动态码每 {{ data?.period || 60 }} 秒自动更新</span>
          <span class="sec-text" :class="{ 'text-danger': remaining <= 5 }">{{ remaining }}s</span>
        </div>
      </div>

      <!-- Copy Button -->
      <el-button
        type="primary"
        size="large"
        class="copy-btn"
        :icon="CopyDocument"
        @click="handleCopy"
      >
        复制验证码
      </el-button>

      <div class="card-footer">
        <span>免登录安全公开视图 · Task Schedule</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Key, CopyDocument, CircleClose, Loading, Notebook } from '@element-plus/icons-vue'
import { getPublicTotpApi, type PublicTotpResult } from '../../api/totp'

const route = useRoute()
const token = computed(() => route.params.token as string)

const loading = ref(true)
const errorMsg = ref('')
const data = ref<PublicTotpResult | null>(null)
const remaining = ref(60)
let timer: any = null

const formattedCode = computed(() => {
  const code = data.value?.code || '------'
  if (code.length === 6) {
    return [code[0], code[1], code[2], ' ', code[3], code[4], code[5]]
  }
  return code.split('')
})

const percentage = computed(() => {
  const period = data.value?.period || 60
  return Math.round((remaining.value / period) * 100)
})

async function fetchCode() {
  if (!token.value) {
    errorMsg.value = '缺少访问令牌'
    loading.value = false
    return
  }

  try {
    const res: any = await getPublicTotpApi(token.value)
    if (res) {
      data.value = res
      remaining.value = res.remaining || 60
      errorMsg.value = ''
    }
  } catch (e: any) {
    errorMsg.value = e.response?.data?.message || e.message || '获取验证码失败，链接可能已失效或关闭'
  } finally {
    loading.value = false
  }
}

function startTicker() {
  timer = setInterval(() => {
    if (remaining.value > 1) {
      remaining.value -= 1
    } else {
      fetchCode()
    }
  }, 1000)
}

async function handleCopy() {
  if (!data.value?.code) return
  const code = data.value.code
  try {
    await navigator.clipboard.writeText(code)
    ElMessage.success('验证码已复制到剪贴板')
  } catch (e) {
    const input = document.createElement('input')
    input.value = code
    document.body.appendChild(input)
    input.select()
    document.execCommand('copy')
    document.body.removeChild(input)
    ElMessage.success('验证码已复制到剪贴板')
  }
}

onMounted(async () => {
  await fetchCode()
  startTicker()
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})
</script>

<style scoped>
.public-totp-container {
  min-height: 100vh;
  width: 100vw;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  padding: 20px;
}

.loading-box,
.error-box {
  background: #ffffff;
  border-radius: 16px;
  padding: 48px 32px;
  text-align: center;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3);
  max-width: 420px;
  width: 100%;
}

.loading-box p {
  margin-top: 16px;
  color: #64748b;
  font-size: 15px;
}

.error-box h3 {
  margin: 16px 0 8px;
  color: #1e293b;
  font-size: 20px;
}

.error-detail {
  color: #64748b;
  font-size: 14px;
  margin-bottom: 24px;
}

.code-card {
  background: #ffffff;
  border-radius: 20px;
  padding: 40px 32px;
  max-width: 440px;
  width: 100%;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.35);
  display: flex;
  flex-direction: column;
  align-items: center;
}

.card-header {
  text-align: center;
  margin-bottom: 28px;
}

.key-icon-wrap {
  width: 56px;
  height: 56px;
  background: rgba(64, 158, 255, 0.12);
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 16px;
}

.issuer-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
  color: #0f172a;
}

.account-subtitle {
  margin: 0;
  font-size: 14px;
  color: #64748b;
  word-break: break-all;
}

.account-remark-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 8px;
  font-size: 13px;
  color: #475569;
  background: #f1f5f9;
  padding: 3px 10px;
  border-radius: 6px;
  max-width: 100%;
  word-break: break-all;
}

.digit-display {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  cursor: pointer;
  padding: 16px 20px;
  background: #f8fafc;
  border: 2px dashed #cbd5e1;
  border-radius: 16px;
  width: 100%;
  transition: all 0.2s ease;
  user-select: none;
}

.digit-display:hover {
  background: #f1f5f9;
  border-color: #409eff;
}

.digit-box {
  width: 40px;
  height: 54px;
  background: #ffffff;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 32px;
  font-weight: 800;
  font-family: 'Consolas', 'Courier New', monospace;
  color: #0f172a;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.06);
  border: 1px solid #e2e8f0;
}

.digit-box.space {
  width: 12px;
  background: transparent;
  box-shadow: none;
  border: none;
}

.timer-section {
  width: 100%;
  margin-top: 24px;
  margin-bottom: 24px;
}

.timer-bar {
  margin-bottom: 8px;
}

.timer-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
  color: #64748b;
}

.sec-text {
  font-weight: 700;
  color: #10b981;
}

.text-danger {
  color: #ef4444;
}

.copy-btn {
  width: 100%;
  height: 48px;
  font-size: 16px;
  font-weight: 600;
  border-radius: 12px;
}

.card-footer {
  margin-top: 24px;
  font-size: 12px;
  color: #94a3b8;
}
</style>
