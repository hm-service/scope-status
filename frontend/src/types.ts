// 后端接口的数据形状，字段名以 DESIGN.md 为准。

export type PropertyValue = string | number | boolean | null
export type PropertyMap = Record<string, PropertyValue>

export interface Summary {
  total: number
  online: number
  offline: number
}

export interface Service {
  name: string
  host?: string
  port?: number
  address: string
  protocol: string
  fastCopy?: string | null
  category?: string
  properties?: PropertyMap
  online: boolean
  latencyMs: number | null
  detail?: string | null
  method?: string
  status?: string
}

export interface Link {
  name: string
  url: string
  probeUrl?: string
  expectStatus?: number
  properties?: PropertyMap
  online: boolean
  latencyMs: number | null
  detail?: string | null
  status?: string
  faviconUrl?: string | null
}

export interface ServiceGroup {
  id: string
  label?: string
  order?: number
  total: number
  online: number
  services?: Service[]
}

export interface Snapshot {
  title?: string
  generatedAt?: string
  durationMs?: number | null
  reloadable?: boolean
  reloadCount?: number
  streamInterval?: number
  reused?: boolean
  services?: Service[]
  servicesGroups?: ServiceGroup[]
  servicesSummary?: Summary
  links?: Link[]
  linksSummary?: Summary
}

export interface Attachment {
  sha256: string
  name: string
  size: number
  url?: string
}

export interface Message {
  id: string
  createdAt: number
  title?: string | null
  text?: string | null
  updatedAt?: number | null
  attachments?: Attachment[]
}

export interface MessagesFrame {
  messages: Message[]
  summary?: {
    total: number
    /** 所有消息里最近一次活动（编辑也算）的 Unix 毫秒；前端拿它记「读到这儿」。 */
    latestAt?: number
  }
}

export interface MessageInput {
  title?: string
  text?: string
  attachments?: { sha256: string; name: string }[]
}

export interface DeleteResult {
  removedFiles?: string[]
}

export interface ReloadResult {
  message?: string
  reloadCount?: number
  snapshot?: Snapshot
}
