import { Link } from 'react-router'
import Editor from './editor'

function Register() {
  return (
    <div className="auth">
      <h1>Register</h1>
      <form className="auth-form" onSubmit={(event) => event.preventDefault()}>
        <input type="text" placeholder="Username" />
        <input type="email" placeholder="Email address" />
        <input type="tel" placeholder="Phone number" />
        <input type="password" placeholder="Password" />
        <input type="password" placeholder="Confirm password" />
        <p>You already have an account? <Link to="/login">Login here</Link></p>
        <button type="submit">Confirm</button>
      </form>
    </div>
  )
}

[ ] Ajouter un vrai système de vérification de mot de passe et username 
[ ] à l'inscription, on envoie sur la route backend.
[ ] Faire la page Editor
[ ] Faire la page Workflows. 


export default Register
