import { ref } from 'vue'
import { defineStore } from 'pinia'
import request from '@/api/request'

export interface SiteInfo {
  site_name: string
  email_verify: boolean
  oauth: {
    github: boolean
    google: boolean
    telegram: { enabled: boolean; bot: string }
  }
}

const DEFAULT_NAME = '麟烬论坛'

export const useSiteStore = defineStore('site', () => {
  const name = ref(DEFAULT_NAME)
  const emailVerify = ref(false)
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
      emailVerify.value = !!res.data.email_verify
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

  return { name, emailVerify, oauth, loaded, load, setName }
})
