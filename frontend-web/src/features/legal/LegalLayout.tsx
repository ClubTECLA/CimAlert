import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import './legal.css'

interface Props {
  titulo: string
  otro: { to: string; texto: string }
  children: ReactNode
}

// Marco común de las páginas legales públicas (no requieren sesión).
export default function LegalLayout({ titulo, otro, children }: Props) {
  document.title = `${titulo} · CimAlert`
  return (
    <div className="legal">
      <main>
        <nav className="top" aria-label="Documentos legales">
          <Link to="/">← Volver a CimAlert</Link>
          <Link to={otro.to}>{otro.texto}</Link>
        </nav>
        {children}
        <footer>
          Contacto: <a href="mailto:desarrollosoftware.fcqi@uabc.edu.mx">desarrollosoftware.fcqi@uabc.edu.mx</a>
        </footer>
      </main>
    </div>
  )
}