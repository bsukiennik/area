import { Route, Routes } from 'react-router'
import Login from './pages/login.tsx'
import Register from './pages/register.tsx'
import Editor from './pages/editor.tsx'

function App() {
  return (
    <Routes>
      {/* <Route path="/" element={<Login />} /> */}
      <Route path="/" element={<Editor />} />
      {/* <Route path="/login" element={<Login />} /> */}
      {/* <Route path="/register" element={<Register />} /> */}
      {/* <Route path="/editor" element={<Editor />} /> */}
    </Routes>
  )
}

export default App
