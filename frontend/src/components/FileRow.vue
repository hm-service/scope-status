<script setup lang="ts">
import { ref } from 'vue'
import { downloadAttachment, errorMessage } from '../api'
import { ICONS } from '../icons'
import { t } from '../i18n'
import { showNotice } from '../store'
import type { Attachment } from '../types'
import { formatSize } from '../utils/format'

const props = defineProps<{ attachment: Attachment; draft?: boolean }>()
defineEmits<{ remove: [] }>()

const downloading = ref(false)

/** 导航请求带不上 Authorization 头，所以下载走 fetch（见 api.downloadAttachment）。 */
async function download(): Promise<void> {
  const url = props.attachment.url
  if (!url || downloading.value) return
  downloading.value = true
  try {
    await downloadAttachment(url, props.attachment.name)
  } catch (error) {
    showNotice(t('messages.downloadFailed', { name: props.attachment.name, message: errorMessage(error) }), 'bad')
  } finally {
    downloading.value = false
  }
}
</script>

<template>
  <li class="file-row" :class="{ 'is-draft': draft }">
    <span class="icon file-icon" v-html="ICONS.file"></span>
    <span class="file-text">
      <span class="file-name" :title="attachment.name">{{ attachment.name }}</span>
      <span class="file-size">{{ formatSize(attachment.size) }}</span>
    </span>
    <button
      v-if="!draft && attachment.url"
      type="button"
      class="file-download"
      :title="t('messages.download', { name: attachment.name })"
      :aria-label="t('messages.download', { name: attachment.name })"
      :disabled="downloading"
      v-html="ICONS.download"
      @click="download"
    ></button>
    <button
      v-if="draft"
      type="button"
      class="file-remove"
      :title="t('messages.removeFile')"
      :aria-label="t('messages.removeFileAria', { name: attachment.name })"
      v-html="ICONS.close"
      @click="$emit('remove')"
    ></button>
  </li>
</template>

<style scoped>
.file-list { display: flex; flex-direction: column; gap: 8px; margin: 0; padding: 0; list-style: none; }
.file-list:empty { display: none; }
.file-row { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border-radius: 8px; background: var(--panel-2); }
.file-icon { display: inline-flex; flex: none; color: var(--muted); }
.file-text { display: flex; flex-direction: column; flex: 1; min-width: 0; }
.file-name { font-size: 13.5px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.file-size { color: var(--muted); font-size: 12px; }
.file-download { display: inline-flex; flex: none; padding: 0; border: 0; background: none; color: var(--muted); cursor: pointer; }
.file-download:disabled { cursor: progress; opacity: .5; }
.file-download:hover { color: var(--accent); }
.file-remove { display: inline-flex; flex: none; padding: 2px; border: none; background: none; color: var(--muted); cursor: pointer; }
.file-remove:hover { color: var(--down); }
</style>
