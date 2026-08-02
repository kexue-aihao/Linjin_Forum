<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchStats, type AdminStats } from '@/api/admin'

const router = useRouter()
const stats = ref<AdminStats | null>(null)
const loading = ref(true)

onMounted(async () => {
  try {
    stats.value = await fetchStats()
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="dashboard">
    <a-alert
      v-if="stats?.pending_reports"
      type="warning"
      show-icon
      style="margin-bottom: 16px"
    >
      <template #message>
        有 {{ stats.pending_reports }} 条举报待处理，
        <a @click="router.push('/admin/reports')">前往审核</a>
      </template>
    </a-alert>

    <a-card title="站点概览" :loading="loading">
      <div v-if="stats" class="grid">
        <a-statistic title="用户总数" :value="stats.users">
          <template #suffix>
            <span v-if="stats.new_users" class="delta">+{{ stats.new_users }} 今日</span>
          </template>
        </a-statistic>
        <a-statistic title="主题总数" :value="stats.threads">
          <template #suffix>
            <span v-if="stats.new_threads" class="delta">+{{ stats.new_threads }} 今日</span>
          </template>
        </a-statistic>
        <a-statistic title="回复总数" :value="stats.posts" />
        <a-statistic title="版块数" :value="stats.boards" />
        <a-statistic title="待处理举报" :value="stats.pending_reports" />
      </div>
    </a-card>
  </div>
</template>

<style scoped lang="scss">
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 24px;
}

.delta {
  font-size: 12px;
  color: var(--ant-color-success, #52c41a);
  margin-left: 8px;
}
</style>
