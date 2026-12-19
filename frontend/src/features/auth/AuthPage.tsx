import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { FormEvent } from 'react'
import { Link, Navigate, useSearchParams } from 'react-router'
import { login, register } from '../../api/auth'
import { yellowButton } from '../../design/buttons'
import { nextPath } from './nextPath'
import { meKey, useAuth } from './useAuth'

// The same limits as the API (backend/internal/auth/http.go).
const MIN_PASSWORD = 8
const MAX_PASSWORD = 128

const texts = {
  login: {
    title: 'Log in',
    submit: login,
    passwordHint: 'current-password',
    otherText: 'New here?',
    otherLink: 'Create an account',
    otherPath: '/register',
  },
  register: {
    title: 'Create an account',
    submit: register,
    passwordHint: 'new-password',
    otherText: 'Already have an account?',
    otherLink: 'Log in',
    otherPath: '/login',
  },
}

const field = 'mt-2 h-control w-full bg-field px-4 font-semibold'

// Shows /login and /register, which differ only in their texts and in the
// request they send.
export function AuthPage({ mode, serverUp }: { mode: keyof typeof texts; serverUp: boolean }) {
  const text = texts[mode]
  const [params] = useSearchParams()
  const queryClient = useQueryClient()
  const { user } = useAuth(serverUp)
  const submit = useMutation({
    mutationFn: text.submit,
    onSuccess: async (newUser) => {
      // An older "who am I" request that is still running would undo this.
      await queryClient.cancelQueries({ queryKey: meKey })
      queryClient.setQueryData(meKey, newUser)
    },
  })

  // Signed in, just now or already before: on to the page they came for.
  if (user) return <Navigate to={nextPath(params)} replace />

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    submit.mutate({ email: String(form.get('email')), password: String(form.get('password')) })
  }

  const isNew = mode === 'register'
  return (
    <div className="mx-auto max-w-md bg-surface p-6 md:p-10">
      <h1 className="text-heading font-bold">{text.title}</h1>
      <form onSubmit={handleSubmit} className="mt-6 flex flex-col gap-gutter">
        <label>
          Email address
          <input type="email" name="email" required autoComplete="email" className={field} />
        </label>
        <label>
          Password
          <input
            type="password"
            name="password"
            required
            minLength={isNew ? MIN_PASSWORD : undefined}
            maxLength={MAX_PASSWORD}
            autoComplete={text.passwordHint}
            className={field}
          />
          {isNew && (
            <span className="mt-2 block text-small text-fg-muted">
              At least {MIN_PASSWORD} characters
            </span>
          )}
        </label>
        {submit.isError && (
          <p role="alert" className="font-semibold text-region-other">
            {submit.error.message}
          </p>
        )}
        <button
          type="submit"
          disabled={!serverUp || submit.isPending}
          className={`${yellowButton} justify-center disabled:opacity-50`}
        >
          {submit.isPending ? 'One moment…' : text.title}
        </button>
      </form>
      <p className="mt-6 text-small text-fg-muted">
        {text.otherText}{' '}
        {/* Keeps ?next=, so switching between the two pages doesn't lose it. */}
        <Link to={`${text.otherPath}?${params}`} className="text-cta hover:underline">
          {text.otherLink}
        </Link>
      </p>
    </div>
  )
}
