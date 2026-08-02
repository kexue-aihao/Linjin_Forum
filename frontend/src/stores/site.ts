import { ref } from 'vue'
import { defineStore } from 'pinia'
import request from '@/api/request'

export interface SiteInfo {
  site_name: string
  oauth: {
    github: boolean
    google: boolean
    telegram: { enabled: boolean; bot: string }
  }
}

const DEFAULT_NAME = '麟烬论坛'

export const useSiteStore = defineStore('site', () => {
  const name = ref(DEFAULT_NAME)
  const oauth = ref<SiteInfo['oauth']>({
    github: false,
    google: false,
    telegram: { enabled: false, bot: '' },
  })
  const loaded = ref(false)

  async function load() {
    if (loaded.value) return
    try {
      const res = (await request.get('/site')) as { data: SiteInfo }
      name.value = res.data.site_name || DEFAULT_NAME
      oauth.value = res.data.oauth
      loaded.value = true
      document.title = document.title.replace(DEFAULT_NAME, name.value)
    } catch {
      // 静默，使用默认站点名
    }
  }

  function setName(n: string) {
    name.value = n || DEFAULT_NAME
  }

  return { name, oauth, loaded, load, setName }
})
