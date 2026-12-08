import { Route, Routes } from 'react-router'
import Login from './pages/login.tsx'
import Register from './pages/register.tsx'
import Editor from './pages/editor.tsx'
import Services from './pages/services.tsx'
import Workflows from './pages/workflows.tsx'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Editor />} />
      {/* <Route path="/login" element={<Login />} /> */}
      {/* <Route path="/register" element={<Register />} /> */}
      <Route path="/editor" element={<Editor />} />
      <Route path="/services" element={<Services />} />
      <Route path="/workflows" element={<Workflows />} />
    </Routes>
  )
}

export default App
