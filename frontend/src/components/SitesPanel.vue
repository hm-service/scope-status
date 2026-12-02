<script setup lang="ts">
import { computed, reactive } from 'vue'
import { t } from '../i18n'
import { links } from '../store'
import type { Link } from '../types'

const onlineCount = computed(() => links.value.filter((link) => link.online).length)
const iconFailed = reactive(new Set<string>())

function onIconError(url: string): void {
  iconFailed.add(url)
}

function initial(name: string): string {
  return name.trim().slice(0, 2).toUpperCase()
}

function host(url: string): string {
  return url.replace(/^https?:\/\//, '').replace(/\/$/, '')
}

function latency(link: Link): string {
  return link.online && link.latencyMs != null ? `${Math.round(link.latencyMs)} ms` : t('status.offline')
}
</script>

<template>
  <section class="sites-panel">
    <header class="side-head">
      <h2>{{ t('tabs.links') }}</h2>
      <span>{{ links.length ? t('star.onlineCount', { online: onlineCount, total: links.length }) : t('star.meta.linksEmpty') }}</span>
    </header>
    <a
      v-for="link in links"
      :key="link.url"
      class="site-row"
      :class="{ down: !link.online }"
      :href="link.url"
      target="_blank"
      rel="noreferrer"
    >
      <span class="fav">
        <img v-if="link.faviconUrl && !iconFailed.has(link.url)" :src="link.faviconUrl" alt="" @error="onIconError(link.url)" />
        <template v-else>{{ initial(link.name) }}</template>
      </span>
      <span class="site-text">
        <span class="nm">{{ link.name }}</span>
        <span class="host">{{ host(link.url) }}</span>
      </span>
      <span class="ms">{{ latency(link) }}</span>
      <span class="go" aria-hidden="true">↗</span>
    </a>
    <p v-if="!links.length" class="side-empty">{{ t('empty.links') }}</p>
  </section>
</template>

<style scoped>
.sites-panel { padding: 20px 20px 16px; border-bottom: 1px solid var(--line); }
.side-head { display: flex; align-items: baseline; justify-content: space-between; gap: 10px; margin-bottom: 11px; }
.side-head h2 { margin: 0; font-size: 12px; letter-spacing: .6px; color: var(--muted); font-weight: 600; }
.side-head span { font-size: 11px; color: var(--muted); }
.site-row { display: flex; align-items: center; gap: 10px; padding: 9px 10px; border-radius: 9px; text-decoration: none; color: inherit; }
.site-row:hover { background: var(--site-hover); }
.site-row .fav {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  flex: none;
  background: linear-gradient(135deg, var(--fav-1), var(--fav-2));
  border: 1px solid var(--fav-1);
  display: grid;
  place-items: center;
  font-size: 10px;
  color: var(--muted);
}
.site-row .fav img { width: 14px; height: 14px; display: block; }
.site-row .site-text { min-width: 0; }
.site-row .nm { display: block; font-size: 12.5px; }
.site-row .host { display: block; font-size: 10px; color: var(--muted); margin-top: 1px; }
.site-row .ms { margin-left: auto; font-size: 10.5px; color: var(--muted); font-variant-numeric: tabular-nums; }
.site-row .go { color: var(--muted); opacity: .45; font-size: 12px; }
.side-empty { margin: 6px 0 0; color: var(--muted); font-size: 12px; }

@media (max-width: 820px) {
  .sites-panel { padding: 14px 16px 12px; }
}
</style>
