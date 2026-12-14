import { createApp } from 'vue'

import 'element-plus/theme-chalk/dark/css-vars.css'

// 函数式调用的组件不走模板编译，按需解析器不会为其注入样式，需手动引入
import 'element-plus/es/components/message-box/style/css'
import 'element-plus/es/components/message/style/css'
import 'element-plus/es/components/notification/style/css'
import 'element-plus/es/components/loading/style/css'

import '@/styles/tokens.scss'
import '@/styles/base.scss'
import '@/styles/element.scss'

import App from './App.vue'
import router from './router'
import { initTheme } from './stores/theme'

// 首屏即应用主题，避免浅色闪一下再切深色
initTheme()

createApp(App).use(router).mount('#app')
