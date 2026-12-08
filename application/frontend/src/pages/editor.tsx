function Editor() {
  return (
    <div className="editor">
      <header className="editor-bar">
        <h3>Workflow editor</h3>
        <nav className="editor-buttons">
          <button>Workflows</button>
          <button>Services</button>
          <button>Langage</button>
          <button>Logout</button>
        </nav>
      </header>
      <main className="canvas-grille">
        <div className="canvas-toolbar">
          <input type="text" placeholder="Workflow name" />
          <button>Clear</button>
          <button>Save</button>
        </div>
        <select className="node" style={{ left: 380, top: 322 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 630, top: 322 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 910, top: 200 }}><option>Nothing</option><option>Option A</option></select>
        <select className="node" style={{ left: 910, top: 444 }}><option>Nothing</option><option>Option A</option></select>
      </main>
    </div>
  )
}

export default Editor
