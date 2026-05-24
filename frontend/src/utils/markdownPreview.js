export function markdownToHtml(text) {
  const lines = text.split('\n')
  const output = []
  let inList = false
  let inQuote = false
  let inCode = false
  let codeLanguage = ''
  let codeLines = []

  const flushList = () => {
    if (inList) {
      output.push('</ul>')
      inList = false
    }
  }

  const flushQuote = () => {
    if (inQuote) {
      output.push('</blockquote>')
      inQuote = false
    }
  }

  const flushCode = () => {
    if (!inCode) return
    const languageClass = codeLanguage ? ` class="language-${escapeAttribute(codeLanguage)}"` : ''
    output.push(`<pre><code${languageClass}>${escapeHtml(codeLines.join('\n'))}</code></pre>`)
    inCode = false
    codeLanguage = ''
    codeLines = []
  }

  for (const rawLine of lines) {
    const fence = rawLine.match(/^```\s*([\w-]+)?\s*$/)
    if (fence) {
      if (inCode) {
        flushCode()
      } else {
        flushList()
        flushQuote()
        inCode = true
        codeLanguage = fence[1] || ''
        codeLines = []
      }
      continue
    }

    if (inCode) {
      codeLines.push(rawLine)
      continue
    }

    const line = escapeHtml(rawLine)

    if (line.startsWith('- ')) {
      if (!inList) {
        flushQuote()
        output.push('<ul>')
        inList = true
      }
      output.push(`<li>${inlineMarkdown(line.slice(2))}</li>`)
      continue
    }

    if (line.startsWith('&gt; ')) {
      if (!inQuote) {
        flushList()
        output.push('<blockquote>')
        inQuote = true
      }
      output.push(`<p>${inlineMarkdown(line.slice(5))}</p>`)
      continue
    }

    flushList()
    flushQuote()

    if (line.startsWith('### ')) {
      output.push(`<h3>${inlineMarkdown(line.slice(4))}</h3>`)
      continue
    }
    if (line.startsWith('## ')) {
      output.push(`<h2>${inlineMarkdown(line.slice(3))}</h2>`)
      continue
    }
    if (line.startsWith('# ')) {
      output.push(`<h1>${inlineMarkdown(line.slice(2))}</h1>`)
      continue
    }
    if (line.trim() === '') {
      output.push('<br />')
      continue
    }

    output.push(`<p>${inlineMarkdown(line)}</p>`)
  }

  flushCode()
  flushList()
  flushQuote()
  return output.join('')
}

function inlineMarkdown(text) {
  return text
    .replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>')
    .replace(/`(.+?)`/g, '<code>$1</code>')
    .replace(/\*(.+?)\*/g, '<em>$1</em>')
}

function escapeHtml(text) {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

function escapeAttribute(text) {
  return text.replace(/[^\w-]/g, '')
}
