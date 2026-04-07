import { useState, useEffect } from 'react'
import './index.css'

function App() {
  const [dbStatus, setDbStatus] = useState<string>('checking...')

  useEffect(() => {
    fetch('/api/health')
      .then(res => res.json())
      .then(data => setDbStatus(data.database))
      .catch(err => {
        console.error(err)
        setDbStatus('error fetching status')
      })
  }, [])

  return (
    <div className="App">
      <header className="header">
        <h1>Vite + React + Golang Full Stack</h1>
      </header>
      <main className="main-content">
        <div className="card">
          <h2>System Status</h2>
          <p>PostgreSQL Database Connection: <strong>{dbStatus}</strong></p>
        </div>
      </main>
    </div>
  )
}

export default App
