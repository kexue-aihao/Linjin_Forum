<script setup lang="ts">
// 展示后端已渲染并清洗的 HTML（content_html）。
defineProps<{ html: string }>()
</script>

<template>
  <div class="markdown-body" v-html="html || ''" />
</template>

<style lang="scss">
/* markdown 内容通用样式（配合后端清洗后的 HTML） */
.markdown-body {
  font-size: 14.5px;
  line-height: 1.75;
  word-break: break-word;

  h1,
  h2,
  h3,
  h4 {
    margin: 1.2em 0 0.6em;
    font-weight: 600;
    line-height: 1.4;
  }

  h1 {
    font-size: 1.6em;
    border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
    padding-bottom: 0.3em;
  }

  h2 {
    font-size: 1.35em;
    border-bottom: 1px solid var(--ant-color-border-secondary, #f0f0f0);
    padding-bottom: 0.3em;
  }

  p {
    margin: 0.6em 0;
  }

  blockquote {
    margin: 0.8em 0;
    padding: 4px 14px;
    border-left: 4px solid var(--ant-color-primary, #1677ff);
    background: var(--ant-color-fill-quaternary, #f5f5f5);
    color: var(--ant-color-text-secondary, #666);
  }

  pre {
    background: #282c34;
    color: #abb2bf;
    padding: 14px;
    border-radius: 8px;
    overflow-x: auto;
    font-size: 13px;

    code {
      background: transparent;
      padding: 0;
      color: inherit;
    }
  }

  code {
    background: var(--ant-color-fill-tertiary, #f0f0f0);
    padding: 2px 6px;
    border-radius: 4px;
    font-size: 0.9em;
    font-family: 'SFMono-Regular', Consolas, Menlo, monospace;
  }

  a {
    color: var(--ant-color-primary, #1677ff);
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }

  img {
    max-width: 100%;
    border-radius: 6px;
  }

  table {
    border-collapse: collapse;
    margin: 1em 0;

    th,
    td {
      border: 1px solid var(--ant-color-border, #d9d9d9);
      padding: 6px 12px;
    }

    th {
      background: var(--ant-color-fill-quaternary, #f5f5f5);
    }
  }

  ul,
  ol {
    padding-left: 1.6em;
    margin: 0.6em 0;
  }

  hr {
    border: none;
    border-top: 1px solid var(--ant-color-border, #d9d9d9);
    margin: 1.2em 0;
  }
}
</style>
