import { createInertiaApp } from '@inertiajs/react'
import { createRoot } from 'react-dom/client'
import './app.css'

createInertiaApp({
  resolve: name => import(`./pages/${name}.jsx`),
  setup({ el, App, props }) {
    createRoot(el).render(<App {...props} />)
  },
})

