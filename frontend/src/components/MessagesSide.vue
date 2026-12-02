<script setup lang="ts">
import { ref } from 'vue'
import { t } from '../i18n'
import { closeCompose, openCompose, state } from '../store'
import type { Message } from '../types'
import AnnouncementModal from './AnnouncementModal.vue'
import MessageCard from './MessageCard.vue'

type ModalState = { kind: 'create' } | { kind: 'view'; message: Message; editing: boolean }

const modal = ref<ModalState | null>(null)

function openCreate(): void {
  openCompose()
  modal.value = { kind: 'create' }
}

function openView(message: Message): void {
  modal.value = { kind: 'view', message, editing: false }
}

function openEdit(message: Message): void {
  openCompose({ mode: 'edit', message })
  modal.value = { kind: 'view', message, editing: true }
}

function closeModal(): void {
  closeCompose()
  modal.value = null
}

function onSaved(): void {
  const current = modal.value
  if (!current) return
  if (current.kind === 'view') {
    const updated = state.messages.find((message) => message.id === current.message.id) ?? null
    modal.value = updated ? { kind: 'view', message: updated, editing: false } : null
  } else {
    modal.value = null
  }
}
</script>

<template>
  <section class="msgs-panel">
    <header class="side-head">
      <h2>{{ t('tabs.messages') }}</h2>
      <span>{{ state.messages.length ? t('star.meta.messages', { count: state.messages.length }) : t('star.meta.messagesEmpty') }}</span>
    </header>
    <button type="button" class="compose-open" @click="openCreate">
      <span class="plus" aria-hidden="true">+</span>{{ t('star.write') }}
    </button>
    <div class="msg-list">
      <MessageCard
        v-for="message in state.messages"
        :key="message.id"
        :message="message"
        @open="openView(message)"
        @edit="openEdit(message)"
      />
      <p v-if="!state.messages.length" class="side-empty">{{ t('empty.messages') }}</p>
    </div>

    <AnnouncementModal
      v-if="modal"
      :message="modal.kind === 'view' ? modal.message : null"
      :creating="modal.kind === 'create'"
      :editing="modal.kind === 'view' && modal.editing"
      @close="closeModal"
      @saved="onSaved"
    />
  </section>
</template>

<style scoped>
.msgs-panel { display: flex; flex-direction: column; min-height: 0; flex: 1; padding: 16px 20px 0; }
.side-head { display: flex; align-items: baseline; justify-content: space-between; gap: 10px; margin-bottom: 11px; }
.side-head h2 { margin: 0; font-size: 12px; letter-spacing: .6px; color: var(--muted); font-weight: 600; }
.side-head span { font-size: 11px; color: var(--muted); }
.compose-open {
  width: 100%;
  padding: 10px 11px;
  text-align: left;
  border: 1px dashed var(--line-strong);
  border-radius: 9px;
  background: none;
  color: var(--muted);
  font-size: 12px;
  cursor: pointer;
}
.compose-open:hover { border-color: var(--accent); color: var(--accent); }
.compose-open .plus { margin-right: 6px; }
.msg-list {
  flex: 1;
  overflow: auto;
  min-height: 0;
  padding-right: 6px;
  scrollbar-width: thin;
  scrollbar-color: var(--line-strong) transparent;
}
.msg-list::-webkit-scrollbar { width: 6px; }
.msg-list::-webkit-scrollbar-thumb { background: var(--line-strong); border-radius: 3px; }
.msg-list::-webkit-scrollbar-track { background: transparent; }
.side-empty { margin: 6px 0 0; color: var(--muted); font-size: 12px; }

@media (max-width: 820px) {
  .msgs-panel { padding: 14px 16px 0; }
  .msg-list { overflow: visible; }
}
</style>
