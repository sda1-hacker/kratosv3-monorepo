import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ArcoVue from '@arco-design/web-vue'
import ArcoVueIcon from '@arco-design/web-vue/es/icon'
import '@arco-design/web-vue/dist/arco.css'

import '@/styles/kami-tokens.css'
import '@/styles/arco-kami.css'

import App from './App.vue'
import router from './router'
import { registerDirectives } from '@/directives/permission'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(ArcoVue)
app.use(ArcoVueIcon)
registerDirectives(app)

app.mount('#app')
