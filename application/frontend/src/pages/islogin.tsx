import { useEffect } from 'react'
import { Link, useSearchParams } from 'react-router'
import Header from '../components/header.tsx'

function IsLogin() {
  const [params] = useSearchParams()
  const id = params.get('id')
  const login = params.get('login')
  const source = params.get('source')

  useEffect(() => {
    if (source === 'github' && login) {
      localStorage.setItem('area-github-account', JSON.stringify({ id, login, source }))
    }
  }, [id, login, source])

  return (
    <div>
      <Header />
      <main className="auth">
        <h1>Service connected</h1>
        {source === 'github' && login ? (
          <div className="auth-form">
            <p>GitHub account: <strong>{login}</strong></p>
            {id && <p>Account id: {id}</p>}
          </div>
        ) : (
          <p>No connection information received.</p>
        )}
        <Link to="/services">Back to services</Link>
      </main>
    </div>
  )
}

export default IsLogin
