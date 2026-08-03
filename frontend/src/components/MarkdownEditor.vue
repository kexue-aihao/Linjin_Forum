<script setup lang="ts">
import { computed, ref } from 'vue'
import MarkdownIt from 'markdown-it'
import {
  BoldOutlined,
  CodeOutlined,
  CommentOutlined,
  FontSizeOutlined,
  ItalicOutlined,
  LinkOutlined,
  PictureOutlined,
  UnorderedListOutlined,
} from '@ant-design/icons-vue'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const md = new MarkdownIt({
  html: false, // 编辑器预览不允许原始 HTML，落库后由后端统一渲染清洗
  linkify: true,
  breaks: true,
})

const mode = ref<'edit' | 'preview'>('edit')
const textareaRef = ref<HTMLTextAreaElement | null>(null)

// 与后端一致：独立成行的图床直链自动转为图片（代码块内不转换）
const imageURLLine = /^(https?:\/\/\S+\.(?:png|jpe?g|gif|webp|avif|bmp|svg))(\?\S*)?$/i
function embedBareImageURLs(src: string): string {
  let inFence = false
  return src
    .split('\n')
    .map((line) => {
      if (/^\s*(```|~~~)/.test(line)) {
        inFence = !inFence
        return line
      }
      if (inFence) return line
      const trimmed = line.trim()
      return imageURLLine.test(trimmed) ? `![](${trimmed})` : line
    })
    .join('\n')
}

const previewHtml = computed(() => md.render(embedBareImageURLs(props.modelValue || '')))

function insert(snippet: string) {
  const el = textareaRef.value
  if (!el) return
  const start = el.selectionStart
  const end = el.selectionEnd
  const val = props.modelValue || ''
  const next = val.slice(0, start) + snippet + val.slice(end)
  emit('update:modelValue', next)
  requestAnimationFrame(() => {
    el.focus()
    el.selectionStart = el.selectionEnd = start + snippet.length
  })
}

const toolbar = [
  { icon: BoldOutlined, title: '加粗', snippet: '**加粗**' },
  { icon: ItalicOutlined, title: '斜体', snippet: '*斜体*' },
  { icon: FontSizeOutlined, title: '标题', snippet: '## 标题' },
  { icon: LinkOutlined, title: '链接', snippet: '[链接文字](https://)' },
  { icon: PictureOutlined, title: '图片（也可直接粘贴图床链接独占一行）', snippet: '![图片描述](https://图床地址/xxx.png)' },
  { icon: CodeOutlined, title: '行内代码', snippet: '`code`' },
  { icon: CodeOutlined, title: '代码块', snippet: '```go\n// code\n```' },
  { icon: UnorderedListOutlined, title: '列表', snippet: '- 项目' },
  { icon: CommentOutlined, title: '引用', snippet: '> 引用' },
]
</script>

<template>
  <div class="md-editor">
    <div class="md-toolbar">
      <a-space :size="4">
        <a-button
          v-for="t in toolbar"
          :key="t.title"
          type="text"
          size="small"
          :title="t.title"
          :aria-label="t.title"
          @click="insert(t.snippet)"
        >
          <component :is="t.icon" />
        </a-button>
      </a-space>
      <a-radio-group v-model:value="mode" size="small">
        <a-radio-button value="edit">编辑</a-radio-button>
        <a-radio-button value="preview">预览</a-radio-button>
      </a-radio-group>
    </div>
    <textarea
      v-if="mode === 'edit'"
      ref="textareaRef"
      class="md-textarea"
      :value="modelValue"
      placeholder="支持 Markdown 语法…"
      @input="emit('update:modelValue', ($event.target as HTMLTextAreaElement).value)"
    />
    <div v-else class="md-preview markdown-body" v-html="previewHtml" />
  </div>
</template>

<style scoped lang="scss">
.md-editor {
  border: 1px solid var(--ant-color-border, #d9d9d9);
  border-radius: 7px;
  overflow: hidden;

  .md-toolbar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: nowrap;
    overflow-x: auto;
    padding: 6px 8px;
    border-bottom: 1px solid var(--ant-color-border, #d9d9d9);
    background: var(--ant-color-fill-quaternary, #f2eee8);

    :deep(.ant-space) {
      flex-shrink: 0;
    }

    :deep(.ant-radio-group) {
      flex-shrink: 0;
    }
  }

  .md-textarea {
    width: 100%;
    min-height: 220px;
    border: none;
    outline: none;
    resize: vertical;
    padding: 12px;
    font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
    font-size: 14px;
    line-height: 1.7;
    background: transparent;
    color: inherit;

    &:focus {
      box-shadow: inset 0 0 0 2px var(--ant-color-primary-bg);
    }
  }

  .md-preview {
    min-height: 220px;
    padding: 12px;
    font-size: 14px;
    line-height: 1.7;
  }
}
</style>
