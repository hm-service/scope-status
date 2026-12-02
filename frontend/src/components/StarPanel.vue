<script setup lang="ts">
import { computed, nextTick, reactive, ref } from 'vue'
import { t } from '../i18n'
import { services } from '../store'
import type { Service } from '../types'
import CopyButton from './CopyButton.vue'

/** 服务均匀分布在核心周围的椭圆轨道上；超过 6 个时把轨道放大一点。 */
const spread = computed(() => {
  const list = services.value
  const n = list.length
  const wide = n > 6
  const rx = wide ? 40 : 32
  const ry = wide ? 42 : 36
  return list.map((service, index) => {
    const angle = -Math.PI / 2 + (index * 2 * Math.PI) / Math.max(n, 1)
    return { service, x: 46 + rx * Math.cos(angle), y: 50 + ry * Math.sin(angle) }
  })
})

const onlineCount = computed(() => services.value.filter((service) => service.online).length)

function ms(service: Service): string {
  return service.latencyMs != null ? `${Math.round(service.latencyMs)} ms` : '—'
}

const canvasRef = ref<HTMLDivElement | null>(null)
const cardRef = ref<HTMLElement | null>(null)
const selected = ref<Service | null>(null)
const pos = reactive({
  left: 0,
  top: 0,
  arrowY: 0,
  arrowX: 0,
  side: 'right' as 'right' | 'left' | 'top' | 'bottom',
})

const cardStyle = computed<Record<string, string>>(() => ({
  left: `${pos.left}px`,
  top: `${pos.top}px`,
  '--arrow-y': `${pos.arrowY}px`,
  '--arrow-x': `${pos.arrowX}px`,
}))

let anchorEl: HTMLElement | null = null
let hideTimer: number | null = null
let pinned = false

function cancelHide(): void {
  if (hideTimer !== null) {
    window.clearTimeout(hideTimer)
    hideTimer = null
  }
}

function enter(service: Service, event: MouseEvent): void {
  cancelHide()
  pinned = false
  anchorEl = event.currentTarget as HTMLElement
  selected.value = service
  void nextTick(placeCard)
}

function pin(service: Service, event: MouseEvent): void {
  if (selected.value?.name === service.name && pinned) {
    pinned = false
    selected.value = null
    return
  }
  cancelHide()
  pinned = true
  anchorEl = event.currentTarget as HTMLElement
  selected.value = service
  void nextTick(placeCard)
}

function scheduleHide(): void {
  cancelHide()
  hideTimer = window.setTimeout(() => {
    if (pinned) return
    selected.value = null
  }, 220)
}

function placeCard(): void {
  const card = cardRef.value
  const canvas = canvasRef.value
  if (!card || !canvas || !anchorEl) return
  if (!canvas.offsetWidth) return
  const area = canvas.getBoundingClientRect()
  const rect = anchorEl.getBoundingClientRect()
  const cardW = card.offsetWidth
  const cardH = card.offsetHeight
  const gap = 18
  const pad = 12
  const cx = rect.left - area.left + rect.width / 2
  const cy = rect.top - area.top + rect.height / 2
  const boxes = [...canvas.querySelectorAll<HTMLElement>('.star-node')].map((el) => {
    const r = el.getBoundingClientRect()
    return { left: r.left - area.left, top: r.top - area.top, right: r.right - area.left, bottom: r.bottom - area.top }
  })
  const candidates = [
    { side: 'right' as const, left: cx + rect.width / 2 + gap, top: cy - cardH / 2 },
    { side: 'left' as const, left: cx - rect.width / 2 - gap - cardW, top: cy - cardH / 2 },
    { side: 'bottom' as const, left: cx - cardW / 2, top: cy + rect.height / 2 + gap },
    { side: 'top' as const, left: cx - cardW / 2, top: cy - rect.height / 2 - gap - cardH },
  ]
  let best: { side: typeof pos.side; left: number; top: number } | null = null
  for (const candidate of candidates) {
    const left = Math.max(pad, Math.min(candidate.left, area.width - cardW - pad))
    const top = Math.max(pad, Math.min(candidate.top, area.height - cardH - pad))
    const box = { left, top, right: left + cardW, bottom: top + cardH }
    const clash = boxes.some((b) => !(box.right < b.left || box.left > b.right || box.bottom < b.top || box.top > b.bottom))
    if (!clash) {
      best = { side: candidate.side, left, top }
      break
    }
    if (!best) best = { side: candidate.side, left, top }
  }
  if (!best) return
  pos.left = best.left
  pos.top = best.top
  pos.side = best.side
  pos.arrowY = Math.max(12, Math.min(cy - best.top, cardH - 12))
  pos.arrowX = Math.max(14, Math.min(cx - best.left, cardW - 14))
}

/** 窄屏时星图隐藏，点清单行在原位展开详情。 */
function toggleMobile(service: Service): void {
  if (selected.value?.name === service.name) {
    selected.value = null
    return
  }
  pinned = true
  anchorEl = null
  selected.value = service
}
</script>

<template>
  <section class="star-panel">
    <div ref="canvasRef" class="star-canvas">
      <svg class="star-wires" viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
        <line v-for="p in spread" :key="`wire-${p.service.name}`" :x1="46" :y1="50" :x2="p.x" :y2="p.y" />
      </svg>
      <div class="star-orbit o1"></div>
      <div class="star-orbit o2"></div>
      <div class="star-orbit o3"></div>
      <div class="star-core">
        <b>{{ onlineCount }}<i>/{{ services.length }}</i></b>
        <span>{{ t('tabs.services') }}</span>
      </div>
      <button
        v-for="p in spread"
        :key="p.service.name"
        type="button"
        class="star-node"
        :class="{ down: !p.service.online, on: selected?.name === p.service.name }"
        :style="{ left: p.x + '%', top: p.y + '%' }"
        @mouseenter="enter(p.service, $event)"
        @mouseleave="scheduleHide"
        @click="pin(p.service, $event)"
      >
        <span class="ball"></span>
        <span class="nm">{{ p.service.name }}</span>
        <span class="ms">{{ p.service.online ? ms(p.service) : t('status.offline') }}</span>
      </button>

      <aside
        v-if="selected"
        ref="cardRef"
        class="star-detail"
        :data-side="pos.side"
        :style="cardStyle"
        @mouseenter="cancelHide"
        @mouseleave="scheduleHide"
      >
        <h3>{{ selected.name }}</h3>
        <div class="addr">{{ selected.address }}</div>
        <div class="kv">
          <span>{{ t('columns.status') }}</span>
          <b :class="selected.online ? 'is-up' : 'is-down'">{{ selected.online ? t('status.online') : t('status.offline') }}</b>
        </div>
        <div class="kv"><span>{{ t('columns.latency') }}</span><b>{{ ms(selected) }}</b></div>
        <div class="kv"><span>{{ t('star.protocol') }}</span><b>{{ selected.protocol.toUpperCase() }}</b></div>
        <div class="row2">
          <CopyButton v-if="selected.fastCopy" :text="selected.fastCopy" :title="t('star.copyLink')" />
          <span v-else class="no-copy">{{ t('star.noCopy') }}</span>
          <button type="button" class="detail-close" @click="selected = null">{{ t('star.close') }}</button>
        </div>
      </aside>
    </div>

    <ul class="svc-list">
      <li v-for="service in services" :key="service.name" class="svc-item" :class="{ down: !service.online }">
        <button type="button" class="svc-row" @click="toggleMobile(service)">
          <i class="dot"></i>
          <span class="nm">{{ service.name }}</span>
          <span class="addr">{{ service.address }}</span>
          <span class="ms">{{ service.online ? ms(service) : t('status.offline') }}</span>
        </button>
        <div v-if="selected?.name === service.name" class="svc-more">
          <div class="kv">
            <span>{{ t('columns.status') }}</span>
            <b :class="service.online ? 'is-up' : 'is-down'">{{ service.online ? t('status.online') : t('status.offline') }}</b>
          </div>
          <div class="kv"><span>{{ t('columns.latency') }}</span><b>{{ ms(service) }}</b></div>
          <div class="kv"><span>{{ t('star.protocol') }}</span><b>{{ service.protocol.toUpperCase() }}</b></div>
          <div class="row2">
            <CopyButton v-if="service.fastCopy" :text="service.fastCopy" :title="t('star.copyLink')" />
            <span v-else class="no-copy">{{ t('star.noCopy') }}</span>
          </div>
        </div>
      </li>
    </ul>
  </section>
</template>
