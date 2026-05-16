import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useStore } from '@shared/store'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue')
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue')
      },
      {
        path: 'user',
        name: 'User',
        component: () => import('@/views/UserList.vue')
      },
      {
        path: 'user/add',
        name: 'UserAdd',
        component: () => import('@/views/UserForm.vue')
      },
      {
        path: 'user/edit/:id',
        name: 'UserEdit',
        component: () => import('@/views/UserForm.vue')
      },
      {
        path: 'role',
        name: 'Role',
        component: () => import('@/views/RoleList.vue')
      },
      {
        path: 'role/add',
        name: 'RoleAdd',
        component: () => import('@/views/RoleForm.vue')
      },
      {
        path: 'role/edit/:id',
        name: 'RoleEdit',
        component: () => import('@/views/RoleForm.vue')
      },
      {
        path: 'menu',
        name: 'Menu',
        component: () => import('@/views/MenuList.vue')
      },
      {
        path: 'menu/add',
        name: 'MenuAdd',
        component: () => import('@/views/MenuForm.vue')
      },
      {
        path: 'menu/edit/:id',
        name: 'MenuEdit',
        component: () => import('@/views/MenuForm.vue')
      },
      {
        path: 'stats',
        name: 'Stats',
        component: () => import('@/views/Stats.vue')
      },
      {
        path: 'distributor',
        name: 'Distributor',
        component: () => import('@/views/distributor/index.vue')
      },
      {
        path: 'product',
        name: 'Product',
        component: () => import('@/views/product/index.vue')
      },
      {
        path: 'marketing',
        name: 'Marketing',
        component: () => import('@/views/marketing/index.vue')
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const { isLoggedIn } = useStore()
  
  if (to.path !== '/login' && !isLoggedIn()) {
    next('/login')
  } else if (to.path === '/login' && isLoggedIn()) {
    next('/dashboard')
  } else {
    next()
  }
})

export default router
