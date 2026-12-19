// Our own line icons on a 24 x 24 grid, so no icon package is needed. An icon has
// the text's colour, and always stands next to a text or inside a labelled button.
const paths = {
  search: 'M16 16L21 21M18 10.5A7.5 7.5 0 1 1 3 10.5A7.5 7.5 0 0 1 18 10.5Z',
  cart: 'M2 3H5L8 15H18L21 6H6M10.5 19A1.5 1.5 0 1 1 7.5 19A1.5 1.5 0 0 1 10.5 19ZM18.5 19A1.5 1.5 0 1 1 15.5 19A1.5 1.5 0 0 1 18.5 19Z',
  user: 'M4 21C4 16 8 14 12 14S20 16 20 21M16 7A4 4 0 1 1 8 7A4 4 0 0 1 16 7Z',
  menu: 'M3 6H21M3 12H21M3 18H21',
  check: 'M8 12L11 15L16 9M21 12A9 9 0 1 1 3 12A9 9 0 0 1 21 12Z',
  key: 'M12 12L21 3M17 7L20 10M14 10L16 12M13 16A5 5 0 1 1 3 16A5 5 0 0 1 13 16Z',
  tag: 'M3 3H12L21 12L12 21L3 12ZM8.5 7.5A1 1 0 1 1 6.5 7.5A1 1 0 0 1 8.5 7.5Z',
  trash: 'M4 6H20M9 6V3H15V6M6 6L7 21H17L18 6M10 10V17M14 10V17',
  left: 'M15 4L7 12L15 20',
  right: 'M9 4L17 12L9 20',
  monitor: 'M3 4H21V16H3ZM8 20H16M12 16V20',
  gamepad: 'M7 7H17C20 7 22 18 19 18C17 18 16 15 14.5 15H9.5C8 15 7 18 5 18C2 18 4 7 7 7ZM8 9.5V12.5M6.5 11H9.5M16 11H16.01',
} as const

export type IconName = keyof typeof paths

export function Icon({ name, className = 'size-6' }: { name: IconName; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.5"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      className={`shrink-0 ${className}`}
    >
      <path d={paths[name]} />
    </svg>
  )
}
