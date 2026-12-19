import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
// fonts are served from this site (@fontsource), not from Google Fonts: no
// visitor IP goes to a third party and the CSP allows fonts from 'self' only
import '@fontsource-variable/inter'
import '@fontsource-variable/noto-sans-tc'
import '@fontsource/lato/latin-400.css'
import '@fontsource/lato/latin-700.css'
import '@fontsource/lato/latin-900.css'
import './index.css'
import App from './App.tsx'
import I18nProvider from './i18n/I18nProvider'
import AuthProvider from './auth/AuthProvider'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <I18nProvider>
      <AuthProvider>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </AuthProvider>
    </I18nProvider>
  </StrictMode>,
)
