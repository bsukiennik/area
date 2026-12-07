import { Link } from 'react-router'

function Login() {
  return (
    <div className="auth">
      <h1>Login</h1>
      <form className="auth-form" onSubmit={(e) => e.preventDefault()}>
        <input type="text" placeholder="Username" />
        <input type="password" placeholder="Password" />
        <p>New here? <Link to="/register">Register here</Link></p>
        <button type="submit">Confirm</button>
      </form>
    </div>
  )
}

export default Login
