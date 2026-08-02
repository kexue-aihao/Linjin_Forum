<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { message } from 'ant-design-vue'
import {
  createAuditRule,
  deleteAuditRule,
  fetchAuditRules,
  updateAuditRule,
  type AuditRule,
} from '@/api/admin'
import { fullTime } from '@/utils/time'

const items = ref<AuditRule[]>([])
const loading = ref(false)

const modalOpen = ref(false)
const editing = ref<AuditRule | null>(null)
const form = reactive({ pattern: '', note: '', enabled: true })
const saving = ref(false)

// 本地正则试验区
const testText = ref('')
const testResult = ref<'' | 'hit' | 'miss' | 'invalid'>('')

async function load() {
  loading.value = true
  try {
    items.value = await fetchAuditRules()
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, { pattern: '', note: '', enabled: true })
  testText.value = ''
  testResult.value = ''
  modalOpen.value = true
}

function openEdit(r: AuditRule) {
  editing.value = r
  Object.assign(form, { pattern: r.pattern, note: r.note, enabled: r.enabled })
  testText.value = ''
  testResult.value = ''
  modalOpen.value = true
}

function runTest() {
  if (!form.pattern || !testText.value) {
    testResult.value = ''
    return
  }
  try {
    testResult.value = new RegExp(form.pattern).test(testText.value) ? 'hit' : 'miss'
  } catch {
    testResult.value = 'invalid'
  }
}

async function save() {
  if (!form.pattern.trim()) {
    message.warning('请填写正则表达式')
    return
  }
  saving.value = true
  try {
    const payload = { pattern: form.pattern.trim(), note: form.note.trim(), enabled: form.enabled }
    if (editing.value) {
      await updateAuditRule(editing.value.id, payload)
      message.success('已保存')
    } else {
      await createAuditRule(payload)
      message.success('已创建')
    }
    modalOpen.value = false
    load()
  } finally {
    saving.value = false
  }
}

async function toggleEnabled(r: AuditRule) {
  await updateAuditRule(r.id, { pattern: r.pattern, note: r.note, enabled: !r.enabled })
  message.success(r.enabled ? '已停用' : '已启用')
  load()
}

async function remove(r: AuditRule) {
  await deleteAuditRule(r.id)
  message.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <a-card title="内容审计规则">
    <template #extra>
      <a-button type="primary" @click="openCreate">新建规则</a-button>
    </template>

    <a-typography-paragraph type="secondary" style="font-size: 13px">
      发帖、编辑帖子、回复时会逐条匹配启用中的正则规则，命中即拒绝发布。正则使用 Go RE2 语法（不支持环视断言）。
    </a-typography-paragraph>

    <a-table :data-source="items" :loading="loading" :pagination="false" row-key="id" size="middle">
      <a-table-column title="ID" data-index="id" :width="60" />
      <a-table-column title="正则表达式" data-index="pattern">
        <template #default="{ record }">
          <code class="pattern">{{ record.pattern }}</code>
        </template>
      </a-table-column>
      <a-table-column title="说明" data-index="note" :width="180" ellipsis />
      <a-table-column title="状态" :width="90">
        <template #default="{ record }">
          <a-tag :color="record.enabled ? 'green' : undefined">
            {{ record.enabled ? '启用' : '停用' }}
          </a-tag>
        </template>
      </a-table-column>
      <a-table-column title="更新时间" :width="150">
        <template #default="{ record }">{{ fullTime(record.updated_at) }}</template>
      </a-table-column>
      <a-table-column title="操作" :width="200">
        <template #default="{ record }">
          <a-space>
            <a-button size="small" @click="openEdit(record)">编辑</a-button>
            <a-button size="small" @click="toggleEnabled(record)">
              {{ record.enabled ? '停用' : '启用' }}
            </a-button>
            <a-popconfirm title="删除该规则？" @confirm="remove(record)">
              <a-button size="small" danger>删除</a-button>
            </a-popconfirm>
          </a-space>
        </template>
      </a-table-column>
    </a-table>

    <a-modal
      v-model:open="modalOpen"
      :title="editing ? '编辑规则' : '新建规则'"
      :confirm-loading="saving"
      ok-text="保存"
      cancel-text="取消"
      @ok="save"
    >
      <a-form layout="vertical">
        <a-form-item label="正则表达式（Go RE2 语法）" required>
          <a-input
            v-model:value="form.pattern"
            placeholder="如：赌博|博彩|办证 或 (?i)casino"
            @change="runTest"
          />
        </a-form-item>
        <a-form-item label="规则说明（拒绝发布时展示给用户，可空）">
          <a-input v-model:value="form.note" placeholder="如：涉赌内容" :maxlength="128" />
        </a-form-item>
        <a-form-item label="启用">
          <a-switch v-model:checked="form.enabled" />
        </a-form-item>
        <a-form-item label="测试文本（本地试匹配，不影响保存）">
          <a-input v-model:value="testText" placeholder="粘贴一段文本试试是否命中" @input="runTest" />
          <div class="test-result">
            <a-tag v-if="testResult === 'hit'" color="red">命中：将被拒绝发布</a-tag>
            <a-tag v-else-if="testResult === 'miss'" color="green">未命中</a-tag>
            <a-tag v-else-if="testResult === 'invalid'" color="orange">正则无效（以浏览器语法预检，最终以服务端为准）</a-tag>
          </div>
        </a-form-item>
      </a-form>
    </a-modal>
  </a-card>
</template>

<style scoped lang="scss">
.pattern {
  font-family: 'SFMono-Regular', Consolas, Menlo, monospace;
  font-size: 12.5px;
  background: var(--ant-color-fill-tertiary, #f0f0f0);
  padding: 2px 6px;
  border-radius: 4px;
  word-break: break-all;
}

.test-result {
  margin-top: 8px;
  min-height: 24px;
}
</style>
