import { Route, Routes } from 'react-router'
import Login from './pages/login.tsx'
import Register from './pages/register.tsx'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Login />} />
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
    </Routes>
  )
}

export default App
