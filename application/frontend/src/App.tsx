import { Route, Routes } from 'react-router'
import Editor from './pages/editor.tsx'
import Services from './pages/services.tsx'
import Workflows from './pages/workflows.tsx'
import Login from './pages/login.tsx'
import Register from './pages/register.tsx'
// import IsLogin from './pages/islogin.tsx'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Login />} />
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      {/* <Route path="/islogin" element={<IsLogin />} /> */}
      <Route path="/editor" element={<Editor />} />
      <Route path="/services" element={<Services />} />
      <Route path="/workflows" element={<Workflows />} />
    </Routes>
  )
}

export default App
