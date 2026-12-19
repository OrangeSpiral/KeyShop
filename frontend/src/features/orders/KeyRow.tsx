import { useState } from 'react'
import { plainButton } from '../../design/buttons'

// A key, hidden at first so that nobody reads it over your shoulder.
export function KeyRow({ code }: { code: string }) {
  const [shown, setShown] = useState(false)
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
    } catch {
      setShown(true) // the browser doesn't allow it, so let them copy it by hand
    }
  }

  return (
    <li className="flex flex-wrap items-center gap-3 bg-field p-3">
      <code className="flex-1 font-semibold whitespace-nowrap">
        {shown ? code : code.replace(/[^-]/g, '•')}
      </code>
      <div className="flex gap-2">
        <button type="button" onClick={() => setShown(!shown)} className={plainButton}>
          {shown ? 'Hide' : 'Show'}
        </button>
        <button type="button" onClick={() => void copy()} className={plainButton}>
          {copied ? 'Copied' : 'Copy'}
        </button>
      </div>
    </li>
  )
}
