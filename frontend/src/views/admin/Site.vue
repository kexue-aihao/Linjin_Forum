<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { message } from 'ant-design-vue'
import { updateSiteSettings } from '@/api/admin'
import { useSiteStore } from '@/stores/site'

const siteStore = useSiteStore()
const siteName = ref('')
const saving = ref(false)

async function save() {
  const name = siteName.value.trim()
  if (!name) {
    message.warning('站点名称不能为空')
    return
  }
  saving.value = true
  try {
    await updateSiteSettings({ site_name: name })
    siteStore.setName(name)
    message.success('已保存，全站生效')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await siteStore.load()
  siteName.value = siteStore.name
})
</script>

<template>
  <a-card title="站点设置">
    <a-form layout="vertical" style="max-width: 480px">
      <a-form-item label="站点名称" required>
        <a-input v-model:value="siteName" :maxlength="64" show-count placeholder="如：麟烬论坛" />
        <div class="hint">
          生效范围：浏览器标题、页头名称、登录/注册页，以及之后新绑定二步验证时
          验证器中显示的发行方名称。
        </div>
      </a-form-item>
      <a-button type="primary" :loading="saving" @click="save">保存</a-button>
    </a-form>
  </a-card>
</template>

<style scoped>
.hint {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);
}
</style>
