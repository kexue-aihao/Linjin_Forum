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
      colorPrimary: isDark.value ? '#d4796c' : '#a94a3e',
      colorLink: isDark.value ? '#e28d80' : '#8f3f35',
      colorBgLayout: isDark.value ? '#1d1c1a' : '#f4f1eb',
      colorBgContainer: isDark.value ? '#282725' : '#fffdf9',
      colorBorder: isDark.value ? '#44413b' : '#d8d1c6',
      colorBorderSecondary: isDark.value ? '#393732' : '#e8e2d9',
      colorText: isDark.value ? '#f1eee8' : '#242321',
      colorTextSecondary: isDark.value ? '#b8b1a7' : '#6f6a61',
      borderRadius: 7,
    },
  }))

  return { isDark, toggle, themeConfig }
})
