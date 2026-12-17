<template>
  <el-container class="layout-container">
    <el-aside width="240px" class="aside">
      <div class="logo">
        <el-icon :size="24" color="#409EFF"><AlarmClock /></el-icon>
        <span class="logo-text">Task Schedule</span>
      </div>
      <el-menu
        :default-active="activeRoute"
        router
        class="side-menu"
        background-color="#1e222d"
        text-color="#a6adb4"
        active-text-color="#409eff"
      >
        <el-menu-item index="/dashboard">
          <el-icon><Odometer /></el-icon>
          <span>控制面板</span>
        </el-menu-item>
        <el-menu-item index="/domains">
          <el-icon><Connection /></el-icon>
          <span>域名监控</span>
        </el-menu-item>
        <el-menu-item index="/api-monitors">
          <el-icon><Cpu /></el-icon>
          <span>接口检测</span>
        </el-menu-item>
        <el-menu-item index="/totp">
          <el-icon><Key /></el-icon>
          <span>谷歌验证器</span>
        </el-menu-item>
        <el-menu-item index="/todos">
          <el-icon><Calendar /></el-icon>
          <span>TODO 提醒</span>
        </el-menu-item>
        <el-menu-item index="/notifications">
          <el-icon><Bell /></el-icon>
          <span>推送日志</span>
        </el-menu-item>
        <el-menu-item index="/settings">
          <el-icon><Setting /></el-icon>
          <span>系统设置</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-left">
          <el-icon v-if="currentIcon" :size="20" class="header-icon">
            <component :is="currentIcon" />
          </el-icon>
          <span class="page-title">{{ currentTitle }}</span>
        </div>
        <div class="header-right">
          <el-dropdown @command="handleCommand">
            <span class="user-info">
              <el-avatar :size="32" class="user-avatar">{{ avatarChar }}</el-avatar>
              <span class="username">{{ userStore.profile?.username || '用户' }}</span>
              <el-icon class="el-icon--right"><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item :icon="Setting" command="settings">系统设置</el-dropdown-item>
                <el-dropdown-item divided :icon="SwitchButton" command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="main-content">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import {
  AlarmClock,
  Odometer,
  Connection,
  Cpu,
  Key,
  Calendar,
  Bell,
  Setting,
  SwitchButton,
  ArrowDown,
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeRoute = computed(() => route.path)
const currentTitle = computed(() => (route.meta.title as string) || '')
const iconMap: Record<string, any> = {
  '/dashboard': Odometer,
  '/domains': Connection,
  '/api-monitors': Cpu,
  '/totp': Key,
  '/todos': Calendar,
  '/notifications': Bell,
  '/settings': Setting,
}
const currentIcon = computed(() => iconMap[route.path] || null)
const avatarChar = computed(() => {
  const name = userStore.profile?.username || 'U'
  return name.charAt(0).toUpperCase()
})

onMounted(() => {
  userStore.fetchProfile()
})

function handleCommand(command: string) {
  if (command === 'logout') {
    userStore.logout()
    router.push('/login')
  } else if (command === 'settings') {
    router.push('/settings')
  }
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
  width: 100vw;
  overflow: hidden;
  background-color: #f5f7fa;
}

.aside {
  background-color: #1e222d;
  display: flex;
  flex-direction: column;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  padding: 0 20px;
  gap: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.logo-text {
  font-size: 18px;
  font-weight: 600;
  color: #fff;
  letter-spacing: 0.5px;
}

.side-menu {
  border-right: none;
  flex: 1;
}

.header {
  height: 60px;
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-icon {
  color: #409eff;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;
}

.user-avatar {
  background-color: #409eff;
  color: #fff;
  font-weight: 600;
}

.username {
  font-size: 14px;
  color: #606266;
}

.main-content {
  padding: 24px;
  overflow-y: auto;
  height: calc(100vh - 60px);
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.15s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
