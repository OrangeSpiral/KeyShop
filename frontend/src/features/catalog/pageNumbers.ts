// Which page links to show: the first, the last, and the ones around the
// current page. 'gap' stands for the pages in between that are left out.
export function pageNumbers(current: number, last: number): (number | 'gap')[] {
  const result: (number | 'gap')[] = []
  let previous = 0
  for (let page = 1; page <= last; page++) {
    const show = page === 1 || page === last || Math.abs(page - current) <= 1
    if (!show) continue
    if (page > previous + 1) result.push('gap')
    result.push(page)
    previous = page
  }
  return result
}
