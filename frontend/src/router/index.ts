import { createRouter, createWebHistory } from 'vue-router'
import MainLayout from '@/layouts/MainLayout.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: MainLayout,
      children: [
        {
          path: '',
          name: 'home',
          component: () => import('@/views/Home.vue'),
          meta: { title: '首页' },
        },
        {
          path: 'boards/:id',
          name: 'board',
          component: () => import('@/views/BoardDetail.vue'),
          meta: { title: '版块' },
        },
        {
          path: 'threads/new',
          name: 'thread-new',
          component: () => import('@/views/ThreadEditor.vue'),
          meta: { title: '发帖', auth: true },
        },
        {
          path: 'threads/:id',
          name: 'thread',
          component: () => import('@/views/ThreadDetail.vue'),
          meta: { title: '帖子' },
        },
        {
          path: 'threads/:id/edit',
          name: 'thread-edit',
          component: () => import('@/views/ThreadEditor.vue'),
          meta: { title: '编辑帖子', auth: true },
        },
        {
          path: 'search',
          name: 'search',
          component: () => import('@/views/SearchResults.vue'),
          meta: { title: '搜索' },
        },
        {
          path: 'notifications',
          name: 'notifications',
          component: () => import('@/views/Notifications.vue'),
          meta: { title: '通知', auth: true },
        },
        {
          path: 'messages',
          name: 'messages',
          component: () => import('@/views/Messages.vue'),
          meta: { title: '私信', auth: true },
        },
        {
          path: 'users/:id',
          name: 'user',
          component: () => import('@/views/UserProfile.vue'),
          meta: { title: '个人主页' },
        },
        {
          path: 'profile',
          name: 'profile',
          component: () => import('@/views/UserProfile.vue'),
          meta: { title: '我的主页', auth: true },
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('@/views/Settings.vue'),
          meta: { title: '设置', auth: true },
        },
        {
          path: 'admin',
          component: () => import('@/views/admin/AdminLayout.vue'),
          meta: { auth: true },
          children: [
            {
              path: '',
              name: 'admin-dashboard',
              component: () => import('@/views/admin/Dashboard.vue'),
              meta: { title: '管理后台' },
            },
            {
              path: 'users',
              name: 'admin-users',
              component: () => import('@/views/admin/Users.vue'),
              meta: { title: '用户管理' },
            },
            {
              path: 'boards',
              name: 'admin-boards',
              component: () => import('@/views/admin/Boards.vue'),
              meta: { title: '版块管理' },
            },
            {
              path: 'content',
              name: 'admin-content',
              component: () => import('@/views/admin/Content.vue'),
              meta: { title: '内容审核' },
            },
            {
              path: 'tags',
              name: 'admin-tags',
              component: () => import('@/views/admin/Tags.vue'),
              meta: { title: '标签管理' },
            },
            {
              path: 'audit',
              name: 'admin-audit',
              component: () => import('@/views/admin/Audit.vue'),
              meta: { title: '审计规则' },
            },
            {
              path: 'site',
              name: 'admin-site',
              component: () => import('@/views/admin/Site.vue'),
              meta: { title: '站点设置' },
            },
            {
              path: 'reports',
              name: 'admin-reports',
              component: () => import('@/views/admin/Reports.vue'),
              meta: { title: '举报审核' },
            },
          ],
        },
      ],
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/Login.vue'),
      meta: { title: '登录' },
    },
    {
      path: '/register',
      name: 'register',
      component: () => import('@/views/Register.vue'),
      meta: { title: '注册' },
    },
    {
      path: '/oauth/result',
      name: 'oauth-result',
      component: () => import('@/views/OAuthResult.vue'),
      meta: { title: '登录中' },
    },
    {
      path: '/oauth/result',
      name: 'oauth-result',
      component: () => import('@/views/OAuthResult.vue'),
      meta: { title: '第三方登录' },
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
})

// 需要登录的路由统一跳转登录页（带回跳地址）
router.beforeEach((to) => {
  if (to.meta.auth && !localStorage.getItem('forum-token')) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${String(to.meta.title)} - 麟烬论坛` : '麟烬论坛'
})

export default router
