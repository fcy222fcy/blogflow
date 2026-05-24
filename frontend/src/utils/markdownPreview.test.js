import test from 'node:test'
import assert from 'node:assert/strict'

import { markdownToHtml } from './markdownPreview.js'

test('renders fenced code blocks as escaped preformatted code', () => {
  const html = markdownToHtml([
    '# Example',
    '',
    '```js',
    'const value = 1 < 2',
    'console.log(value)',
    '```',
  ].join('\n'))

  assert.match(html, /<pre><code class="language-js">/)
  assert.match(html, /const value = 1 &lt; 2\nconsole\.log\(value\)/)
  assert.doesNotMatch(html, /<p>const value/)
})
