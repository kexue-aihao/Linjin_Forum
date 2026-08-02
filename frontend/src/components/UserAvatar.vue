<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import type { User } from '@/types'

const props = withDefaults(
  defineProps<{ user?: User | null; size?: number | 'small' | 'large'; link?: boolean }>(),
  { size: 'small', link: true },
)

const router = useRouter()

const initial = computed(() => {
  const u = props.user
  const name = u?.nickname || u?.username || '?'
  return name[0]?.toUpperCase() ?? '?'
})

// 根据用户 ID 生成稳定的头像底色
const colors = ['#1677ff', '#13c2c2', '#722ed1', '#eb2f96', '#fa8c16', '#52c41a', '#f5222d']
const bg = computed(() => colors[(props.user?.id ?? 0) % colors.length])

function go() {
  if (props.link && props.user?.id) {
    router.push(`/users/${props.user.id}`)
  }
}
</script>

<template>
  <a-avatar
    :size="size"
    :src="user?.avatar || undefined"
    :style="{ backgroundColor: user?.avatar ? undefined : bg, cursor: link ? 'pointer' : 'default' }"
    @click.stop="go"
  >
    {{ initial }}
  </a-avatar>
</template>
