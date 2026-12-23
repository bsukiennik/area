import { useCallback, useEffect, useRef, useState } from 'react'
import {
  ReactFlow,
  Background,
  BackgroundVariant,
  Controls,
  Handle,
  MarkerType,
  Panel,
  Position,
  addEdge,
  type Connection,
  type Edge,
  type Node,
  type NodeProps,
  type OnConnect,
  type OnEdgesChange,
  type OnNodesChange,
  useReactFlow,
} from '@xyflow/react'
import '@xyflow/react/style.css'
import Header from '../components/header.tsx'
import { API_URL, getToken } from '../auth.ts'
import {
  fetchNodeCatalog,
  groupByService,
  type NodeCatalog,
  type NodeCatalogItem,
  type NodeKind,
} from '../nodeCatalog.ts'

type WorkflowNodeData = {
  label: string
  catalogId?: number
  keyword?: string
}

type WorkflowNode = Node<WorkflowNodeData, NodeKind>

const nodeKinds: NodeKind[] = ['action', 'condition', 'reaction']

const buttonLabels: Record<NodeKind, string> = {
  action: 'Actions',
  condition: 'Condition',
  reaction: 'Reactions',
}

function ActionNode({ data }: NodeProps<WorkflowNode>) {
  return (
    <div className="workflow-node">
      {data.label}
      <Handle type="source" position={Position.Right} id="out" />
    </div>
  )
}

function ConditionNode({ data, id }: NodeProps<WorkflowNode>) {
  const { updateNodeData } = useReactFlow<WorkflowNode>()
  const needsKeyword = data.label.includes('Contains keyword')

  return (
    <div className="workflow-node">
      <Handle type="target" position={Position.Left} id="in" />
      {data.label}
      {needsKeyword && (
        <input
          className="nodrag"
          value={data.keyword ?? ''}
          onChange={(event) => updateNodeData(id, { keyword: event.target.value })}
          placeholder="Keyword"
          aria-label="Condition keyword"
          maxLength={255}
        />
      )}
      <Handle type="source" position={Position.Right} id="out-1" style={{ top: '35%' }} />
      <Handle type="source" position={Position.Right} id="out-2" style={{ top: '65%' }} />
    </div>
  )
}

function ReactionNode({ data }: NodeProps<WorkflowNode>) {
  return (
    <div className="workflow-node">
      <Handle type="target" position={Position.Left} id="in" />
      {data.label}
    </div>
  )
}

const nodeTypes = {
  action: ActionNode,
  condition: ConditionNode,
  reaction: ReactionNode,
}

type AddNodeMenuProps = {
  kind: NodeKind
  open: boolean
  items: NodeCatalogItem[] | null
  error: string | null
  onToggle: () => void
  onSelect: (item: NodeCatalogItem) => void
}

function AddNodeMenu({ kind, open, items, error, onToggle, onSelect }: AddNodeMenuProps) {
  return (
    <div className="node-menu-wrapper">
      <button type="button" aria-expanded={open} onClick={onToggle}>
        {buttonLabels[kind]}
      </button>
      {open && (
        <div className="node-menu">
          {error ? (
            <div className="node-menu-message">{error}</div>
          ) : items === null ? (
            <div className="node-menu-message">Loading…</div>
          ) : items.length === 0 ? (
            <div className="node-menu-message">No {kind}s available</div>
          ) : (
            <div className="node-menu-category">
              <div className="node-menu-category-title">Services</div>
              {groupByService(items).map(([service, serviceItems]) => (
                <div className="node-menu-service" key={service}>
                  <div className="node-menu-service-title">{service}</div>
                  {serviceItems.map((item) => (
                    <button
                      type="button"
                      className="node-menu-item"
                      key={item.id}
                      title={item.description ?? undefined}
                      onClick={() => onSelect(item)}
                    >
                      {item.name}
                    </button>
                  ))}
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

function Editor() {
  const [name, setName] = useState('')
  const [nodes, setNodes] = useState<WorkflowNode[]>([])
  const [edges, setEdges] = useState<Edge[]>([])
  const [openMenu, setOpenMenu] = useState<NodeKind | null>(null)
  const [nodeCatalog, setNodeCatalog] = useState<NodeCatalog | null>(null)
  const [nodeCatalogError, setNodeCatalogError] = useState<string | null>(null)
  const [saving, setSaving] = useState(false)
  const [saveStatus, setSaveStatus] = useState<string | null>(null)
  const [saveError, setSaveError] = useState(false)
  const toolbarRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    let cancelled = false

    fetchNodeCatalog()
      .then((data) => {
        if (!cancelled) setNodeCatalog(data)
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setNodeCatalogError(error instanceof Error ? error.message : 'Unable to load the node catalog')
        }
      })

    return () => {
      cancelled = true
    }
  }, [])

  useEffect(() => {
    if (!openMenu) return

    const closeOnOutsideClick = (event: PointerEvent) => {
      if (!toolbarRef.current?.contains(event.target as globalThis.Node)) setOpenMenu(null)
    }
    const closeOnEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpenMenu(null)
    }

    document.addEventListener('pointerdown', closeOnOutsideClick)
    document.addEventListener('keydown', closeOnEscape)
    return () => {
      document.removeEventListener('pointerdown', closeOnOutsideClick)
      document.removeEventListener('keydown', closeOnEscape)
    }
  }, [openMenu])

  const onNodesChange: OnNodesChange<WorkflowNode> = useCallback((changes) => {
    setNodes((current) => changes.applyTo(current))
  }, [])

  const onEdgesChange: OnEdgesChange = useCallback((changes) => {
    setEdges((current) => changes.applyTo(current))
  }, [])

  const onConnect: OnConnect = useCallback((connection) => {
    setEdges((current) => addEdge(connection, current))
  }, [])

  // Each handle may be used by at most one edge, as in the React POC.
  const isValidConnection = useCallback(
    (connection: Connection | Edge) =>
      !edges.some(
        (edge) =>
          (edge.source === connection.source && edge.sourceHandle === connection.sourceHandle) ||
          (edge.target === connection.target && edge.targetHandle === connection.targetHandle),
      ),
    [edges],
  )

  function addNode(kind: NodeKind, item: NodeCatalogItem) {
    setNodes((current) => [
      ...current,
      {
        id: crypto.randomUUID(),
        position: { x: 0, y: 0 },
        type: kind,
        data: {
          label: `${item.service} · ${item.name}`,
          catalogId: item.id,
          ...(kind === 'condition' ? { keyword: '' } : {}),
        },
      },
    ])
    setOpenMenu(null)
  }

  function clearWorkflow() {
    setNodes([])
    setEdges([])
    setSaveStatus(null)
    setSaveError(false)
  }

  async function saveWorkflow() {
    const trimmedName = name.trim()
    if (!trimmedName) {
      setSaveStatus('Give the workflow a name first')
      setSaveError(true)
      return
    }
    if (trimmedName.length > 20) {
      setSaveStatus('The workflow name must be 20 characters or fewer')
      setSaveError(true)
      return
    }

    setSaving(true)
    setSaveStatus(null)
    setSaveError(false)

    try {
      const token = getToken()
      const response = await fetch(`${API_URL}/workflows`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
        body: JSON.stringify({
          name: trimmedName,
          nodes: nodes.map((node) => ({
            id: node.id,
            type: node.type ?? '',
            catalogId: node.data.catalogId,
            ...(node.type === 'condition' ? { keyword: node.data.keyword ?? '' } : {}),
          })),
          edges: edges.map((edge) => ({
            source: edge.source,
            target: edge.target,
            sourceHandle: edge.sourceHandle ?? null,
            targetHandle: edge.targetHandle ?? null,
          })),
        }),
      })

      const data = (await response.json().catch(() => null)) as
        | { id?: number; error?: string }
        | null
      if (!response.ok || data?.id === undefined) {
        throw new Error(data?.error ?? 'Unable to save the workflow')
      }
      setSaveStatus(`Workflow ${data.id} saved`)
      setSaveError(false)
    } catch (error) {
      setSaveStatus(error instanceof Error ? error.message : 'Unable to save the workflow')
      setSaveError(true)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="editor">
      <Header />
      <h1 className="editor-title">Workflow editor</h1>
      <div className="canvas-grille">
        <div className="canvas-toolbar" ref={toolbarRef}>
          {nodeKinds.map((kind) => (
            <AddNodeMenu
              key={kind}
              kind={kind}
              open={openMenu === kind}
              items={nodeCatalog?.[kind] ?? null}
              error={nodeCatalogError}
              onToggle={() => setOpenMenu((current) => (current === kind ? null : kind))}
              onSelect={(item) => addNode(kind, item)}
            />
          ))}
          <button type="button" onClick={clearWorkflow}>Clear</button>
        </div>
        <div className="canvas">
          <ReactFlow
            nodes={nodes}
            edges={edges}
            nodeTypes={nodeTypes}
            defaultEdgeOptions={{ markerEnd: { type: MarkerType.ArrowClosed } }}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            isValidConnection={isValidConnection}
            deleteKeyCode={['Backspace', 'Delete']}
            fitView={nodes.length > 0}
            fitViewOptions={{ maxZoom: 1 }}
          >
            <Background variant={BackgroundVariant.Dots} gap={20} size={1} color="#D5D9E0" />
            <Controls />
            <Panel position="bottom-center" className="canvas-footer nopan nowheel">
              <input
                type="text"
                placeholder="Workflow name"
                maxLength={20}
                value={name}
                onChange={(event) => setName(event.target.value)}
              />
              <div className="canvas-footer-actions">
                <button type="button" onClick={saveWorkflow} disabled={saving}>
                  {saving ? 'Saving…' : 'Save'}
                </button>
              </div>
              <p className={`save-status${saveError ? ' save-status-error' : ''}`} role="status">
                {saveStatus}
              </p>
            </Panel>
          </ReactFlow>
        </div>
      </div>
    </div>
  )
}

export default Editor
