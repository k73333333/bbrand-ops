import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    meta: { requiresAuth: true },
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
        path: 'menu/list',
        name: 'Menu',
        component: () => import('@/views/menu/MenuList.vue')
      },
      {
        path: 'menu/add',
        name: 'MenuAdd',
        component: () => import('@/views/menu/MenuForm.vue')
      },
      {
        path: 'menu/edit/:id',
        name: 'MenuEdit',
        component: () => import('@/views/menu/MenuForm.vue')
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
      },
      {
        path: 'dealer',
        name: 'Dealer',
        component: () => import('@/views/DealerList.vue')
      },
      {
        path: 'dealer/add',
        name: 'DealerAdd',
        component: () => import('@/views/DealerForm.vue')
      },
      {
        path: 'dealer/edit/:id',
        name: 'DealerEdit',
        component: () => import('@/views/DealerForm.vue')
      },
      {
        path: 'dealer/apply',
        name: 'DealerApply',
        component: () => import('@/views/DealerApply.vue')
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

const isLoggedIn = () => {
  return localStorage.getItem('token') !== null
}

router.beforeEach((to, from, next) => {
  const requiresAuth = to.matched.some(record => record.meta?.requiresAuth !== false)
  
  if (requiresAuth && !isLoggedIn()) {
    next('/login')
  } else if (to.path === '/login' && isLoggedIn()) {
    next('/dashboard')
  } else {
    next()
  }
})

export default router
