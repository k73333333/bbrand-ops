/*
 * @Author: fukaidong
 * @Description: -
 * @Date: 2026-05-15
 * @LastEditTime: 2026-05-22
 */
import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
import router from './router'
import { useStore } from '@shared/store'

const app = createApp(App)

const { loadUserFromStorage, loadSidebarState } = useStore()
loadUserFromStorage()
loadSidebarState()

app.use(router)
app.mount('#app')
