import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { OwnShirt } from '../../domain/shirt'
import { ShirtCard, type ShirtPendingAction } from './ShirtCard'

const ownShirt: OwnShirt = {
  id: 'shirt-1',
  name: 'Local',
  angle: 12,
  textColor: '#FFFFFF',
  colors: ['#D64545'],
  createdAt: 20,
  published: false,
}

function renderCard(pendingAction: ShirtPendingAction | null = null) {
  return renderToStaticMarkup(
    <ShirtCard
      shirt={ownShirt}
      isFavorite={false}
      canDelete
      showPublish
      pendingAction={pendingAction}
      onFavorite={() => {}}
      onApply={() => {}}
      onDelete={() => {}}
      onPublish={() => {}}
    />,
  )
}

describe('ShirtCard', () => {
  it('renders all action buttons enabled without a pending action', () => {
    const html = renderCard()

    expect(html).not.toContain('aria-busy')
    expect(html).not.toContain('shirt-card-pending')
    expect(html).not.toContain('disabled=""')
  })

  it.each([
    ['publish', 'Publicando…'],
    ['unpublish', 'Retirando…'],
    ['delete', 'Borrando…'],
  ] as const)('shows a pending %s state and disables card buttons', (action, label) => {
    const html = renderCard(action)

    expect(html).toContain('shirt-card is-pending')
    expect(html).toContain('aria-busy="true"')
    expect(html).toContain('shirt-card-pending')
    expect(html).toContain(label)
    expect(html.match(/disabled=""/g)).toHaveLength(5)
  })
})
