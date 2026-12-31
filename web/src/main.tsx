import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { Jeu } from './ecrans/Jeu'
import './index.css'

createRoot(document.getElementById('racine')!).render(<StrictMode><Jeu /></StrictMode>)
