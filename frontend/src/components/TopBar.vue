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

<style scoped>
.app-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  padding: 22px 28px 0;
}
.app-top h1 { margin: 0; font-size: 17px; font-weight: 600; letter-spacing: .5px; }
.meta { display: flex; align-items: center; flex-wrap: wrap; gap: 0 4px; margin: 5px 0 0; color: var(--muted); font-size: 12px; }
.meta .sep { opacity: .45; margin: 0 2px; }
.meta #stream { margin-left: 6px; white-space: nowrap; }
.stream-live { color: var(--up); }
.stream-wait { color: var(--muted); }
.stream-off { color: var(--warn); }
.app-actions { display: flex; gap: 8px; flex-wrap: wrap; justify-content: flex-end; }
.app-actions button {
  height: 30px;
  padding: 0 12px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: color-mix(in srgb, var(--panel) 72%, transparent);
  color: var(--muted);
  font-size: 12px;
  cursor: pointer;
}
.app-actions button:hover { color: var(--text); border-color: var(--line-strong); }
.app-actions button[disabled] { opacity: .55; cursor: progress; }
.app-actions #theme { width: 34px; padding: 0; }

@media (max-width: 820px) {
  .app-top { flex-direction: column; align-items: stretch; padding: 16px 16px 0; }
  .meta { flex-direction: row; align-items: center; justify-content: flex-start; gap: 2px 6px; }
  .app-actions { justify-content: flex-start; }
}
</style>
