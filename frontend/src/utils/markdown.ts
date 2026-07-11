const escapeHtml = (value: string) =>
  value
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')

const isSafeUrl = (value: string) => /^(https?:\/\/|mailto:)/i.test(value)

const renderInline = (value: string) => {
  let output = escapeHtml(value)
  output = output.replace(/`([^`]+)`/g, '<code>$1</code>')
  output = output.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
  output = output.replace(/\*([^*]+)\*/g, '<em>$1</em>')
  output = output.replace(/\[([^\]]+)\]\(([^)\s]+)\)/g, (_match, label: string, url: string) => {
    const escapedUrl = escapeHtml(url)
    if (!isSafeUrl(url)) return label
    return `<a href="${escapedUrl}" target="_blank" rel="noreferrer">${label}</a>`
  })
  return output
}

const isHeading = (line: string) => /^#{1,3}\s+/.test(line)
const isQuote = (line: string) => /^>\s?/.test(line)
const isUnorderedList = (line: string) => /^[-*]\s+/.test(line)
const isOrderedList = (line: string) => /^\d+\.\s+/.test(line)

export const renderMarkdown = (markdown: string) => {
  const lines = markdown.replace(/\r\n/g, '\n').split('\n')
  const blocks: string[] = []
  let index = 0

  while (index < lines.length) {
    const line = lines[index]
    const trimmed = line.trim()

    if (!trimmed) {
      index += 1
      continue
    }

    const fence = trimmed.match(/^```([\w-]+)?\s*$/)
    if (fence) {
      const language = fence[1] ? ` data-language="${escapeHtml(fence[1])}"` : ''
      const codeLines: string[] = []
      index += 1
      while (index < lines.length && !/^```\s*$/.test(lines[index].trim())) {
        codeLines.push(lines[index])
        index += 1
      }
      if (index < lines.length) index += 1
      blocks.push(`<pre${language}><code>${escapeHtml(codeLines.join('\n'))}</code></pre>`)
      continue
    }

    if (isHeading(trimmed)) {
      const match = trimmed.match(/^(#{1,3})\s+(.+)$/)
      if (match) {
        const level = match[1].length + 2
        blocks.push(`<h${level}>${renderInline(match[2])}</h${level}>`)
      }
      index += 1
      continue
    }

    if (isQuote(trimmed)) {
      const quoteLines: string[] = []
      while (index < lines.length && isQuote(lines[index].trim())) {
        quoteLines.push(lines[index].trim().replace(/^>\s?/, ''))
        index += 1
      }
      blocks.push(`<blockquote>${quoteLines.map(renderInline).join('<br>')}</blockquote>`)
      continue
    }

    if (isUnorderedList(trimmed) || isOrderedList(trimmed)) {
      const ordered = isOrderedList(trimmed)
      const items: string[] = []
      const matcher = ordered ? /^\d+\.\s+/ : /^[-*]\s+/
      while (index < lines.length && (ordered ? isOrderedList(lines[index].trim()) : isUnorderedList(lines[index].trim()))) {
        items.push(`<li>${renderInline(lines[index].trim().replace(matcher, ''))}</li>`)
        index += 1
      }
      blocks.push(`<${ordered ? 'ol' : 'ul'}>${items.join('')}</${ordered ? 'ol' : 'ul'}>`)
      continue
    }

    const paragraph: string[] = []
    while (
      index < lines.length &&
      lines[index].trim() &&
      !/^```/.test(lines[index].trim()) &&
      !isHeading(lines[index].trim()) &&
      !isQuote(lines[index].trim()) &&
      !isUnorderedList(lines[index].trim()) &&
      !isOrderedList(lines[index].trim())
    ) {
      paragraph.push(lines[index].trim())
      index += 1
    }
    blocks.push(`<p>${paragraph.map(renderInline).join('<br>')}</p>`)
  }

  return blocks.join('')
}
