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
