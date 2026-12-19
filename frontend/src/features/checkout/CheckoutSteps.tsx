import { Fragment } from 'react'

const steps = ['Cart', 'Review', 'Payment', 'Get your keys']

// Shows how far along the buyer is. current: the number of the step, from 1.
export function CheckoutSteps({ current }: { current: number }) {
  return (
    <ol aria-label="Checkout steps" className="mb-10 flex items-center gap-3 text-small font-semibold">
      {steps.map((step, i) => {
        const number = i + 1
        const isCurrent = number === current
        return (
          <Fragment key={step}>
            {i > 0 && <li aria-hidden="true" className="h-px flex-1 bg-violet" />}
            <li
              aria-current={isCurrent ? 'step' : undefined}
              className={`flex items-center gap-2 ${isCurrent ? 'text-region-eu' : 'text-fg-muted'}`}
            >
              <span
                className={`flex size-6 items-center justify-center rounded-full text-fg ${isCurrent ? 'bg-region-eu' : 'bg-violet'}`}
              >
                {number}
              </span>
              {/* A phone only has room for the name of the current step. */}
              <span className={isCurrent ? '' : 'sr-only sm:not-sr-only'}>{step}</span>
            </li>
          </Fragment>
        )
      })}
    </ol>
  )
}
