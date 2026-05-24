<script setup>
import { ref, computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { fetchCategories, createPost } from '../api/content.js'
import { askWritingAssistant } from '../api/ai.js'
import { categories as fallbackCategories } from '../data/mock.js'
import { markdownToHtml } from '../utils/markdownPreview.js'

const router = useRouter()
const initialDraft = `# 在这里开始你的想法

把今天的灵感写下来，发布时再填写文章信息。

## 小提示
- 左侧写 Markdown
- 中间实时预览
- 右侧可以和 AI 助手对话`

const draftStorageKey = 'blog-write-draft'
const titleStorageKey = 'blog-write-title'
const excerptStorageKey = 'blog-write-excerpt'
const tagsStorageKey = 'blog-write-tags'
const categoryStorageKey = 'blog-write-category'

const categories = ref([])
const selectedCategory = ref('')
const title = ref('')
const excerpt = ref('')
const tags = ref('')
const draft = ref(initialDraft)
const error = ref('')
const success = ref('')
const publishing = ref(false)
const publishDialogOpen = ref(false)
const draftReady = ref(false)

const aiMessage = ref('')
const aiError = ref('')
const aiLoading = ref(false)
const chatMessages = ref([
  {
    role: 'assistant',
    action: 'chat',
    intro: true,
    text: '我会结合当前文章内容帮你续写、润色、起标题或检查结构。你可以直接提要求，也可以点下面的快捷动作。',
  },
])

const aiActions = [
  { action: 'title', label: '起标题' },
  { action: 'excerpt', label: '写摘要' },
  { action: 'tags', label: '提标签' },
  { action: 'polish', label: '润色' },
  { action: 'continue', label: '续写' },
  { action: 'structure', label: '查结构' },
]

onMounted(async () => {
  title.value = localStorage.getItem(titleStorageKey) || ''
  excerpt.value = localStorage.getItem(excerptStorageKey) || ''
  tags.value = localStorage.getItem(tagsStorageKey) || ''
  draft.value = localStorage.getItem(draftStorageKey) || initialDraft
  draftReady.value = true
  window.addEventListener('beforeunload', saveDraftSnapshot)

  try {
    categories.value = await fetchCategories()
  } catch {
    categories.value = fallbackCategories
  }
  selectedCategory.value = localStorage.getItem(categoryStorageKey) || categories.value[0]?.slug || ''
})

onBeforeUnmount(() => {
  saveDraftSnapshot()
  window.removeEventListener('beforeunload', saveDraftSnapshot)
})

onBeforeRouteLeave(() => {
  saveDraftSnapshot()
})

watch(draft, saveDraftSnapshot)
watch(title, saveDraftSnapshot)
watch(excerpt, saveDraftSnapshot)
watch(tags, saveDraftSnapshot)
watch(selectedCategory, saveDraftSnapshot)

const tagList = computed(() =>
  tags.value
    .split(/[,，]/)
    .map((item) => item.trim())
    .filter(Boolean)
)

const paragraphs = computed(() =>
  draft.value
    .split(/\n\s*\n/)
    .map((block) => block.trim())
    .filter(Boolean)
    .map((block) => block.replace(/^#{1,6}\s+/gm, '').replace(/^- /gm, ''))
)

const htmlPreview = computed(() => markdownToHtml(draft.value))

function articleContext() {
  return {
    category: selectedCategory.value,
    title: title.value,
    excerpt: excerpt.value,
    tags: tagList.value,
    content: draft.value,
  }
}

function saveDraftSnapshot() {
  if (!draftReady.value) return
  localStorage.setItem(draftStorageKey, draft.value)
  localStorage.setItem(titleStorageKey, title.value)
  localStorage.setItem(excerptStorageKey, excerpt.value)
  localStorage.setItem(tagsStorageKey, tags.value)
  localStorage.setItem(categoryStorageKey, selectedCategory.value)
}

function clearDraft() {
  title.value = ''
  excerpt.value = ''
  tags.value = ''
  draft.value = initialDraft
  error.value = ''
  success.value = ''
  localStorage.removeItem(titleStorageKey)
  localStorage.removeItem(excerptStorageKey)
  localStorage.removeItem(tagsStorageKey)
  localStorage.removeItem(draftStorageKey)
}

function openPublishDialog() {
  error.value = ''
  success.value = ''
  if (!title.value.trim()) {
    title.value = inferTitleFromDraft()
  }
  if (!excerpt.value.trim()) {
    excerpt.value = paragraphs.value[0]?.slice(0, 90) || ''
  }
  publishDialogOpen.value = true
}

function closePublishDialog() {
  if (!publishing.value) {
    publishDialogOpen.value = false
  }
}

async function runAssistant(action, message = '') {
  const prompt = (message || aiMessage.value).trim()
  const label = aiActions.find((item) => item.action === action)?.label || '对话'
  aiError.value = ''
  aiLoading.value = true

  chatMessages.value.push({
    role: 'user',
    action,
    text: prompt || label,
  })
  aiMessage.value = ''

  try {
    const result = await askWritingAssistant({
      action,
      message: prompt,
      article: articleContext(),
    })
    chatMessages.value.push({
      role: 'assistant',
      action: result.action || action,
      text: result.text || '',
    })
  } catch (err) {
    aiError.value = err.message || 'AI 助手请求失败'
    chatMessages.value.push({
      role: 'assistant',
      action: 'error',
      text: aiError.value,
    })
  } finally {
    aiLoading.value = false
  }
}

function sendChat() {
  if (!aiMessage.value.trim() || aiLoading.value) return
  runAssistant('chat')
}

function applyAssistantText(message, target) {
  const text = message.text.trim()
  if (!text) return

  if (target === 'title') {
    title.value = firstUsefulLine(text)
    return
  }
  if (target === 'excerpt') {
    excerpt.value = text
    return
  }
  if (target === 'tags') {
    tags.value = text
    return
  }
  if (target === 'replace') {
    draft.value = text
    return
  }
  draft.value = `${draft.value.trimEnd()}\n\n${text}`.trimStart()
}

async function publishPost() {
  error.value = ''
  success.value = ''
  const content = paragraphs.value
  if (!selectedCategory.value) {
    error.value = '请选择栏目'
    return
  }
  if (!title.value.trim()) {
    error.value = '请填写标题'
    return
  }
  if (content.length === 0) {
    error.value = '请填写正文'
    return
  }

  publishing.value = true
  try {
    const post = await createPost({
      category: selectedCategory.value,
      title: title.value.trim(),
      excerpt: excerpt.value.trim(),
      cover: coverForCategory(selectedCategory.value),
      tags: tagList.value,
      content,
    })
    success.value = '发布成功'
    publishDialogOpen.value = false
    clearDraft()
    await router.push(`/post/${post.id}`)
  } catch (err) {
    error.value = err.message || '发布失败'
  } finally {
    publishing.value = false
  }
}

function inferTitleFromDraft() {
  const firstHeading = draft.value
    .split('\n')
    .map((line) => line.trim())
    .find((line) => line.startsWith('# '))
  if (firstHeading) {
    return firstHeading.replace(/^#\s+/, '').trim()
  }
  return paragraphs.value[0]?.slice(0, 24) || ''
}

function firstUsefulLine(text) {
  return (
    text
      .split('\n')
      .map((item) => item.replace(/^\d+[.、]\s*/, '').trim())
      .filter(Boolean)[0] || text
  )
}

function coverForCategory(slug) {
  if (slug === 'tech') return 'cover-b'
  if (slug === 'poem') return 'cover-c'
  return 'cover-a'
}

</script>

<template>
  <section class="write-workspace">
    <div class="write-topbar">
      <div>
        <h2>写作工作台</h2>
        <p class="muted">Markdown 编辑、实时预览和 AI 对话协作。</p>
      </div>
      <div class="toolbar">
        <button class="btn" type="button" @click="clearDraft">重置草稿</button>
        <button class="btn primary" type="button" @click="openPublishDialog">发布</button>
      </div>
    </div>

    <div class="write-layout three-column">
      <div class="write-panel editor-panel">
        <div class="panel-header">
          <h3>Markdown 编辑</h3>
          <span class="muted">{{ paragraphs.length }} 段正文</span>
        </div>
        <textarea v-model="draft" class="editor" spellcheck="false" @input="saveDraftSnapshot"></textarea>
      </div>

      <div class="write-panel preview-panel">
        <div class="panel-header">
          <h3>实时预览</h3>
          <span class="muted">自动刷新</span>
        </div>
        <div class="preview" v-html="htmlPreview"></div>
      </div>

      <aside class="ai-panel chat-panel">
        <div class="panel-header flush">
          <h3>AI 写作助手</h3>
          <span class="muted">对话式</span>
        </div>

        <div class="ai-quick-actions chat-actions">
          <button
            v-for="item in aiActions"
            :key="item.action"
            class="btn compact"
            type="button"
            :disabled="aiLoading"
            @click="runAssistant(item.action)"
          >
            {{ item.label }}
          </button>
        </div>

        <div class="chat-messages">
          <div v-for="(message, index) in chatMessages" :key="index" :class="['chat-message', message.role]">
            <div class="chat-bubble">
              <p>{{ message.text }}</p>
              <div v-if="message.role === 'assistant' && message.action !== 'error' && !message.intro" class="ai-apply-actions">
                <button class="btn compact" type="button" @click="applyAssistantText(message, 'append')">追加正文</button>
                <button class="btn compact" type="button" @click="applyAssistantText(message, 'title')">用作标题</button>
                <button class="btn compact" type="button" @click="applyAssistantText(message, 'excerpt')">用作摘要</button>
                <button class="btn compact" type="button" @click="applyAssistantText(message, 'tags')">用作标签</button>
                <button
                  v-if="message.action === 'polish'"
                  class="btn compact"
                  type="button"
                  @click="applyAssistantText(message, 'replace')"
                >
                  替换正文
                </button>
              </div>
            </div>
          </div>
          <div v-if="aiLoading" class="chat-message assistant">
            <div class="chat-bubble">
              <p>正在思考...</p>
            </div>
          </div>
        </div>

        <div class="chat-composer">
          <p v-if="aiError" class="form-error">{{ aiError }}</p>
          <textarea
            v-model="aiMessage"
            class="ai-input"
            placeholder="告诉 AI 你想怎么改，比如：帮我把第二段写得更像技术复盘"
            @keydown.ctrl.enter.prevent="sendChat"
          ></textarea>
          <button class="btn primary" type="button" :disabled="aiLoading || !aiMessage.trim()" @click="sendChat">
            {{ aiLoading ? '思考中...' : '发送' }}
          </button>
        </div>
      </aside>
    </div>

    <div v-if="publishDialogOpen" class="modal-backdrop" @click.self="closePublishDialog">
      <div class="publish-dialog" role="dialog" aria-modal="true" aria-labelledby="publish-title">
        <div class="panel-header">
          <h3 id="publish-title">发布文章</h3>
          <button class="btn compact" type="button" @click="closePublishDialog">关闭</button>
        </div>
        <div class="post-form">
          <label class="field">
            <span>栏目</span>
            <select v-model="selectedCategory">
              <option v-for="item in categories" :key="item.slug" :value="item.slug">
                {{ item.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>标题</span>
            <input v-model="title" type="text" placeholder="例如：一次真实的接口联调记录" />
          </label>
          <label class="field">
            <span>摘要</span>
            <input v-model="excerpt" type="text" placeholder="留空时可以用正文第一段" />
          </label>
          <label class="field">
            <span>标签</span>
            <input v-model="tags" type="text" placeholder="技术, 复盘, 写作" />
          </label>
          <p v-if="error" class="form-error">{{ error }}</p>
          <p v-if="success" class="form-success">{{ success }}</p>
          <div class="dialog-actions">
            <button class="btn" type="button" @click="closePublishDialog">取消</button>
            <button class="btn primary" type="button" :disabled="publishing" @click="publishPost">
              {{ publishing ? '发布中...' : '确认发布' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
