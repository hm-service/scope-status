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
