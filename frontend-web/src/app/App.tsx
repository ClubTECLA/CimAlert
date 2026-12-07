import { Routes, Route } from 'react-router-dom'

//components imports
import MapContainer from '@/features/mapa/MapContainer'

//page imports
import AuthPage from '@/features/sesion/views/AuthPage'

//Terminos y condiciones y privacidad
import TerminosPage from '@/features/legal/TerminosPage'
import PrivacidadPage from '@/features/legal/PrivacidadPage'

function App() {

  return (
    <>
      <Routes>
        <Route path="/" element={<MapContainer />} />
        <Route path="/auth" element={<AuthPage />} />
        <Route path="/terminos" element={<TerminosPage />} />
        <Route path="/privacidad" element={<PrivacidadPage />} />
      </Routes>
    </>
  )
}

export default App
