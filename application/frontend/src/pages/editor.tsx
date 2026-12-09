import { useCallback, useEffect, useRef, useState } from 'react'
import {
  ReactFlow,
  Background,
  BackgroundVariant,
  Controls,
  Handle,
  MarkerType,
  Position,
  addEdge,
  type Connection,
  type Edge,
  type Node,
  type NodeProps,
  type OnConnect,
  type OnEdgesChange,
  type OnNodesChange,
} from '@xyflow/react'
import '@xyflow/react/style.css'
import Header from '../components/header.tsx'
import { workflowCatalog, type NodeKind } from '../workflowCatalog.ts'

type WorkflowNode = Node<{ label: string }, NodeKind>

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

function ConditionNode({ data }: NodeProps<WorkflowNode>) {
  return (
    <div className="workflow-node">
      <Handle type="target" position={Position.Left} id="in" />
      {data.label}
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
  onToggle: () => void
  onSelect: (label: string) => void
}

function AddNodeMenu({ kind, open, onToggle, onSelect }: AddNodeMenuProps) {
  return (
    <div className="node-menu-wrapper">
      <button type="button" aria-expanded={open} onClick={onToggle}>
        {buttonLabels[kind]}
      </button>
      {open && (
        <div className="node-menu">
          {workflowCatalog[kind].map((category) => (
            <div className="node-menu-category" key={category.name}>
              <div className="node-menu-category-title">{category.name}</div>
              {category.services.map((service) => (
                <div className="node-menu-service" key={service.name}>
                  <div className="node-menu-service-title">{service.name}</div>
                  {service.items.map((item) => (
                    <button
                      type="button"
                      className="node-menu-item"
                      key={item}
                      onClick={() => onSelect(`${service.name} · ${item}`)}
                    >
                      {item}
                    </button>
                  ))}
                </div>
              ))}
            </div>
          ))}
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
  const toolbarRef = useRef<HTMLDivElement>(null)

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

  function addNode(kind: NodeKind, label: string) {
    setNodes((current) => [
      ...current,
      {
        id: crypto.randomUUID(),
        position: { x: 0, y: 0 },
        type: kind,
        data: { label },
      },
    ])
    setOpenMenu(null)
  }

  function clearWorkflow() {
    setNodes([])
    setEdges([])
  }

  return (
    <div className="editor">
      <Header />
      <h1 className="editor-title">Workflow editor</h1>
      <div className="canvas-grille">
        <div className="canvas-toolbar" ref={toolbarRef}>
          <input
            type="text"
            placeholder="Workflow name"
            value={name}
            onChange={(event) => setName(event.target.value)}
          />
          {nodeKinds.map((kind) => (
            <AddNodeMenu
              key={kind}
              kind={kind}
              open={openMenu === kind}
              onToggle={() => setOpenMenu((current) => (current === kind ? null : kind))}
              onSelect={(label) => addNode(kind, label)}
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
          </ReactFlow>
        </div>
      </div>
    </div>
  )
}

export default Editor
