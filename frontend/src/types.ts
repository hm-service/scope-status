// 后端接口的数据形状，字段名以 DESIGN.md 为准。

type PropertyValue = string | number | boolean | null
type PropertyMap = Record<string, PropertyValue>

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

export interface Snapshot {
  title?: string
  generatedAt?: string
  reloadable?: boolean
  reloadCount?: number
  services?: Service[]
  links?: Link[]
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
