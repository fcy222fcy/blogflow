export const brand = '智笔'

export const nav = [
  { label: '发现', to: '/' },
  { label: '分类', to: '/categories' },
  { label: '创作', to: '/write' },
  { label: '关于', to: '/category/about' },
]

export const hero = {
  title: '在日常里写出温度，在技术里写出锋芒。',
  desc: '这里是一个让生活感悟、技术思考与诗词灵感共存的交流平台。你可以记录自己的日常，分享工程实践，也可以为一句诗留下一个温暖的注脚。',
  pill: '今日话题 · 共创',
  cardTitle: '让你的文字被更多人看见',
  cardDesc: '统一的排版、精致的卡片、清晰的分类，为不同类型的内容提供专属舞台。',
  bullets: ['生活日记 · 温暖轻读', '技术专栏 · 深入体系', '诗词笔记 · 意象共鸣'],
}

export const featured = [
  {
    tag: '技术',
    title: '从零搭建个人知识库的结构规划',
    desc: '拆解标签、索引、知识图谱之间的关系，让你的笔记可复用、可生长。',
  },
  {
    tag: '生活',
    title: '凌晨四点的城市，像一杯温茶',
    desc: '记录今日的通勤、光影与呼吸，给忙碌一个温柔出口。',
  },
  {
    tag: '诗词',
    title: '当风穿过竹林：一首小令的由来',
    desc: '拆解意象，分享创作时的心境与节奏，邀请读者再创作。',
  },
  {
    tag: '技术',
    title: '服务稳定性复盘：我们如何止住雪崩',
    desc: '从监控、告警到复盘流程，分享一次真实的系统治理过程。',
  },
]

export const latest = [
  {
    id: 'p1',
    category: '生活',
    title: '把慢生活写成一封信',
    author: '林若安',
    time: '今天 09:30',
    excerpt: '在周末的咖啡馆里，我学会了把情绪拆成小段落，然后轻轻放下。',
    likes: 328,
    comments: 24,
    cover: 'cover-a',
  },
  {
    id: 'p2',
    category: '技术',
    title: '一次缓存穿透问题的修复记录',
    author: '周行',
    time: '昨天 20:15',
    excerpt: '从压测到指标回放，我们用三个拦截点止住了雪崩，过程可复用。',
    likes: 512,
    comments: 61,
    cover: 'cover-b',
  },
  {
    id: 'p3',
    category: '诗词',
    title: '雨后青石小巷的三行诗',
    author: '许澄',
    time: '昨天 10:04',
    excerpt: '把雨写成动词，把青石写成韵脚，在小巷里走一遍就有了答案。',
    likes: 214,
    comments: 12,
    cover: 'cover-c',
  },
]

export const hotTopics = [
  { label: '晨间书写', count: '1.2k' },
  { label: '系统设计', count: '980' },
  { label: '诗意日常', count: '760' },
  { label: '产品复盘', count: '540' },
]

export const salons = [
  { title: '写作松弛感工作坊', time: '周三 20:00' },
  { title: '技术笔记共读会', time: '周六 14:00' },
  { title: '诗词改写实验室', time: '周日 19:30' },
]

export const stats = [
  { value: '32k', label: '生活故事' },
  { value: '8k', label: '技术笔记' },
  { value: '1.6k', label: '诗词创作' },
]

export const tools = [
  { tag: '结构', title: '大纲生成', desc: '用结构化模板快速生成文章框架，适配多种写作风格。' },
  { tag: '灵感', title: '灵感墙', desc: '采集他人的片段、图片、引用，构建专属灵感集。' },
  { tag: '协作', title: '共写模式', desc: '与好友共写一篇长文，讨论区与版本记录自动同步。' },
]

export const columns = [
  { tag: '技术专栏', title: '工程实践与产品思考', desc: '系统设计、前后端实践、代码故事与成长路线图。' },
  { tag: '生活感悟', title: '日常记录与情绪归档', desc: '摄影、生活流、情绪疗愈、长期主义写作。' },
  { tag: '诗词意象', title: '意象联想与句式练习', desc: '传统诗词、现代短句、韵律与节奏的再发现。' },
]

export const categories = [
  { slug: 'tech', label: '技术专栏', desc: '系统设计、性能优化、工程实践与产品思考。' },
  { slug: 'life', label: '生活感悟', desc: '记录日常、城市观察与情绪归档。' },
  { slug: 'poem', label: '诗词意象', desc: '古今诗词、意象练习与语言节奏。' },
  { slug: 'events', label: '创作', desc: '写作计划、主题共创与线上沙龙。' },
  { slug: 'about', label: '关于', desc: '平台愿景、作者生态与写作倡议。' },
]

export const posts = [
  {
    id: 'p1',
    category: 'life',
    title: '把慢生活写成一封信',
    author: '林若安',
    time: '2026-04-07 09:30',
    excerpt: '在周末的咖啡馆里，我学会了把情绪拆成小段落，然后轻轻放下。',
    cover: 'cover-a',
    tags: ['慢生活', '情绪整理', '咖啡馆'],
    content: [
      '我在窗边坐下的时候，城市还没完全醒来。杯子里的咖啡刚好能遮住指尖的寒意。',
      '写作开始之前，我把今天的情绪拆成三件小事：迟到的地铁、午后的光线、朋友的消息。',
      '每一件小事都是一个短句，它们组成了今天最诚实的段落。',
    ],
  },
  {
    id: 'p2',
    category: 'tech',
    title: '一次缓存穿透问题的修复记录',
    author: '周行',
    time: '2026-04-06 20:15',
    excerpt: '从压测到指标回放，我们用三个拦截点止住了雪崩，过程可复用。',
    cover: 'cover-b',
    tags: ['缓存', '性能优化', '复盘'],
    content: [
      '这次故障在凌晨出现，缓存击穿导致 DB 负载迅速升高。',
      '我们把热点 key 做了预热，并在入口做了请求合并，最终恢复了稳定。',
      '复盘后新增了两条规则：热点资源的 TTL 分级，以及熔断降级的统一开关。',
    ],
  },
  {
    id: 'p3',
    category: 'poem',
    title: '雨后青石小巷的三行诗',
    author: '许澄',
    time: '2026-04-06 10:04',
    excerpt: '把雨写成动词，把青石写成韵脚，在小巷里走一遍就有了答案。',
    cover: 'cover-c',
    tags: ['三行诗', '雨后', '意象'],
    content: [
      '雨把青石洗得更深，像把记忆擦亮。',
      '我在巷口停下，听见水滴落在屋檐上的节拍。',
      '三行诗像脚步一样，短，但有回声。',
    ],
  },
  {
    id: 'p4',
    category: 'tech',
    title: '服务稳定性复盘：我们如何止住雪崩',
    author: '许一帆',
    time: '2026-04-05 18:40',
    excerpt: '从监控、告警到复盘流程，分享一次真实的系统治理过程。',
    cover: 'cover-b',
    tags: ['稳定性', '监控', '复盘'],
    content: [
      '稳定性治理不是一次性的，是持续小步快跑的演化。',
      '这次我们补全了告警策略，并把核心链路的可观测指标搬到看板最前面。',
      '最有价值的不是修复方案，而是让团队形成了共识的协作节奏。',
    ],
  },
  {
    id: 'p5',
    category: 'life',
    title: '凌晨四点的城市，像一杯温茶',
    author: '温晴',
    time: '2026-04-04 04:12',
    excerpt: '记录今日的通勤、光影与呼吸，给忙碌一个温柔出口。',
    cover: 'cover-a',
    tags: ['城市', '清晨', '日记'],
    content: [
      '凌晨的街道空得像一张新纸，只有风会写字。',
      '我把今天的疲惫折成纸船，放进路灯的倒影里。',
      '这是一杯温茶，也是一场不必解释的晚安。',
    ],
  },
]
