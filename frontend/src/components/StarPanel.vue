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

<style scoped>
.star-panel { position: relative; min-height: 0; display: flex; flex-direction: column; }
.star-canvas { position: relative; flex: 1; min-height: 0; overflow: hidden; }
.star-wires { position: absolute; inset: 0; width: 100%; height: 100%; color: var(--muted); }
.star-wires line { stroke: currentColor; stroke-opacity: .18; stroke-width: 1; vector-effect: non-scaling-stroke; }
.star-orbit { position: absolute; left: 46%; top: 50%; border: 1px solid var(--orbit); border-radius: 50%; pointer-events: none; }
.star-orbit.o1 { width: 46%; height: 58%; transform: translate(-50%, -50%) rotate(-9deg); }
.star-orbit.o2 { width: 70%; height: 84%; transform: translate(-50%, -50%) rotate(-9deg); border-style: dashed; opacity: .5; }
.star-orbit.o3 { width: 26%; height: 32%; transform: translate(-50%, -50%) rotate(-9deg); border-color: color-mix(in srgb, var(--up) 28%, transparent); }
.star-core { position: absolute; left: 46%; top: 50%; transform: translate(-50%, -50%); text-align: center; pointer-events: none; z-index: 2; }
.star-core b { display: block; font-size: 44px; font-weight: 500; line-height: 1; font-variant-numeric: tabular-nums; }
.star-core b i { font-style: normal; color: var(--muted); font-size: 21px; }
.star-core span { display: block; margin-top: 8px; color: var(--muted); font-size: 10.5px; letter-spacing: 2.4px; text-transform: uppercase; }

.star-node {
  position: absolute;
  transform: translate(-50%, -50%);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: 0;
  background: none;
  cursor: pointer;
  z-index: 3;
}
.star-node .ball {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--up);
  box-shadow: 0 0 0 5px color-mix(in srgb, var(--up) 16%, transparent), 0 0 20px var(--glow-up);
  transition: transform .18s ease, box-shadow .18s ease;
}
.star-node:hover .ball,
.star-node.on .ball { transform: scale(1.4); }
.star-node.down .ball { background: var(--down); box-shadow: 0 0 0 5px color-mix(in srgb, var(--down) 16%, transparent), 0 0 22px var(--glow-down); }
.star-node .nm { font-size: 12px; white-space: nowrap; color: var(--text); }
.star-node .ms { font-size: 10.5px; color: var(--muted); font-variant-numeric: tabular-nums; }
.star-node.down .nm { color: var(--down); }

.star-detail {
  position: absolute;
  z-index: 5;
  width: 248px;
  padding: 14px 15px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  background: var(--panel);
  animation: star-detail-in .14s ease-out;
}
@keyframes star-detail-in { from { opacity: 0; transform: translateY(4px) scale(.98); } }
.star-detail::before {
  content: "";
  position: absolute;
  width: 9px;
  height: 9px;
  background: var(--panel);
  border: 1px solid var(--line-strong);
  transform: rotate(45deg);
}
.star-detail[data-side="right"]::before { left: -6px; top: var(--arrow-y); margin-top: -5px; border-right: 0; border-top: 0; }
.star-detail[data-side="left"]::before { right: -6px; top: var(--arrow-y); margin-top: -5px; border-left: 0; border-bottom: 0; }
.star-detail[data-side="bottom"]::before { top: -6px; left: var(--arrow-x); margin-left: -5px; border-right: 0; border-bottom: 0; }
.star-detail[data-side="top"]::before { bottom: -6px; left: var(--arrow-x); margin-left: -5px; border-left: 0; border-top: 0; }
.star-detail h3 { margin: 0 0 3px; font-size: 13.5px; }
.star-detail .addr { font-size: 11px; color: var(--muted); word-break: break-all; }
.star-detail .kv { display: flex; justify-content: space-between; margin-top: 9px; font-size: 12px; }
.star-detail .kv span { color: var(--muted); }
.star-detail .kv .is-up { color: var(--up); }
.star-detail .kv .is-down { color: var(--down); }
.star-detail .row2 { display: flex; gap: 7px; margin-top: 12px; }
.star-detail .row2 .btn-copy,
.star-detail .row2 .detail-close {
  flex: 1;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--line);
  border-radius: 7px;
  background: var(--panel-2);
  color: var(--muted);
  font-size: 11.5px;
  cursor: pointer;
}
.star-detail .row2 .btn-copy { background: var(--star-accent); border-color: var(--star-accent); color: var(--star-ink); font-weight: 600; }
.star-detail .row2 .detail-close:hover { color: var(--text); border-color: var(--line-strong); }
.star-detail .row2 .no-copy {
  flex: 1;
  display: grid;
  place-items: center;
  height: 28px;
  border-radius: 7px;
  background: var(--panel-2);
  color: var(--muted);
  font-size: 11.5px;
}

/* 窄屏服务清单 */
.svc-list { display: none; list-style: none; margin: 0; padding: 0; }
.svc-item { border-bottom: 1px solid var(--line); }
.svc-row { display: flex; align-items: center; gap: 10px; width: 100%; padding: 12px 4px; border: 0; background: none; text-align: left; cursor: pointer; }
.svc-row .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--up); flex: none; }
.svc-row .nm { font-size: 13px; font-weight: 600; }
.svc-row .addr { margin-left: auto; font-size: 10.5px; color: var(--muted); max-width: 46%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.svc-row .ms { width: 56px; text-align: right; font-size: 10.5px; color: var(--muted); font-variant-numeric: tabular-nums; }
.svc-item.down .dot { background: var(--down); }
.svc-more { padding: 2px 4px 14px; }
.svc-more .kv { display: flex; justify-content: space-between; font-size: 12px; margin-top: 6px; }
.svc-more .kv span { color: var(--muted); }
.svc-more .kv .is-up { color: var(--up); }
.svc-more .kv .is-down { color: var(--down); }
.svc-more .row2 { display: flex; gap: 8px; margin-top: 10px; }
.svc-more .row2 .btn-copy {
  height: 28px;
  padding: 0 12px;
  border-radius: 7px;
  border: 1px solid var(--accent);
  background: var(--accent);
  color: #fff;
  font-size: 11.5px;
}
.svc-more .row2 .no-copy { color: var(--muted); font-size: 11.5px; }

@media (max-width: 820px) {
  .star-canvas { display: none; }
  .svc-list { display: block; padding: 8px 16px 4px; }
}
</style>
