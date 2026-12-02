<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { t } from '../i18n'
import { deleteMessage } from '../store'
import type { Message } from '../types'
import TimeStamp from './TimeStamp.vue'

const props = defineProps<{ message: Message }>()
const emit = defineEmits<{ open: []; edit: [] }>()

const title = computed(() => {
  const text = (props.message.title || '').trim()
  if (text) return text
  const firstLine = (props.message.text || '').split('\n')[0].trim()
  if (firstLine) return firstLine
  const attachment = props.message.attachments?.[0]
  return attachment ? attachment.name : '—'
})

const preview = computed(() => {
  const text = (props.message.text || '').trim()
  // 老消息没有标题时标题已经用正文首行兜底，再显示预览就重复了
  return text && props.message.title?.trim() ? text : ''
})

const confirming = ref(false)
let timer: number | null = null

function stopTimer(): void {
  if (timer !== null) {
    window.clearTimeout(timer)
    timer = null
  }
}

function onDelete(): void {
  if (!confirming.value) {
    confirming.value = true
    stopTimer()
    timer = window.setTimeout(() => {
      confirming.value = false
      timer = null
    }, 3000)
    return
  }
  stopTimer()
  confirming.value = false
  void deleteMessage(props.message.id)
}

onBeforeUnmount(stopTimer)
</script>

<template>
  <article class="announce">
    <button type="button" class="announce-main" @click="emit('open')">
      <TimeStamp :created-at="message.createdAt" :updated-at="message.updatedAt ?? null" />
      <strong class="announce-title">{{ title }}</strong>
      <p v-if="preview" class="announce-preview">{{ preview }}</p>
    </button>
    <div class="announce-actions">
      <button type="button" class="link-action" @click.stop="emit('edit')">{{ t('messages.action.edit') }}</button>
      <button
        type="button"
        class="link-action is-danger"
        :class="{ 'is-confirming': confirming }"
        @click.stop="onDelete"
      >
        {{ confirming ? t('messages.confirmDelete') : t('messages.action.delete') }}
      </button>
    </div>
  </article>
</template>

<style scoped>
.announce { display: flex; flex-direction: column; gap: 6px; padding: 12px 0; border-bottom: 1px solid var(--line); }
.announce:last-child { border-bottom: 0; }
.announce-main { display: flex; flex-direction: column; gap: 4px; padding: 0; border: 0; background: none; color: inherit; text-align: left; cursor: pointer; }
.announce-main:hover .announce-title { color: var(--accent); }
.announce-title { display: block; font-size: 14px; font-weight: 600; line-height: 1.45; }
.announce-preview {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  margin: 0;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--muted);
}
.announce-actions { display: flex; justify-content: flex-end; gap: 14px; }
.announce :deep(.msg-time) { font-size: 11px; }
.announce :deep(.msg-time .msg-abs),
.announce :deep(.msg-time .msg-sep) { display: none; }
</style>
