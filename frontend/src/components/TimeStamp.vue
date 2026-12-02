<script setup lang="ts">
import { computed } from 'vue'
import { t } from '../i18n'
import { fullStamp, relativeTime } from '../utils/time'

const props = defineProps<{ createdAt: number; updatedAt?: number | null }>()

const created = computed(() => fullStamp(props.createdAt))
const updated = computed(() => (props.updatedAt ? fullStamp(props.updatedAt) : ''))
const title = computed(() =>
  props.updatedAt
    ? t('messages.createdEditedAt', { created: created.value, updated: updated.value })
    : t('messages.createdAt', { time: created.value }),
)
</script>

<template>
  <span class="msg-time" :title="title">
    <span class="msg-ago">{{ relativeTime(createdAt) }}</span>
    <span class="msg-sep" aria-hidden="true">·</span>
    <span class="msg-abs">{{ created }}</span>
    <template v-if="updatedAt">
      <span class="msg-sep" aria-hidden="true">·</span>
      <span class="msg-edited" :title="t('messages.editedAt', { time: updated })">{{ t('messages.edited') }}</span>
    </template>
  </span>
</template>

<style scoped>
.msg-time { display: inline-flex; flex-wrap: wrap; align-items: center; gap: 0 6px; color: var(--muted); font-size: 12.5px; white-space: nowrap; }
.msg-sep { color: var(--line-strong); }
.msg-abs { font-variant-numeric: tabular-nums; }
/* 「已编辑」做成小胶囊，别贴着时间戳 */
.msg-edited { padding: 1px 7px; border-radius: 999px; background: var(--accent-soft); color: var(--accent); font-size: 11.5px; }
</style>
