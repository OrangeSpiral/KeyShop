import { yellowButton } from './buttons'

// Shown instead of something that couldn't be loaded.
export function LoadError({ text, onRetry }: { text: string; onRetry: () => void }) {
  return (
    <div role="alert" className="bg-surface p-5">
      <p className="font-semibold">{text}</p>
      <button type="button" onClick={onRetry} className={`${yellowButton} mt-4`}>
        Try again
      </button>
    </div>
  )
}
