import { useCallback, useState } from 'react'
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

type NodeType = 'entry' | 'condition' | 'final'
type WorkflowNode = Node<{ label: string }, NodeType>
type SavedWorkflow = { name: string; nodes: WorkflowNode[]; edges: Edge[] }

const STORAGE_KEY = 'area-workflow'

function loadWorkflow(): SavedWorkflow | null {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    return saved ? (JSON.parse(saved) as SavedWorkflow) : null
  } catch {
    return null
  }
}

function EntryNode({ data }: NodeProps<WorkflowNode>) {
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

function FinalNode({ data }: NodeProps<WorkflowNode>) {
  return (
    <div className="workflow-node">
      <Handle type="target" position={Position.Left} id="in" />
      {data.label}
    </div>
  )
}

const nodeTypes = {
  entry: EntryNode,
  condition: ConditionNode,
  final: FinalNode,
}

function Editor() {
  const [initialWorkflow] = useState(loadWorkflow)
  const [name, setName] = useState(initialWorkflow?.name ?? '')
  const [nodes, setNodes] = useState<WorkflowNode[]>(initialWorkflow?.nodes ?? [])
  const [edges, setEdges] = useState<Edge[]>(initialWorkflow?.edges ?? [])
  const [saved, setSaved] = useState(initialWorkflow !== null)

  const onNodesChange: OnNodesChange<WorkflowNode> = useCallback((changes) => {
    setNodes((current) => changes.applyTo(current))
    setSaved(false)
  }, [])

  const onEdgesChange: OnEdgesChange = useCallback((changes) => {
    setEdges((current) => changes.applyTo(current))
    setSaved(false)
  }, [])

  const onConnect: OnConnect = useCallback((connection) => {
    setEdges((current) => addEdge(connection, current))
    setSaved(false)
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

  function addNode(type: NodeType) {
    setNodes((current) => [
      ...current,
      {
        id: crypto.randomUUID(),
        position: { x: 0, y: 0 },
        type,
        data: { label: type.charAt(0).toUpperCase() + type.slice(1) },
      },
    ])
    setSaved(false)
  }

  function clearWorkflow() {
    setNodes([])
    setEdges([])
    setSaved(false)
  }

  function saveWorkflow() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify({ name, nodes, edges }))
    setSaved(true)
  }

  return (
    <div className="editor">
      <Header />
      <h1 className="editor-title">Workflow editor</h1>
      <div className="canvas-grille">
        <div className="canvas-toolbar">
          <input
            type="text"
            placeholder="Workflow name"
            value={name}
            onChange={(event) => {
              setName(event.target.value)
              setSaved(false)
            }}
          />
          <button type="button" onClick={() => addNode('entry')}>Add entry</button>
          <button type="button" onClick={() => addNode('condition')}>Add condition</button>
          <button type="button" onClick={() => addNode('final')}>Add final</button>
          {saved && <span className="save-status">Saved</span>}
          <button type="button" onClick={clearWorkflow}>Clear</button>
          <button type="button" onClick={saveWorkflow}>Save</button>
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
