<template>
  <div class="settings-page">
    <!-- Top Banner -->
    <div class="settings-header-banner">
      <div class="banner-title">
        <el-icon :size="22" color="#409eff"><Setting /></el-icon>
        <span class="title-text">系统全局设置</span>
      </div>
      <div class="banner-desc">
        统一配置 Telegram 消息通知告警通道、交互式 Webhook 机器人及后台定时任务调度周期。
      </div>
    </div>

    <el-row :gutter="24">
      <el-col :xs="24" :lg="14">
        <!-- Telegram Configuration -->
        <el-card shadow="never" class="settings-card">
          <template #header>
            <div class="card-header">
              <el-icon :size="18"><Bell /></el-icon>
              <span>Telegram 消息通知 & Webhook 配置</span>
            </div>
          </template>

          <el-form label-position="top">
            <el-form-item label="Telegram Bot Token">
              <el-input
                v-model="form.telegramBotToken"
                placeholder="例如: 1234567890:ABCdefGhIJKlmNoPQRsTUVwxyZ"
                show-password
              />
              <div class="form-tip">
                通过 Telegram 搜索 <b>@BotFather</b> 发送 <code>/newbot</code> 创建机器人获取 Token。
              </div>
            </el-form-item>

            <el-form-item label="Telegram Chat ID (通知接收用户)">
              <el-input
                v-model="form.telegramChatId"
                placeholder="例如: 987654321"
              />
              <div class="form-tip">
                与机器人开启对话后，搜索 <b>@userinfobot</b> 获取个人 Chat ID；也可以直接在 Bot 中发送 <code>/bind 用户名 密码</code> 自动绑定。
              </div>
            </el-form-item>

            <el-divider content-position="left">
              <span style="font-size: 13px; color: #409eff; font-weight: 600;">🤖 Telegram 交互式机器人 (Webhook 回调)</span>
            </el-divider>

            <el-form-item label="Telegram Webhook 回调地址 (公网 HTTPS)">
              <el-input
                v-model="form.telegramWebhookUrl"
                placeholder="例如: https://your-domain.com/api/telegram/webhook"
              >
                <template #append>
                  <el-button @click="fillDefaultWebhookUrl">填入当前域名</el-button>
                </template>
              </el-input>
              <div class="form-tip">
                用于接收用户在 Telegram 向 Bot 发送的消息（如添加域名、待办任务）。Telegram 要求回调地址必须为可公网访问的 <b>HTTPS</b> 地址。
              </div>
            </el-form-item>

            <el-form-item label="Webhook Secret Token (安全校验密钥)">
              <el-input
                v-model="form.telegramWebhookSecret"
                placeholder="例如: 1-256 位随机字符串 (选填，防伪造验证)"
              >
                <template #append>
                  <el-button @click="generateRandomSecret">生成随机 Secret</el-button>
                </template>
              </el-input>
              <div class="form-tip">
                Telegram 回调时会在请求头 <code>X-Telegram-Bot-Api-Secret-Token</code> 中携带该密钥，确保请求来源安全。
              </div>
            </el-form-item>

            <el-divider />

            <el-form-item label="全局默认提前提醒天数">
              <el-input-number
                v-model="form.defaultReminderDays"
                :min="1"
                :max="90"
              />
            </el-form-item>

            <div class="btn-group">
              <el-button type="primary" :loading="saving" @click="handleSaveProfile">
                保存配置 (自动同步 Webhook)
              </el-button>
              <el-button
                type="warning"
                plain
                :loading="syncingHook"
                :icon="Connection"
                @click="handleSyncWebhook"
              >
                手动同步 Webhook
              </el-button>
              <el-button
                type="success"
                plain
                :loading="testing"
                :icon="Promotion"
                @click="handleTestTelegram"
              >
                发送测试消息
              </el-button>
            </div>
          </el-form>
        </el-card>

        <!-- Scheduled Tasks & Cron Configuration -->
        <el-card shadow="never" class="settings-card" style="margin-top: 20px">
          <template #header>
            <div class="card-header">
              <el-icon :size="18"><Clock /></el-icon>
              <span>定时任务执行时间 (Cron 表达式配置)</span>
            </div>
          </template>

          <el-alert
            type="info"
            :closable="false"
            show-icon
            style="margin-bottom: 20px"
          >
            <template #title>
              <span style="font-weight: 600;">Cron 格式规范与安全防注入机制</span>
            </template>
            <div style="font-size: 13px; line-height: 1.6; margin-top: 4px;">
              • <b>标准格式</b>：采用 5 位标准 Cron 表达式 <code>分 时 日 月 周</code>（例如 <code>0 10 * * *</code> 代表每日 10:00）。<br />
              • <b>防注入安全</b>：严格限制输入白名单，自动拦截系统命令注入（<code>;</code>、<code>|</code>、<code>$</code> 等）及字母指令。<br />
              • <b>防 DoS 频控</b>：设有 30 分钟最小执行间隔安全阈值，严禁秒级/分钟级极高频轮询，防止域名注册局拉黑或 Telegram 封号。
            </div>
          </el-alert>

          <el-form label-position="top">
            <!-- Domain Check Cron -->
            <el-form-item label="域名证书巡检与 WHOIS 更新（北京时间）">
              <el-input
                v-model="form.domainCheckCron"
                placeholder="例如: 0 10 * * * (每天上午 10:00)"
                clearable
              >
                <template #prepend>Cron</template>
              </el-input>

              <div class="preset-bar">
                <span class="preset-label">快捷预设:</span>
                <el-button size="small" round @click="setDomainPreset('0 10 * * *')">每天 10:00 (推荐)</el-button>
                <el-button size="small" round @click="setDomainPreset('0 6 * * *')">每天 06:00</el-button>
                <el-button size="small" round @click="setDomainPreset('0 12 * * *')">每天 12:00</el-button>
                <el-button size="small" round @click="setDomainPreset('0 */12 * * *')">每 12 小时一次</el-button>
              </div>

              <div class="next-run-tag" v-if="nextDomainCheck">
                <el-tag type="success" size="small" effect="plain">
                  🕒 下次巡检（北京时间）：{{ nextDomainCheck }}
                </el-tag>
              </div>

              <div class="form-tip">
                默认每天北京时间 10:00 检测启用域名的 SSL 证书。数据库没有 WHOIS 到期时间，或距离到期提醒还有 1 天时，才会更新 WHOIS。检测超时、失败时，会通过已绑定的 Telegram 发送通知。
              </div>
            </el-form-item>

            <el-divider />

            <!-- Reminder Scan Cron -->
            <el-form-item label="到期提醒扫描与消息推送时间 (Cron 表达式)">
              <el-input
                v-model="form.reminderCheckCron"
                placeholder="例如: 0 8 * * * (每天上午 08:00)"
                clearable
              >
                <template #prepend>Cron</template>
              </el-input>

              <div class="preset-bar">
                <span class="preset-label">快捷预设:</span>
                <el-button size="small" round @click="setReminderPreset('0 8 * * *')">每天 08:00 (推荐)</el-button>
                <el-button size="small" round @click="setReminderPreset('0 9 * * *')">每天 09:00</el-button>
                <el-button size="small" round @click="setReminderPreset('0 10 * * *')">每天 10:00</el-button>
                <el-button size="small" round @click="setReminderPreset('0 18 * * *')">每天 18:00</el-button>
              </div>

              <div class="next-run-tag" v-if="nextReminderCheck">
                <el-tag type="primary" size="small" effect="plain">
                  🕒 下次提醒推送时间：{{ nextReminderCheck }}
                </el-tag>
              </div>

              <div class="form-tip">
                系统定时扫描即将到期的域名与待办事项，并通过 Telegram 机器人自动向绑定用户推送预警消息。
              </div>
            </el-form-item>

            <div class="btn-group">
              <el-button
                type="primary"
                :loading="savingCron"
                :icon="Clock"
                @click="handleSaveCron"
              >
                保存定时任务调度周期
              </el-button>
            </div>
          </el-form>
        </el-card>

        <!-- Change Password -->
        <el-card shadow="never" class="settings-card" style="margin-top: 20px">
          <template #header>
            <div class="card-header">
              <el-icon :size="18"><Lock /></el-icon>
              <span>修改密码</span>
            </div>
          </template>

          <el-form label-position="top">
            <el-form-item label="新密码">
              <el-input
                v-model="newPassword"
                type="password"
                placeholder="至少 6 位新密码"
                show-password
              />
            </el-form-item>
            <el-button type="primary" :loading="savingPwd" @click="handleChangePassword">
              修改密码
            </el-button>
          </el-form>
        </el-card>
      </el-col>

      <!-- Guide Card -->
      <el-col :xs="24" :lg="10">
        <el-card shadow="never" class="guide-card">
          <template #header>
            <div class="card-header">
              <el-icon :size="18"><QuestionFilled /></el-icon>
              <span>系统运行 & 调度说明</span>
            </div>
          </template>

          <div class="guide-content">
            <h4>第一步：创建机器人</h4>
            <ol>
              <li>在 Telegram 搜索 <code>@BotFather</code> 发送 <code>/newbot</code></li>
              <li>复制获得的 <code>HTTP API Token</code> 填入左侧</li>
            </ol>

            <h4>第二步：绑定用户与接收通知</h4>
            <ol>
              <li>进入你创建的机器人，点击 <code>/start</code> 开启对话</li>
              <li>在对话框中直接发送 <code>/bind 你的用户名 你的密码</code> 即可一键绑定！</li>
              <li>或通过 <code>@userinfobot</code> 获取数字 Chat ID 填入保存</li>
            </ol>

            <h4>第三步：配置 Webhook 交互助手</h4>
            <ol>
              <li>在左侧填入公网 HTTPS 地址（如 <code>https://域名/api/telegram/webhook</code>）</li>
              <li>点击「保存配置」，系统将<b>自动向 Telegram 服务器注册 Webhook</b> 与 Secret Token</li>
            </ol>

            <h4>第四步：在 Telegram 里直接管理</h4>
            <ol>
              <li>在 Bot 中发送 <code>/start</code>，即可弹出专属快捷操作菜单</li>
              <li>
                <b>添加域名监控</b>：点击「➕ 添加域名」，<b>60 秒内回复</b>域名即可开启监控并获取 SSL/WHOIS 状态
              </li>
              <li>
                <b>添加待办任务</b>：点击「➕ 添加待办」，按提示<b>60 秒内回复</b>标题和到期时间即可创建待办
              </li>
              <li>
                <b>快捷查询</b>：点击「🌐 域名列表」与「📋 待办列表」随时随地查看剩余天数
              </li>
            </ol>

            <h4>第五步：定时任务调度机制</h4>
            <ol>
              <li><b>自定义执行时间</b>：支持为域名巡检和到期提醒分别配置 Cron 表达式，点击保存后<b>动态热生效</b>，无需重启服务端。</li>
              <li><b>安全防护</b>：后台对 Cron 表达式实施<b>字符白名单过滤</b>（严防注入攻击）与<b>最小 30 分钟间隔限制</b>（防 DoS 刷频）。</li>
              <li><b>关机启动补偿</b>：如果服务器关机错过了巡检或提醒时间，开机启动 5 秒后会自动触发快速补偿检查，确保任务不遗漏。</li>
            </ol>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Bell, Lock, Promotion, QuestionFilled, Connection, Clock, Setting } from '@element-plus/icons-vue'
import { getProfileApi, updateProfileApi, syncTelegramWebhookApi } from '../../api/auth'
import { testTelegramApi } from '../../api/notification'
import { useUserStore } from '../../store/user'

const userStore = useUserStore()

const saving = ref(false)
const syncingHook = ref(false)
const testing = ref(false)
const savingPwd = ref(false)
const savingCron = ref(false)
const newPassword = ref('')

const form = ref({
  telegramBotToken: '',
  telegramChatId: '',
  telegramWebhookUrl: '',
  telegramWebhookSecret: '',
  defaultReminderDays: 7,
  domainCheckCron: '0 10 * * *',
  reminderCheckCron: '0 8 * * *',
})

const nextDomainCheck = ref('')
const nextReminderCheck = ref('')

function setDomainPreset(val: string) {
  form.value.domainCheckCron = val
}

function setReminderPreset(val: string) {
  form.value.reminderCheckCron = val
}

function generateRandomSecret() {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let res = 'ts_'
  for (let i = 0; i < 32; i++) {
    res += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  form.value.telegramWebhookSecret = res
}

function fillDefaultWebhookUrl() {
  form.value.telegramWebhookUrl = `${window.location.origin}/api/telegram/webhook`
}

async function loadProfile() {
  try {
    const res: any = await getProfileApi()
    if (res) {
      form.value.telegramBotToken = res.telegramBotToken || ''
      form.value.telegramChatId = res.telegramChatId || ''
      form.value.telegramWebhookUrl = res.telegramWebhookUrl || ''
      form.value.telegramWebhookSecret = res.telegramWebhookSecret || ''
      form.value.defaultReminderDays = res.defaultReminderDays || 7
      form.value.domainCheckCron = res.domainCheckCron || '0 10 * * *'
      form.value.reminderCheckCron = res.reminderCheckCron || '0 8 * * *'
      nextDomainCheck.value = res.nextDomainCheck || ''
      nextReminderCheck.value = res.nextReminderCheck || ''
      userStore.setProfile(res)
    }
  } catch (e) {
    // handled
  }
}

async function handleSaveProfile() {
  saving.value = true
  try {
    const res: any = await updateProfileApi({
      telegramBotToken: form.value.telegramBotToken,
      telegramChatId: form.value.telegramChatId,
      telegramWebhookUrl: form.value.telegramWebhookUrl,
      telegramWebhookSecret: form.value.telegramWebhookSecret,
      defaultReminderDays: form.value.defaultReminderDays,
    })
    if (res) {
      nextDomainCheck.value = res.nextDomainCheck || ''
      nextReminderCheck.value = res.nextReminderCheck || ''
      userStore.setProfile(res)
    }
    if (form.value.telegramBotToken && form.value.telegramWebhookUrl) {
      ElMessage.success('保存配置成功，并已自动向 Telegram 注册 Webhook！')
    } else {
      ElMessage.success('保存配置成功')
    }
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.message || '保存配置失败')
  } finally {
    saving.value = false
  }
}

async function handleSaveCron() {
  const dCron = form.value.domainCheckCron?.trim() || ''
  const rCron = form.value.reminderCheckCron?.trim() || ''

  if (!dCron || !rCron) {
    ElMessage.warning('域名巡检与到期提醒的 Cron 表达式均不能为空')
    return
  }

  // Pre-check for illegal characters
  const cronRegex = /^[0-9\s*,\-\/]+$/
  if (!cronRegex.test(dCron) || !cronRegex.test(rCron)) {
    ElMessage.error('Cron 表达式包含非法字符！仅允许数字、空格及 *, -, /, , 符号')
    return
  }

  savingCron.value = true
  try {
    const res: any = await updateProfileApi({
      domainCheckCron: dCron,
      reminderCheckCron: rCron,
    })
    if (res) {
      nextDomainCheck.value = res.nextDomainCheck || ''
      nextReminderCheck.value = res.nextReminderCheck || ''
      userStore.setProfile(res)
    }
    ElMessage.success('定时任务调度周期已成功更新并动态生效！')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.message || '更新定时任务失败')
  } finally {
    savingCron.value = false
  }
}

async function handleSyncWebhook() {
  if (!form.value.telegramBotToken) {
    ElMessage.warning('请先输入 Telegram Bot Token')
    return
  }
  if (!form.value.telegramWebhookUrl) {
    ElMessage.warning('请先输入公网 Webhook 回调地址')
    return
  }
  syncingHook.value = true
  try {
    await syncTelegramWebhookApi({
      webhookUrl: form.value.telegramWebhookUrl,
      secretToken: form.value.telegramWebhookSecret,
    })
    ElMessage.success('Webhook 已经成功同步更新至 Telegram 服务器！')
  } catch (e: any) {
    ElMessage.error(e.response?.data?.message || e.message || '同步 Webhook 失败')
  } finally {
    syncingHook.value = false
  }
}

async function handleTestTelegram() {
  if (!form.value.telegramBotToken || !form.value.telegramChatId) {
    ElMessage.warning('请先填写并保存 Telegram Bot Token 和 Chat ID')
    return
  }
  testing.value = true
  try {
    await testTelegramApi()
    ElMessage.success('测试消息已发送，请打开 Telegram 查收！')
  } catch (e) {
    // handled
  } finally {
    testing.value = false
  }
}

async function handleChangePassword() {
  if (!newPassword.value || newPassword.value.length < 6) {
    ElMessage.warning('新密码长度不能少于 6 位')
    return
  }
  savingPwd.value = true
  try {
    await updateProfileApi({ newPassword: newPassword.value })
    ElMessage.success('密码修改成功')
    newPassword.value = ''
  } catch (e) {
    // handled
  } finally {
    savingPwd.value = false
  }
}

onMounted(() => {
  loadProfile()
})
</script>

<style scoped>
.settings-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.settings-header-banner {
  background: #fff;
  border-radius: 12px;
  padding: 16px 20px;
  border: 1px solid #ebeef5;
}

.banner-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.title-text {
  font-size: 18px;
  font-weight: 600;
  color: #1e293b;
}

.banner-desc {
  font-size: 13px;
  color: #64748b;
  margin-top: 6px;
  line-height: 1.5;
}

.settings-card,
.guide-card {
  border-radius: 12px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 6px;
  line-height: 1.5;
}

.form-tip code {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  color: #409eff;
}

.preset-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.preset-label {
  font-size: 12px;
  color: #909399;
}

.next-run-tag {
  margin-top: 8px;
}

.btn-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 24px;
}

.guide-content {
  font-size: 14px;
  color: #475569;
  line-height: 1.7;
}

.guide-content h4 {
  margin: 16px 0 8px;
  color: #1e293b;
}

.guide-content ol {
  padding-left: 20px;
  margin: 0;
}

.guide-content li {
  margin-bottom: 8px;
}

.guide-content code {
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 4px;
  color: #e11d48;
  font-family: monospace;
}
</style>
