<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { ICONS } from '../icons'
import { t } from '../i18n'
import { closeCompose, deleteMessage, openCompose, removeDraftFile, state, submitCompose, uploadFiles } from '../store'
import type { Message } from '../types'
import FileRow from './FileRow.vue'
import TimeStamp from './TimeStamp.vue'

const props = defineProps<{ message: Message | null; creating: boolean; editing: boolean }>()
const emit = defineEmits<{ close: []; saved: [] }>()

type Mode = 'view' | 'edit' | 'create'
const mode = ref<Mode>(props.creating ? 'create' : props.editing ? 'edit' : 'view')

const compose = state.compose
const formTitle = computed(() => (mode.value === 'create' ? t('messages.compose.title') : t('messages.compose.editTitle')))
const saving = computed(() => compose.uploading > 0 || state.submitting)
const canSave = computed(() => Boolean(compose.title.trim()) && !saving.value)

const shownTitle = computed(() => {
  const message = props.message
  if (!message) return ''
  const text = (message.title || '').trim()
  if (text) return text
  return (message.text || '').split('\n')[0].trim() || '—'
})
const attachments = computed(() => props.message?.attachments || [])

const confirming = ref(false)
let timer: number | null = null
const fileInput = ref<HTMLInputElement | null>(null)

function stopTimer(): void {
  if (timer !== null) {
    window.clearTimeout(timer)
    timer = null
  }
}

function close(): void {
  closeCompose()
  emit('close')
}

function startEdit(): void {
  if (!props.message) return
  openCompose({ mode: 'edit', message: props.message })
  mode.value = 'edit'
}

function cancelEdit(): void {
  closeCompose()
  if (mode.value === 'create') close()
  else mode.value = 'view'
}

async function save(): Promise<void> {
  const ok = await submitCompose()
  if (!ok) return
  if (props.creating) {
    emit('saved')
    return
  }
  mode.value = 'view'
  emit('saved')
}

function onDelete(): void {
  if (!props.message) return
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
  emit('close')
}

function pickFiles(): void {
  fileInput.value?.click()
}

function onFiles(event: Event): void {
  const input = event.target as HTMLInputElement
  const files = [...(input.files || [])]
  input.value = ''
  void uploadFiles(files)
}

function onKey(event: KeyboardEvent): void {
  if (event.key === 'Escape') close()
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  stopTimer()
})
</script>

<template>
  <div class="modal-scrim" @click.self="close">
    <div class="announce-modal" role="dialog" aria-modal="true" aria-labelledby="announce-modal-title">
      <!-- 查看 -->
      <template v-if="mode === 'view' && message">
        <header class="modal-head">
          <div>
            <TimeStamp :created-at="message.createdAt" :updated-at="message.updatedAt ?? null" />
            <h2 id="announce-modal-title">{{ shownTitle }}</h2>
          </div>
          <button type="button" class="modal-close" :title="t('messages.close')" @click="close">✕</button>
        </header>

        <p v-if="message.text" class="modal-text">{{ message.text }}</p>
        <ul v-if="attachments.length" class="file-list modal-files">
          <FileRow v-for="(attachment, index) in attachments" :key="`${attachment.sha256}:${index}`" :attachment="attachment" />
        </ul>

        <footer class="modal-foot">
          <button type="button" class="link-action" @click="startEdit">{{ t('messages.action.edit') }}</button>
          <button
            type="button"
            class="link-action is-danger"
            :class="{ 'is-confirming': confirming }"
            @click="onDelete"
          >
            {{ confirming ? t('messages.confirmDelete') : t('messages.action.delete') }}
          </button>
          <button type="button" class="modal-close-text" @click="close">{{ t('messages.close') }}</button>
        </footer>
      </template>

      <!-- 新建 / 编辑 -->
      <template v-else>
        <header class="modal-head">
          <div>
            <h2 id="announce-modal-title">{{ formTitle }}</h2>
          </div>
          <button type="button" class="modal-close" :title="t('messages.close')" @click="cancelEdit">✕</button>
        </header>

        <form class="announce-form" @submit.prevent="save">
          <div class="field">
            <label class="field-label" for="announce-title">{{ t('messages.compose.titleLabel') }}</label>
            <input
              id="announce-title"
              v-model="compose.title"
              type="text"
              :placeholder="t('messages.compose.titlePlaceholder')"
            />
          </div>
          <div class="field">
            <label class="field-label" for="announce-text">{{ t('messages.compose.body') }}</label>
            <textarea
              id="announce-text"
              v-model="compose.text"
              rows="6"
              :placeholder="t('messages.compose.bodyPlaceholder')"
            ></textarea>
          </div>
          <div class="field">
            <div class="field-row">
              <span class="field-label">{{ t('messages.compose.attachments') }}</span>
              <button class="link-action" type="button" @click="pickFiles">
                <span class="icon" aria-hidden="true" v-html="ICONS.paperclip"></span>{{ t('messages.compose.addFile') }}
              </button>
            </div>
            <input ref="fileInput" type="file" multiple hidden @change="onFiles" />
            <p class="msg-hint" :hidden="compose.draftFiles.length > 0">{{ t('messages.compose.noFiles') }}</p>
            <ul class="file-list">
              <FileRow
                v-for="(file, index) in compose.draftFiles"
                :key="`${file.sha256}:${index}`"
                draft
                :attachment="file"
                @remove="removeDraftFile(index)"
              />
            </ul>
          </div>

          <p class="msg-hint msg-hint-bad" :hidden="!compose.error">{{ compose.error }}</p>

          <div class="form-actions">
            <button type="button" class="btn" @click="cancelEdit">{{ t('messages.compose.cancel') }}</button>
            <button type="submit" class="btn btn-primary" :disabled="!canSave">
              {{ compose.uploading > 0 ? t('messages.compose.uploading') : mode === 'create' ? t('messages.compose.send') : t('messages.compose.save') }}
            </button>
          </div>
        </form>
      </template>
    </div>
  </div>
</template>

<style scoped>
.modal-scrim {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: rgba(10, 14, 20, .45);
  backdrop-filter: blur(2px);
}
.announce-modal {
  width: min(560px, 100%);
  max-height: min(78vh, 720px);
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 20px 22px;
  background: var(--panel);
  border: 1px solid var(--line-strong);
  border-radius: 14px;
  box-shadow: 0 24px 70px rgba(10, 14, 20, .3);
  overflow: auto;
}
.modal-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 12px; }
.modal-head h2 { margin: 6px 0 0; font-size: 19px; font-weight: 650; line-height: 1.35; }
.modal-close {
  width: 30px;
  height: 30px;
  flex: none;
  border: 0;
  border-radius: 8px;
  background: var(--panel-2);
  color: var(--muted);
  cursor: pointer;
  font-size: 14px;
}
.modal-close:hover { color: var(--text); }
.modal-text { margin: 0; font-size: 13.5px; line-height: 1.75; white-space: pre-wrap; overflow-wrap: anywhere; }
.modal-files { margin-top: 2px; }
.modal-foot { display: flex; align-items: center; justify-content: flex-end; gap: 16px; margin-top: 4px; padding-top: 12px; border-top: 1px solid var(--line); }
.modal-close-text { border: 0; background: none; color: var(--muted); font-size: 12.5px; cursor: pointer; }
.modal-close-text:hover { color: var(--text); }
.link-action.is-confirming { color: var(--down); font-weight: 600; }

.announce-form { display: flex; flex-direction: column; gap: 12px; }
.field { display: flex; flex-direction: column; gap: 8px; }
.field-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.field-label { color: var(--text); font-size: 13px; }
.announce-form .field-label { font-size: 12px; color: var(--muted); }
.msg-hint { margin: 0; color: var(--muted); font-size: 12.5px; }
.msg-hint[hidden] { display: none; }
.msg-hint-bad { color: var(--down); }
.announce-form input[type="text"],
.announce-form textarea {
  width: 100%;
  padding: 9px 11px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--panel);
  color: var(--text);
  font: inherit;
  font-size: 13.5px;
  line-height: 1.6;
}
.announce-form textarea { min-height: 150px; resize: vertical; }
.announce-form input[type="text"]:focus,
.announce-form textarea:focus { outline: none; border-color: var(--accent); }
.announce-form .form-actions { display: flex; justify-content: flex-end; gap: 8px; padding-top: 4px; }
</style>
