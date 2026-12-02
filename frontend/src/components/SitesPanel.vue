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
