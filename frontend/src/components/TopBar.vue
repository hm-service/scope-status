<script setup lang="ts">
import { computed } from 'vue'
import { THEME_ICONS } from '../icons'
import { t } from '../i18n'
import {
  links,
  refreshStatus,
  reloadConfig,
  services,
  state,
  streamClass,
  streamText,
  streamTitle,
  title,
  toggleLang,
  toggleTheme,
} from '../store'

const servicesOnline = computed(() => services.value.filter((service) => service.online).length)
const linksOnline = computed(() => links.value.filter((link) => link.online).length)
const themeTitle = computed(() => (state.theme === 'light' ? t('actions.toDark') : t('actions.toLight')))
</script>

<template>
  <header class="app-top">
    <div class="brand">
      <h1 id="title">{{ title }}</h1>
      <p class="meta">
        <span id="services-meta">{{ services.length ? t('star.meta.services', { online: servicesOnline, total: services.length }) : t('star.meta.servicesEmpty') }}</span>
        <span class="sep">/</span>
        <span id="links-meta">{{ links.length ? t('star.meta.links', { online: linksOnline, total: links.length }) : t('star.meta.linksEmpty') }}</span>
        <span class="sep">/</span>
        <span id="messages-meta">{{ state.messages.length ? t('star.meta.messages', { count: state.messages.length }) : t('star.meta.messagesEmpty') }}</span>
        <span id="stream" :class="streamClass" :title="streamTitle || undefined">{{ streamText }}</span>
      </p>
    </div>
    <div class="app-actions">
      <button id="refresh" type="button" :title="t('actions.refreshTitle')" :disabled="state.refreshing" @click="refreshStatus">
        {{ state.refreshing ? t('actions.refreshing') : t('actions.refresh') }}
      </button>
      <button id="reload" type="button" :title="t('actions.reloadTitle')" :disabled="state.reloading" @click="reloadConfig">
        {{ state.reloading ? t('actions.reloading') : t('actions.reload') }}
      </button>
      <button id="lang" type="button" :title="t('actions.langTitle')" @click="toggleLang">{{ t('actions.lang') }}</button>
      <button id="theme" type="button" :title="themeTitle" v-html="THEME_ICONS[state.theme]" @click="toggleTheme"></button>
    </div>
  </header>
</template>
