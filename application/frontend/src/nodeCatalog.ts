import { API_URL, getToken } from './auth.ts'

export type NodeKind = 'action' | 'condition' | 'reaction'

export type NodeCatalogItem = {
  id: number
  name: string
  description: string | null
  service_id: number
  service: string
}

export type NodeCatalog = Record<NodeKind, NodeCatalogItem[]>

type NodeCatalogResponse = {
  actions?: NodeCatalogItem[]
  conditions?: NodeCatalogItem[]
  reactions?: NodeCatalogItem[]
  error?: string
}

export async function fetchNodeCatalog(): Promise<NodeCatalog> {
  const token = getToken()

  let response: Response
  try {
    response = await fetch(`${API_URL}/node-catalog`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
  } catch {
    throw new Error('Unable to reach the server')
  }

  const data = (await response.json().catch(() => null)) as NodeCatalogResponse | null
  if (!response.ok || !data) {
    throw new Error(data?.error ?? 'Unable to load the node catalog')
  }

  return {
    action: data.actions ?? [],
    condition: data.conditions ?? [],
    reaction: data.reactions ?? [],
  }
}

export function groupByService(items: NodeCatalogItem[]): Array<[string, NodeCatalogItem[]]> {
  const groups = new Map<string, NodeCatalogItem[]>()
  for (const item of items) {
    const group = groups.get(item.service)
    if (group) group.push(item)
    else groups.set(item.service, [item])
  }
  return [...groups.entries()]
}
