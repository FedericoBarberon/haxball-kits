import { strings } from '../strings'

export function Logo() {
  return (
    <div className="logo" aria-label={strings.logo.ariaLabel}>
      <svg className="logo-mark" viewBox="0 0 512 512" aria-hidden="true">
        <rect width="512" height="512" rx="112" fill="#14181F" />
        <rect x="10" y="10" width="492" height="492" rx="104" fill="none" stroke="#2C3542" strokeWidth="8" />
        <path d="M78 356 L196 130 L282 130 L164 356 Z" fill="#D64545" />
        <path d="M232 356 L350 130 L436 130 L318 356 Z" fill="#3F7BE0" />
        <text
          x="256"
          y="340"
          textAnchor="middle"
          fontFamily="Arial Black, DejaVu Sans, sans-serif"
          fontWeight="900"
          fontSize="224"
          letterSpacing="-14"
          fill="#E6E9EF"
          stroke="#14181F"
          strokeWidth="10"
          paintOrder="stroke"
        >
          HK
        </text>
        <rect x="112" y="390" width="288" height="18" rx="9" fill="#E6E9EF" />
      </svg>
      <span>{strings.logo.name}</span>
    </div>
  )
}
