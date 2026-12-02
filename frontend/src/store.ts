// 应用状态与动作：一个响应式的 store，组件只负责渲染。
// 旧实现（static/app.js）里的行为在这里逐条对应，函数名尽量保持一致。
import { computed, reactive, watchEffect } from 'vue'
import * as api from './api'
import { ApiError, errorMessage } from './api'
import { lang, setLang, t, type I18nKey, type Lang } from './i18n'
import type { Attachment, Link, Message, MessageInput, MessagesFrame, Service, Snapshot, Summary } from './types'
import { formatDuration } from './utils/format'
import { formatTime, shortStamp, tickNow } from './utils/time'

// 读到哪儿的记号：所有消息里最近一次活动的 Unix 毫秒
const MESSAGES_READ_KEY = 'scope-status-messages-read'

export type TabId = 'services' | 'links' | 'messages'
/** 轮询状态：live 正常、connecting 首次请求、off 最近一次失败。 */
export type StreamState = 'live' | 'waiting' | 'connecting' | 'off'
export type Theme = 'light' | 'dark'
type NoticeTone = 'ok' | 'bad'

export interface TabDef {
  id: TabId
  labelKey: I18nKey
}

export const TABS: TabDef[] = [
  { id: 'services', labelKey: 'tabs.services' },
  { id: 'links', labelKey: 'tabs.links' },
  { id: 'messages', labelKey: 'tabs.messages' },
]

const ZERO_SUMMARY: Summary = { total: 0, online: 0, offline: 0 }

interface ComposeState {
  open: boolean
  mode: 'create' | 'edit'
  target: Message | null
  title: string
  text: string
  draftFiles: Attachment[]
  uploading: number
  error: string
}

export const state = reactive({
  lang,
  theme: 'light' as Theme,
  tab: 'services' as TabId,
  menuOpen: false,
  snapshot: null as Snapshot | null,
  messages: [] as Message[],
  // 消息那屏最近一次活动的时刻（服务端给的 summary.latestAt），以及没读过的条数
  messagesLatestAt: 0,
  unread: 0,
  collapsed: new Set<string>(),
  expanded: new Set<string>(),
  stream: 'connecting' as StreamState,
  lastFrameAt: 0,
  streamInterval: 0,
  error: null as string | null,
  notice: null as { message: string; tone: NoticeTone } | null,
  refreshing: false,
  reloading: false,
  submitting: false,
  compose: {
    open: false,
    mode: 'create',
    target: null,
    title: '',
    text: '',
    draftFiles: [],
    uploading: 0,
    error: '',
  } as ComposeState,
})

// ---------------------------------------------------------------- 派生值

export const title = computed(() => state.snapshot?.title || t('app.title'))

export const activeSummary = computed<Summary>(() => {
  const payload = state.snapshot
  if (!payload) return ZERO_SUMMARY
  if (state.tab === 'links') return payload.linksSummary || ZERO_SUMMARY
  return payload.servicesSummary || ZERO_SUMMARY
})

export const durationText = computed(() => formatDuration(state.snapshot?.durationMs))

export const messageSummary = computed(() => {
  return {
    total: state.messages.length,
    // 列表是按时间倒序的，第一条就是最近一条
    latest: state.messages.length ? shortStamp(state.messages[0].createdAt) : '–',
  }
})

export const subtitle = computed(() => {
  if (state.tab === 'messages') {
    const count = state.messages.length
    return count ? t('topbar.subtitle.messages', { count }) : t('topbar.subtitle.messagesEmpty')
  }
  const payload = state.snapshot
  if (!payload) return t('topbar.connecting')
  if (state.tab === 'links') {
    const count = (payload.links || []).length
    return count ? t('topbar.subtitle.links', { count }) : t('topbar.subtitle.linksEmpty')
  }
  const count = (payload.services || []).length
  const groups = (payload.servicesGroups || []).length
  return count ? t('topbar.subtitle.services', { count, groups }) : t('topbar.subtitle.servicesEmpty')
})

const STREAM_TEXT: Record<StreamState, I18nKey> = {
  live: 'stream.live',
  waiting: 'stream.waiting',
  connecting: 'stream.connecting',
  off: 'stream.off',
}

const STREAM_CLASS: Record<StreamState, string> = {
  live: 'stream-live',
  waiting: 'stream-wait',
  connecting: 'stream-wait',
  off: 'stream-off',
}

export const streamText = computed(() => t(STREAM_TEXT[state.stream]))
export const streamClass = computed(() => `stream ${STREAM_CLASS[state.stream]}`)
export const streamTitle = computed(() => (state.streamInterval > 0 ? t('stream.interval', { seconds: state.streamInterval }) : ''))

export const updatedText = computed(() =>
  state.lastFrameAt ? t('topbar.updated', { time: formatTime(new Date(state.lastFrameAt)) }) : t('topbar.notUpdated'),
)

export const services = computed<Service[]>(() => state.snapshot?.services || [])
export const servicesGroups = computed(() => state.snapshot?.servicesGroups || [])
export const links = computed<Link[]>(() => state.snapshot?.links || [])

function onlineCount<T extends { online: boolean }>(entries: T[]): number {
  return entries.filter((entry) => entry.online).length
}

/** tab 角落的小计数：0/0 时不显示。 */
export const servicesTabCount = computed(() => (services.value.length ? `${onlineCount(services.value)}/${services.value.length}` : ''))
export const linksTabCount = computed(() => (links.value.length ? `${onlineCount(links.value)}/${links.value.length}` : ''))
export const linksGroupCount = computed(() =>
  links.value.length ? t('group.online', { online: onlineCount(links.value), total: links.value.length }) : '',
)

/** 还没收到过任何快照——和「配置里确实没有条目」是两回事，空状态文案要分开说。 */
export const snapshotMissing = computed(() => state.snapshot === null)

// ---------------------------------------------------------------- 状态提示

let noticeTimer: number | null = null

/** 页脚没有错误也没有提示时不占地方。 */
export const footerVisible = computed(() => Boolean(state.error) || Boolean(state.notice))

export function setError(message: string | null): void {
  state.error = message ? t('error.prefix', { message }) : null
}

export function showNotice(message: string, tone: NoticeTone = 'ok'): void {
  state.notice = { message, tone }
  if (noticeTimer !== null) clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => {
    state.notice = null
    noticeTimer = null
  }, 6000)
}

// ---------------------------------------------------------------- 主题 / 语言 / tab

export function applyTheme(theme: Theme): void {
  state.theme = theme
  document.documentElement.dataset.theme = theme
  try {
    localStorage.setItem('scope-status-theme', theme)
  } catch {
    /* 存不下也照常切 */
  }
}

export function toggleTheme(): void {
  applyTheme(state.theme === 'light' ? 'dark' : 'light')
}

export function toggleLang(): void {
  const next: Lang = state.lang === 'zh' ? 'en' : 'zh'
  setLang(next, true)
}

export function switchTab(tabId: string): void {
  state.tab = TABS.some((tab) => tab.id === tabId) ? (tabId as TabId) : 'services'
  if (location.hash.slice(1) !== state.tab) {
    history.replaceState(null, '', state.tab === 'services' ? location.pathname : `#${state.tab}`)
  }
  // 切到消息就算读过了；切走就算一次未读
  void refreshUnread()
}

export function toggleMenu(): void {
  state.menuOpen = !state.menuOpen
}

export function closeMenu(): void {
  state.menuOpen = false
}

// ---------------------------------------------------------------- 轮询

/** 轮询周期：状态与公告一起拉，5 秒一次。 */
const POLL_MS = 5000

let polling = false
let inFlight = false

function applyPayload(payload: Snapshot): void {
  state.snapshot = payload
  state.stream = 'live'
}

/** 立即拉一次状态和公告；轮询与「发送成功后刷新」共用。 */
async function pollOnce(): Promise<void> {
  if (inFlight || document.hidden) return
  inFlight = true
  try {
    const [snapshot, frame] = await Promise.all([api.fetchStatus(), api.listMessages()])
    state.lastFrameAt = Date.now()
    if (snapshot) applyPayload(snapshot)
    applyMessages(frame)
    state.stream = 'live'
  } catch {
    // 网络抖动或服务端 5xx：状态灯变灰，下一次周期自动重试，不弹错误打扰人
    state.stream = 'off'
  } finally {
    inFlight = false
  }
}

/** 启动轮询：先立即拉一次，之后每 5 秒一次；页面切到后台时暂停。 */
export function connect(): void {
  if (polling) return
  polling = true
  state.stream = 'connecting'
  state.streamInterval = POLL_MS / 1000
  void pollOnce()
  window.setInterval(() => {
    void pollOnce()
  }, POLL_MS)
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) void pollOnce()
  })
}

/** 发送/编辑成功后立即刷新，不必等下一个 5 秒周期。 */
export function refreshNow(): void {
  void pollOnce()
}

// ---------------------------------------------------------------- 消息

/** 轮询拿到的消息列表：每次拉全量，概览跟着刷新。 */
export function applyMessages(frame: MessagesFrame): void {
  state.messages = frame && Array.isArray(frame.messages) ? frame.messages : []
  state.messagesLatestAt = frame?.summary?.latestAt ?? 0
  // 列表一变未读就可能变：重算一次
  void refreshUnread()
}

/** 上次读到哪儿：所有消息里最近一次活动的 Unix 毫秒；没读过就是 0。 */
export function lastReadAt(): number {
  try {
    const saved = Number.parseInt(localStorage.getItem(MESSAGES_READ_KEY) ?? '', 10)
    return Number.isFinite(saved) && saved > 0 ? saved : 0
  } catch {
    return 0
  }
}

/** 打开消息时把「读到这儿」记下来。存不下就只清当前显示，下次还会提示未读。 */
function markMessagesRead(): void {
  state.unread = 0
  if (state.messagesLatestAt <= lastReadAt()) return
  try {
    localStorage.setItem(MESSAGES_READ_KEY, String(state.messagesLatestAt))
  } catch {
    /* 隐私窗口存不下：不提示未读，但也别把它当成读过 */
  }
}

/**
 * 未读数由服务端算（`?since=`）：判定规则只写在 app.PayloadSince 一处，前端不重复实现。
 * 人正看着消息那屏就当作已读；切走之后再问一次服务端。
 */
export async function refreshUnread(): Promise<void> {
  if (messagesTabActive()) {
    markMessagesRead()
    return
  }
  if (state.messagesLatestAt <= lastReadAt()) {
    state.unread = 0
    return
  }
  const asked = state.messagesLatestAt
  try {
    const frame = await api.listMessagesSince(lastReadAt())
    // 等回来的路上可能已经切到消息页（那就算读过）或者又来了新消息：别用旧答案覆盖
    if (messagesTabActive() || state.messagesLatestAt !== asked) return
    state.unread = frame.summary?.total ?? 0
  } catch {
    // 数不出来就不在 tab 上显示未读，别拿错误打扰人
    state.unread = 0
  }
}

function messagesTabActive(): boolean {
  // 星图界面里消息始终在右栏可见，不存在「切到消息页才算读过」这回事。
  return true
}

export async function deleteMessage(id: string): Promise<void> {
  try {
    const result = await api.deleteMessage(id)
    state.messages = state.messages.filter((message) => message.id !== id)
    showNotice(result.removedFiles?.length ? t('notice.deleteOkFiles', { count: result.removedFiles.length }) : t('notice.deleteOk'), 'ok')
  } catch (error) {
    showNotice(t('notice.deleteFailed', { message: errorMessage(error) }), 'bad')
  }
}

// ---------------------------------------------------------------- 发消息表单

export function openCompose(options: { mode?: 'create' | 'edit'; message?: Message } = {}): void {
  const compose = state.compose
  const isEdit = options.mode === 'edit' && Boolean(options.message)
  compose.mode = isEdit ? 'edit' : 'create'
  compose.target = isEdit ? options.message! : null
  compose.draftFiles = isEdit ? [...(options.message!.attachments || [])] : []
  compose.title = isEdit ? options.message!.title || '' : ''
  compose.text = isEdit ? options.message!.text || '' : ''
  compose.uploading = 0
  compose.error = ''
  compose.open = true
}

export function closeCompose(): void {
  const compose = state.compose
  compose.open = false
  compose.mode = 'create'
  compose.target = null
  compose.draftFiles = []
  compose.uploading = 0
  compose.title = ''
  compose.text = ''
  compose.error = ''
}

export function toggleCompose(): void {
  if (state.compose.open) closeCompose()
  else openCompose()
}

export function removeDraftFile(index: number): void {
  state.compose.draftFiles.splice(index, 1)
}

export async function uploadFiles(files: File[]): Promise<void> {
  const compose = state.compose
  for (const file of files) {
    compose.uploading += 1
    try {
      const saved = await api.uploadFile(file)
      if (!compose.draftFiles.some((item) => item.sha256 === saved.sha256)) compose.draftFiles.push(saved)
      compose.error = ''
    } catch (error) {
      compose.error = t('messages.compose.uploadFailed', { name: file.name, message: errorMessage(error) })
    } finally {
      compose.uploading -= 1
    }
  }
}

export async function submitCompose(): Promise<boolean> {
  const compose = state.compose
  if (compose.uploading > 0) {
    compose.error = t('messages.compose.uploadingWait')
    return false
  }
  const isEdit = compose.mode === 'edit' && Boolean(compose.target)
  const body: MessageInput = {
    title: compose.title.trim(),
    text: compose.text,
    attachments: compose.draftFiles.map(({ sha256, name }) => ({ sha256, name })),
  }

  state.submitting = true
  try {
    if (isEdit) await api.updateMessage(compose.target!.id, body)
    else await api.createMessage(body)
    closeCompose()
    showNotice(isEdit ? t('messages.compose.saved') : t('messages.compose.sent'), 'ok')
    refreshNow()
    return true
  } catch (error) {
    compose.error = t(isEdit ? 'messages.compose.saveFailed' : 'messages.compose.sendFailed', { message: errorMessage(error) })
    return false
  } finally {
    state.submitting = false
  }
}

// ---------------------------------------------------------------- 手动刷新 / 重载

/** 刷新按钮：强制探一次（GET /api/status?force=1）。 */
export async function refreshStatus(): Promise<void> {
  if (state.refreshing) return
  state.refreshing = true
  try {
    const payload = await api.fetchStatus(true)
    if (!payload) {
      showNotice(t('notice.noSnapshot'), 'bad')
      return
    }
    state.lastFrameAt = Date.now()
    applyPayload(payload)
    showNotice(t('notice.refreshed'), 'ok')
  } catch (error) {
    showNotice(t('notice.refreshFailed', { message: errorMessage(error) }), 'bad')
  } finally {
    state.refreshing = false
  }
}

/** 重载配置：重读 source.yaml；配置写坏时服务端回 500 纯文本，原文照显。 */
export async function reloadConfig(): Promise<void> {
  state.reloading = true
  try {
    const payload = await api.reload()
    state.lastFrameAt = Date.now()
    if (payload.snapshot) applyPayload(payload.snapshot)
    showNotice(t('notice.reloadOk', { message: payload.message ?? '', count: payload.reloadCount ?? 0 }), 'ok')
  } catch (error) {
    const body = error instanceof ApiError ? error.body || error.message : errorMessage(error)
    console.error('重载失败', body) // 完整报错（含行号）留在控制台
    showNotice(t('notice.reloadFailed', { message: body }), 'bad')
  } finally {
    state.reloading = false
  }
}

// ---------------------------------------------------------------- 启动

let inited = false

export function initApp(): void {
  if (inited) return
  inited = true

  setLang(state.lang)
  applyTheme(document.documentElement.dataset.theme === 'light' ? 'light' : 'dark')
  switchTab(location.hash.slice(1) || 'services')
  connect()
  watchEffect(() => {
    document.title = title.value
  })

  // 「刚刚 / N 分钟前」自己会变老
  window.setInterval(tickNow, 30000)

  document.addEventListener('click', (event) => {
    if (!state.menuOpen) return
    const target = event.target as HTMLElement | null
    if (!target || !target.closest('#actions')) closeMenu()
  })
  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') closeMenu()
  })
  window.addEventListener('keydown', (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return
    if (event.key === 'R') void reloadConfig()
  })
}
