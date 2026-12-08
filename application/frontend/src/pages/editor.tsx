import Header from '../components/header.tsx'

function Editor() {
  return (
    <div className="editor">
      <Header />
      <h1 className="editor-title">Workflow editor</h1>
      <div className="canvas-grille">
        <div className="canvas-toolbar">
          <input type="text" placeholder="Workflow name" />
          <button>Clear</button>
          <button>Save</button>
        </div>
        <select className="node" style={{ left: 380, top: 322 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 630, top: 322 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 910, top: 200 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 910, top: 444 }}><option>Nothing</option><option>Option A</option></select>
      </div>
    </div>
  )
}

export default Editor
