<script setup lang="ts">
import { computed } from 'vue'
import { theme } from 'ant-design-vue'
import zhCN from 'ant-design-vue/es/locale/zh_CN'
import { useThemeStore } from '@/stores/theme'

const themeStore = useThemeStore()

const themeConfig = computed(() => ({
  algorithm: themeStore.isDark ? theme.darkAlgorithm : theme.defaultAlgorithm,
  token: {
    colorPrimary: themeStore.isDark ? '#d4796c' : '#a94a3e',
    colorLink: themeStore.isDark ? '#e28d80' : '#8f3f35',
    colorBgLayout: themeStore.isDark ? '#1d1c1a' : '#f4f1eb',
    colorBgContainer: themeStore.isDark ? '#282725' : '#fffdf9',
    colorBgElevated: themeStore.isDark ? '#302e2b' : '#fffdf9',
    colorBorder: themeStore.isDark ? '#44413b' : '#d8d1c6',
    colorBorderSecondary: themeStore.isDark ? '#393732' : '#e8e2d9',
    colorText: themeStore.isDark ? '#f1eee8' : '#242321',
    colorTextSecondary: themeStore.isDark ? '#b8b1a7' : '#6f6a61',
    borderRadius: 7,
  },
}))
</script>

<template>
  <a-config-provider :locale="zhCN" :theme="themeConfig">
    <router-view />
  </a-config-provider>
</template>
