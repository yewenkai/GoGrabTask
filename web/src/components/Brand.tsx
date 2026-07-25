export function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className="brand" aria-label="GoGrabTask">
      <svg className="brand__mark" viewBox="0 0 40 40" aria-hidden="true">
        <path d="M7 21.5 16.5 12l5 5-9.5 9.5L7 21.5Z" />
        <path d="m19 11.5 4.5-4.5L33 16.5l-5 5-9.5-9.5" />
        <path d="m17.5 23 5 5 10-10" />
      </svg>
      {!compact && <span>GoGrabTask</span>}
    </div>
  )
}
