import { useEffect, useState } from 'react'
import { strings } from '../strings'

interface ViewStateProps {
  kind: 'loading' | 'empty' | 'error'
  message?: string
  actionLabel?: string
  onAction?: () => void
}

const SLOW_LOADING_HINT_MS = 4000

function SlowLoadingHint() {
  const [slow, setSlow] = useState(false)

  useEffect(() => {
    const timeout = window.setTimeout(() => setSlow(true), SLOW_LOADING_HINT_MS)
    return () => window.clearTimeout(timeout)
  }, [])

  return slow ? <p className="view-state-hint">{strings.viewState.slow}</p> : null
}

export function ViewState({ kind, message, actionLabel, onAction }: ViewStateProps) {
  return (
    <div className={`view-state view-state-${kind}`} role={kind === 'error' ? 'alert' : undefined} aria-busy={kind === 'loading'}>
      {kind === 'loading' && <div className="skeleton-preview" aria-hidden="true" />}
      <p>{message ?? strings.viewState[kind]}</p>
      {kind === 'loading' && <SlowLoadingHint />}
      {actionLabel && onAction && (
        <button type="button" className="secondary-button" onClick={onAction}>
          {actionLabel}
        </button>
      )}
    </div>
  )
}
