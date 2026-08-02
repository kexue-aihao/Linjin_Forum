<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { fetchAdminReports, resolveReport, type AdminReport } from '@/api/admin'
import { relativeTime } from '@/utils/time'

const router = useRouter()

const items = ref<AdminReport[]>([])
const total = ref(0)
const page = ref(1)
const status = ref<'pending' | 'resolved' | 'dismissed' | 'all'>('pending')
const loading = ref(false)

const statusText: Record<string, string> = {
  pending: '待处理',
  resolved: '已删除内容',
  dismissed: '已忽略',
}

async function load() {
  loading.value = true
  try {
    const res = await fetchAdminReports(page.value, status.value)
    items.value = res.items
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function act(r: AdminReport, action: 'dismiss' | 'delete') {
  await resolveReport(r.id, action)
  message.success(action === 'delete' ? '内容已删除，相关举报已结案' : '举报已忽略')
  load()
}

function switchStatus(s: typeof status.value) {
  status.value = s
  page.value = 1
  load()
}

function changePage(p: number) {
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="举报审核">
    <template #extra>
      <a-radio-group
        :value="status"
        size="small"
        @change="(e: any) => switchStatus(e.target.value)"
      >
        <a-radio-button value="pending">待处理</a-radio-button>
        <a-radio-button value="resolved">已处理</a-radio-button>
        <a-radio-button value="dismissed">已忽略</a-radio-button>
        <a-radio-button value="all">全部</a-radio-button>
      </a-radio-group>
    </template>

    <a-table
      :data-source="items"
      :loading="loading"
      :pagination="{ current: page, total, pageSize: 20, showSizeChanger: false, onChange: changePage }"
      row-key="id"
      size="middle"
    >
      <a-table-column title="ID" data-index="id" :width="60" />
      <a-table-column title="被举报内容" :width="300">
        <template #default="{ record }">
          <template v-if="record.target_gone">
            <a-tag>内容已删除</a-tag>
          </template>
          <template v-else>
            <div class="target">
              <a-tag :color="record.target_type === 'thread' ? 'blue' : 'cyan'" class="type-tag">
                {{ record.target_type === 'thread' ? '主题' : '回复' }}
              </a-tag>
              <a @click="router.push(`/threads/${record.thread_id}`)">{{ record.target_title || '(查看)' }}</a>
            </div>
            <div class="excerpt">{{ record.target_excerpt }}</div>
          </template>
        </template>
      </a-table-column>
      <a-table-column title="举报理由" data-index="reason" ellipsis />
      <a-table-column title="举报人" :width="110">
        <template #default="{ record }">{{ record.reporter?.username }}</template>
      </a-table-column>
      <a-table-column title="时间" :width="100">
        <template #default="{ record }">{{ relativeTime(record.created_at) }}</template>
      </a-table-column>
      <a-table-column title="状态" :width="110">
        <template #default="{ record }">
          <a-tag
            :color="record.status === 'pending' ? 'orange' : record.status === 'resolved' ? 'red' : undefined"
          >{{ statusText[record.status] ?? record.status }}</a-tag>
        </template>
      </a-table-column>
      <a-table-column title="操作" :width="180">
        <template #default="{ record }">
          <a-space v-if="record.status === 'pending'">
            <a-popconfirm
              title="删除被举报的内容？同目标的其他举报将一并结案。"
              ok-text="删除内容"
              ok-type="danger"
              cancel-text="取消"
              @confirm="act(record, 'delete')"
            >
              <a-button size="small" danger>删除内容</a-button>
            </a-popconfirm>
            <a-popconfirm title="忽略该举报（举报不成立）？" @confirm="act(record, 'dismiss')">
              <a-button size="small">忽略</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table-column>
    </a-table>
  </a-card>
</template>

<style scoped lang="scss">
.target {
  display: flex;
  align-items: center;
  gap: 4px;

  .type-tag {
    flex-shrink: 0;
    margin-inline-end: 0;
  }

  a {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.excerpt {
  margin-top: 2px;
  font-size: 12.5px;
  color: var(--ant-color-text-tertiary, #999);
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
</style>
