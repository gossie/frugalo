import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { BrowserRouter, Route, Routes } from 'react-router'
import Login from './Login.tsx'
import Register from './Register.tsx'
import SavingPhase from './saving-phase/SavingPhase.tsx'
import RetirementPhase from './retirement-phase/RetirementPhase.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
        <Routes>
          <Route index element={<Login />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route path="/frugalo" element={<App />}>
            <Route path="saving-phase" element={<SavingPhase />} />
            <Route path="retirement-phase" element={<RetirementPhase />} />
          </Route>
        </Routes>
      </BrowserRouter>
  </StrictMode>
)
