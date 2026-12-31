import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { ViewState } from './ViewState'

describe('ViewState', () => {
  it('renders the loading skeleton without the slow hint immediately', () => {
    const html = renderToStaticMarkup(<ViewState kind="loading" message="Cargando camisetas…" />)

    expect(html).toContain('aria-busy="true"')
    expect(html).toContain('skeleton-preview')
    expect(html).toContain('Cargando camisetas…')
    expect(html).not.toContain('view-state-hint')
  })

  it('renders the retry action for errors', () => {
    const html = renderToStaticMarkup(
      <ViewState kind="error" message="No se pudo cargar esta sección." actionLabel="Reintentar" onAction={() => {}} />,
    )

    expect(html).toContain('role="alert"')
    expect(html).toContain('Reintentar')
  })
})
