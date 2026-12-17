import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import MainLayout from '../layout/MainLayout.vue'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/login/index.vue'),
    meta: { public: true },
  },
  {
    path: '/totp/view/:token',
    name: 'PublicTotp',
    component: () => import('../views/totp/public.vue'),
    meta: { public: true },
  },
  {
    path: '/',
    component: MainLayout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('../views/dashboard/index.vue'),
        meta: { title: '控制面板' },
      },
      {
        path: 'domains',
        name: 'Domains',
        component: () => import('../views/domain/index.vue'),
        meta: { title: '域名监控' },
      },
      {
        path: 'api-monitors',
        name: 'ApiMonitors',
        component: () => import('../views/api_monitor/index.vue'),
        meta: { title: '接口检测' },
      },
      {
        path: 'totp',
        name: 'Totp',
        component: () => import('../views/totp/index.vue'),
        meta: { title: '谷歌验证器' },
      },
      {
        path: 'todos',
        name: 'Todos',
        component: () => import('../views/todo/index.vue'),
        meta: { title: 'TODO 提醒' },
      },
      {
        path: 'notifications',
        name: 'Notifications',
        component: () => import('../views/notification/index.vue'),
        meta: { title: '推送日志' },
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('../views/settings/index.vue'),
        meta: { title: '系统设置' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard',
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  if (to.meta.public) {
    if (token && to.path === '/login') {
      next('/dashboard')
    } else {
      next()
    }
  } else {
    if (!token) {
      next('/login')
    } else {
      next()
    }
  }
})

export default router
