// 应用状态与动作：一个响应式的 store，组件只负责渲染。
import { computed, reactive, watchEffect } from 'vue'
import * as api from './api'
import { ApiError, errorMessage } from './api'
import { lang, setLang, t, type I18nKey, type Lang } from './i18n'
import type { Attachment, Link, Message, MessageInput, MessagesFrame, Service, Snapshot } from './types'
import { tickNow } from './utils/time'

/** 轮询状态：live 正常、connecting 首次请求、off 最近一次失败。 */
type StreamState = 'live' | 'waiting' | 'connecting' | 'off'
type Theme = 'light' | 'dark'
type NoticeTone = 'ok' | 'bad'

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
  snapshot: null as Snapshot | null,
  messages: [] as Message[],
  stream: 'connecting' as StreamState,
  lastFrameAt: 0,
  streamInterval: 0,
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

export const services = computed<Service[]>(() => state.snapshot?.services || [])
export const links = computed<Link[]>(() => state.snapshot?.links || [])

// ---------------------------------------------------------------- 状态提示

let noticeTimer: number | null = null

/** 页脚没有提示时不占地方。 */
export const footerVisible = computed(() => Boolean(state.notice))

export function showNotice(message: string, tone: NoticeTone = 'ok'): void {
  state.notice = { message, tone }
  if (noticeTimer !== null) clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => {
    state.notice = null
    noticeTimer = null
  }, 6000)
}

// ---------------------------------------------------------------- 主题 / 语言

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

/** 轮询拿到的公告列表：每次拉全量，界面照着渲染。 */
export function applyMessages(frame: MessagesFrame): void {
  state.messages = frame && Array.isArray(frame.messages) ? frame.messages : []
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
  connect()
  watchEffect(() => {
    document.title = title.value
  })

  // 「刚刚 / N 分钟前」自己会变老
  window.setInterval(tickNow, 30000)

  window.addEventListener('keydown', (event) => {
    if (event.metaKey || event.ctrlKey || event.altKey) return
    if (event.key === 'R') void reloadConfig()
  })
}
