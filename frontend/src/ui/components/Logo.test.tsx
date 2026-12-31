import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { Logo } from './Logo'

describe('Logo', () => {
  it('renders the HK brand mark and accessible name', () => {
    const html = renderToStaticMarkup(<Logo />)

    expect(html).toContain('aria-label="Haxball Kits"')
    expect(html).toContain('viewBox="0 0 512 512"')
    expect(html).toContain('>HK</text>')
    expect(html).toContain('Haxball Kits')
  })
})
