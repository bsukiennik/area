export type NodeKind = 'action' | 'condition' | 'reaction'

export type CatalogService = {
  name: string
  items: string[]
}

export type CatalogCategory = {
  name: string
  services: CatalogService[]
}

export const workflowCatalog: Record<NodeKind, CatalogCategory[]> = {
  action: [
    {
      name: 'Services',
      services: [
        { name: 'GitHub', items: ['On push', 'On pull request', 'On new issue'] },
        { name: 'Service2', items: ['Action A', 'Action B'] },
      ],
    }
  ],
  condition: [
    {
      name: 'Services',
      services: [
        { name: 'GitHub', items: ['Branch is main', 'Label is bug', 'Issue is open'] },
        { name: 'Service2', items: ['Condition A', 'Condition B'] },
      ],
    }
  ],
  reaction: [
    {
      name: 'Services',
      services: [
        { name: 'GitHub', items: ['Create issue', 'Add comment', 'Close issue'] },
        { name: 'Service2', items: ['Reaction A', 'Reaction B'] },
      ],
    }
  ],
}
