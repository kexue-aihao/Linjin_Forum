import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { theme } from 'ant-design-vue'

const THEME_KEY = 'forum-theme'

// 自定义样式的暗色变量挂在 html.dark 上（见 styles/index.scss），
// 与 antd 组件的 darkAlgorithm 同步切换
function applyHtmlClass(dark: boolean) {
  document.documentElement.classList.toggle('dark', dark)
}

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref(localStorage.getItem(THEME_KEY) === 'dark')
  applyHtmlClass(isDark.value)

  function toggle() {
    isDark.value = !isDark.value
    localStorage.setItem(THEME_KEY, isDark.value ? 'dark' : 'light')
    applyHtmlClass(isDark.value)
  }

  const themeConfig = computed(() => ({
    algorithm: isDark.value ? theme.darkAlgorithm : theme.defaultAlgorithm,
    token: {
      colorPrimary: '#1677ff',
      borderRadius: 8,
    },
  }))

  return { isDark, toggle, themeConfig }
})
