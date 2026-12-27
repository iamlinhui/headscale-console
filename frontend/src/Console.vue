<script setup>
import { computed, h, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { NAlert, NAvatar, NButton, NDropdown, NIcon, NMenu, NSpin, NTag, useDialog, useMessage } from 'naive-ui'
import { Check, ChevronRight, Globe2, KeyRound, LayoutDashboard, LogOut, Menu, Monitor, Network, Plus, RefreshCw, Route, Search, Server, Settings2, ShieldCheck, Smartphone, Terminal, Users, X } from 'lucide-vue-next'
import { api } from './api'
import { activityLabel, recentDevices } from './overview'
import { demoDevices, demoKeys, demoRoutes, demoUsers, initialPolicy } from './data'
import LoginView from './components/LoginView.vue'
import OverviewPage from './components/OverviewPage.vue'
import DevicesPage from './components/DevicesPage.vue'
import UsersPage from './components/UsersPage.vue'
import RoutesPage from './components/RoutesPage.vue'
import PolicyPage from './components/PolicyPage.vue'
import DnsPage from './components/DnsPage.vue'
import KeysPage from './components/KeysPage.vue'
import SettingsPage from './components/SettingsPage.vue'
import DeviceDrawer from './components/DeviceDrawer.vue'
import ConsoleModals from './components/ConsoleModals.vue'

const message = useMessage()
const dialog = useDialog()

const session = ref(null)
const booting = ref(true)
const bootError = ref('')
const loginBusy = ref(false)
const loginError = ref('')
const loginForm = reactive({ username: '', password: '', captcha: '' })
const captchaChallenge = ref(null)
const captchaBusy = ref(false)
const captchaError = ref('')
let captchaSequence = 0

async function refreshCaptcha() {
  const sequence = ++captchaSequence
  captchaBusy.value = true
  captchaError.value = ''
  captchaChallenge.value = null
  loginForm.captcha = ''
  try {
    const challenge = await api('/auth/captcha', { method: 'POST', body: {} })
    if (sequence === captchaSequence) captchaChallenge.value = challenge
  } catch (e) {
    if (sequence === captchaSequence) {
      captchaError.value =
        e.status === 429
          ? '换图过于频繁，请稍后再试。'
          : e.status === 403
            ? '访问地址与后端 server.origin 不一致，请检查配置并重启后端。'
            : e.status === 0 || e.status === 502
              ? '无法连接后端，请确认 Go 服务已在 3080 启动。'
              : e.status === 404
                ? '当前后端不支持验证码接口，请停止旧版本并启动最新 Go 服务。'
                : '验证码服务暂时不可用，点击重试。'
    }
  } finally {
    if (sequence === captchaSequence) captchaBusy.value = false
  }
}

const viewportWidth = ref(window.innerWidth)
const isMobile = computed(() => viewportWidth.value <= 720)
function resizeViewport() {
  viewportWidth.value = window.innerWidth
}

const page = ref('overview')
const mobileMenu = ref(false)
const sidebarCollapsed = ref(false)
const menuCollapsed = computed(() => sidebarCollapsed.value && !isMobile.value)

const connection = ref({
  url: '',
  publicUrl: '',
  mode: 'live',
  configured: false,
  apiKeyConfigured: false,
  connected: false,
  version: '',
  policyMode: 'unknown',
  capabilities: {}
})

const nav = [
  { key: 'overview', label: '概览', icon: LayoutDashboard },
  { key: 'devices', label: '设备', icon: Monitor },
  { key: 'users', label: '用户', icon: Users },
  { key: 'routes', label: '路由', icon: Route },
  { key: 'policy', label: '访问策略', icon: ShieldCheck },
  { key: 'dns', label: 'DNS', icon: Globe2 },
  { key: 'keys', label: '认证密钥', icon: KeyRound },
  { key: 'settings', label: '设置', icon: Settings2 }
]
const current = computed(() => nav.find(n => n.key === page.value))
const navOptions = computed(() =>
  nav.map(n => ({
    label: n.label,
    key: n.key,
    icon: () => h(NIcon, null, { default: () => h(n.icon, { size: 18 }) })
  }))
)

const devices = ref([])
const users = ref([])
const routes = ref([])
const keys = ref([])

const isDemo = computed(() => connection.value.mode === 'demo')
const state = reactive(
  Object.fromEntries(
    ['connection', 'devices', 'users', 'routes', 'keys', 'policy', 'dns'].map(k => [
      k,
      { loading: false, error: '', loaded: false }
    ])
  )
)

const policy = ref('')
const savedPolicy = ref('')
const policyTab = ref('rules')
const policyError = ref('')
const policyInfo = reactive({ revision: '', writable: false, mode: 'unknown' })

const dns = reactive({ magic: false, domain: '', servers: '', override: false })
const dnsRevision = ref('')
const dnsWritable = ref(false)
const dnsRestart = ref(false)
const dnsPreview = ref(null)

const canWrite = computed(
  () => isDemo.value || (state.connection.loaded && connection.value.connected === true && connection.value.capabilities?.write === true)
)
const canKeys = computed(() => isDemo.value || (canWrite.value && connection.value.capabilities?.keys === true))
const canRegister = computed(() => isDemo.value || (canWrite.value && connection.value.capabilities?.register === true))
const canPolicyCheck = computed(
  () => isDemo.value || (state.connection.loaded && state.policy.loaded && connection.value.connected === true && connection.value.capabilities?.policyCheck === true)
)
const canPolicyWrite = computed(
  () =>
    isDemo.value ||
    (state.connection.loaded &&
      state.policy.loaded &&
      connection.value.connected === true &&
      policyInfo.writable &&
      connection.value.policyMode === 'database' &&
      connection.value.capabilities?.policyWrite === true)
)
const canDns = computed(() => isDemo.value || (state.dns.loaded && dnsWritable.value))

const pageResources = {
  overview: ['devices', 'users', 'routes'],
  devices: ['devices', 'users'],
  users: ['users', 'devices'],
  routes: ['routes', 'devices'],
  keys: ['keys', 'users'],
  policy: ['policy'],
  dns: ['dns'],
  settings: []
}
const pageErrors = computed(() =>
  [state.connection.error, ...(pageResources[page.value] || []).map(k => state[k].error)].filter(Boolean)
)
const pageLoading = computed(
  () => state.connection.loading || (pageResources[page.value] || []).some(k => state[k].loading)
)

const modal = ref('')
const selected = ref(null)
const drawer = ref(false)
const editMode = ref(false)
const actionBusy = ref(false)
const newKey = ref('')
const newKeyCommand = ref('')

let resourceEpoch = 0
let connectionSequence = 0

function clearSession() {
  resourceEpoch++
  session.value = null
  drawer.value = false
  selected.value = null
  modal.value = ''
  newKey.value = ''
  newKeyCommand.value = ''
  devices.value = []
  users.value = []
  routes.value = []
  keys.value = []
  policy.value = ''
  savedPolicy.value = ''
  policyError.value = ''
  dnsRevision.value = ''
  Object.assign(dns, { magic: false, domain: '', servers: '', override: false })
  Object.values(state).forEach(x => Object.assign(x, { loaded: false, error: '', loading: false }))
  refreshCaptcha()
}

async function request(path, options = {}) {
  try {
    return await api(path, {
      ...options,
      ...(options.method && options.method !== 'GET' ? { csrf: session.value?.csrfToken } : {})
    })
  } catch (e) {
    if (e.status === 401) {
      clearSession()
      message.warning('会话已过期，请重新登录。')
    }
    throw e
  }
}

function explain(e) {
  if (e.message === 'policy_file_unavailable') {
    return 'file 策略无法读取：请核对 Headscale 的 policy.path，当前提供的配置为空。Web 发布需要 database 模式，迁移前请先备份。'
  }
  if (e.message === 'configuration_not_configured') {
    return 'DNS 尚未接入配置文件：请只读挂载当前 Headscale 配置，并设置管理端 configuration.path。'
  }
  if (e.message === 'policy_read_only') {
    return '当前策略为只读；发布需要支持版本与 database 策略模式。'
  }
  if (e.status === 409) return '数据已被其他操作修改，请刷新后重试。'
  if (e.status === 502) return 'Headscale 请求失败，请检查连接、管理 Key 或服务状态。'
  if (e.status === 503) return '此能力尚未配置或当前服务不可用。'
  if (e.status === 403) return '当前配置或版本不允许此操作。'
  if (e.detail) return `${e.detail}`
  return e.status === 0 ? '无法连接控制台后端。' : `请求失败：${e.message}`
}

function loadDemo() {
  devices.value = structuredClone(demoDevices).map(d => ({
    ...d,
    id: String(d.id),
    online: d.online,
    tags: d.tags || [],
    approvedRoutes: [],
    servingRoutes: []
  }))
  users.value = structuredClone(demoUsers).map(u => ({ ...u, id: String(u.id) }))
  routes.value = structuredClone(demoRoutes).map(r => ({
    ...r,
    id: String(r.id),
    nodeId: String(r.nodeId),
    serving: null
  }))
  keys.value = structuredClone(demoKeys).map(k => ({ ...k, id: String(k.id), tags: k.tags || [] }))
  policy.value = initialPolicy
  savedPolicy.value = initialPolicy
  policyError.value = ''
  Object.assign(dns, {
    magic: true,
    domain: 'mesh.acme.internal',
    servers: '1.1.1.1\n8.8.8.8',
    override: false
  })
  Object.keys(state).forEach(k => Object.assign(state[k], { loaded: true, error: '', loading: false }))
  policyInfo.writable = true
  dnsWritable.value = true
}

async function loadConnection() {
  const epoch = resourceEpoch
  const sequence = ++connectionSequence
  state.connection.loading = true
  state.connection.error = ''
  try {
    const result = await request('/connection')
    if (epoch !== resourceEpoch || sequence !== connectionSequence) return
    connection.value = result
    state.connection.loaded = true
    if (isDemo.value) loadDemo()
  } catch (e) {
    if (epoch === resourceEpoch && sequence === connectionSequence) {
      state.connection.loaded = false
      state.connection.error = explain(e)
    }
  } finally {
    if (epoch === resourceEpoch && sequence === connectionSequence) state.connection.loading = false
  }
}

async function loadResource(k, force = false) {
  if (isDemo.value || state[k].loading || (state[k].loaded && !force)) return
  const epoch = resourceEpoch
  state[k].loading = true
  state[k].error = ''
  try {
    const data = await request(k === 'dns' ? '/config/dns' : `/${k}`)
    if (epoch !== resourceEpoch) return
    if (k === 'policy') {
      policy.value = data.policy || ''
      savedPolicy.value = policy.value
      policyError.value = ''
      Object.assign(policyInfo, { revision: data.revision || '', writable: data.writable === true, mode: data.mode })
    } else if (k === 'dns') {
      Object.assign(dns, {
        magic: data.dns.magic,
        domain: data.dns.domain,
        servers: (data.dns.servers || []).join('\n'),
        override: data.dns.override
      })
      dnsRevision.value = data.revision
      dnsWritable.value = data.writable === true
      dnsRestart.value = data.requiresRestart === true
    } else {
      ;({ devices, users, routes, keys }[k]).value = data[k] || []
    }
    state[k].loaded = true
  } catch (e) {
    if (epoch !== resourceEpoch) return
    state[k].loaded = false
    state[k].error = explain(e)
    if (k === 'dns') dnsWritable.value = false
  } finally {
    if (epoch === resourceEpoch) state[k].loading = false
  }
}

async function loadPage(force = false) {
  await Promise.all((pageResources[page.value] || []).map(k => loadResource(k, force)))
}

async function restore() {
  booting.value = true
  bootError.value = ''
  try {
    session.value = await api('/auth/session')
  } catch (e) {
    session.value = null
    if (e.status !== 401) bootError.value = '控制台服务暂时不可用，请检查后端配置。'
  } finally {
    booting.value = false
  }
  if (session.value) {
    await loadConnection()
    await loadPage()
  } else {
    await refreshCaptcha()
  }
}

async function login() {
  if (!loginForm.username.trim() || !loginForm.password) {
    loginError.value = '请输入账号和密码。'
    return
  }
  if (!captchaChallenge.value || !loginForm.captcha.trim()) {
    loginError.value = '请输入图形验证码。'
    return
  }
  if (Date.parse(captchaChallenge.value.expiresAt) <= Date.now()) {
    loginError.value = '验证码已过期，请输入新验证码。'
    await refreshCaptcha()
    return
  }
  loginBusy.value = true
  loginError.value = ''
  try {
    session.value = await api('/auth/login', {
      method: 'POST',
      body: {
        username: loginForm.username.trim(),
        password: loginForm.password,
        captchaId: captchaChallenge.value.captchaId,
        captcha: loginForm.captcha.trim()
      }
    })
    loginForm.password = ''
    loginForm.captcha = ''
    captchaChallenge.value = null
    page.value = 'overview'
    await loadConnection()
    await loadPage()
    message.success('已安全登录控制台')
  } catch (e) {
    session.value = null
    loginError.value =
      e.status === 429
        ? '尝试过于频繁，请稍后再试。'
        : e.status === 401
          ? '账号或密码错误，请重试。'
          : e.status === 400 && e.message === 'invalid_captcha'
            ? '验证码错误或已失效，请输入新验证码。'
            : '无法完成登录，请检查后端连接。'
    await refreshCaptcha()
  } finally {
    loginBusy.value = false
  }
}

async function logout() {
  try {
    await request('/auth/logout', { method: 'POST' })
    clearSession()
    message.success('已退出登录')
  } catch (e) {
    if (e.status !== 401) message.error(explain(e))
  }
}

function navigate(value) {
  page.value = value
  mobileMenu.value = false
  window.scrollTo({ top: 0 })
  loadPage()
}

async function refresh() {
  await loadConnection()
  await loadPage(true)
}

const query = ref('')
const osFilter = ref(null)
const deviceTab = ref('all')
const osOptions = ['Linux', 'macOS', 'Windows', 'iOS', 'Unknown'].map(value => ({
  label: value === 'Unknown' ? '未采集' : value,
  value
}))
const onlineCount = computed(() => devices.value.filter(d => d.online === true).length)
const offlineCount = computed(() => devices.value.filter(d => d.online === false).length)
const unknownCount = computed(() => devices.value.filter(d => d.online !== true && d.online !== false).length)
const overviewDevices = computed(() => recentDevices(devices.value))
const onlinePercent = computed(() =>
  devices.value.length ? Math.round((onlineCount.value / devices.value.length) * 100) : 0
)

function viewDeviceStatus(status) {
  deviceTab.value = status
  query.value = ''
  osFilter.value = null
  navigate('devices')
}

const expiryMs = d => (d.expiry === '已过期' ? 0 : Date.parse(d.expiry || ''))
const isExpired = d => Number.isFinite(expiryMs(d)) && expiryMs(d) <= Date.now()
const attention = computed(() =>
  devices.value.filter(d => Number.isFinite(expiryMs(d)) && expiryMs(d) <= Date.now() + 7 * 86400000)
)
const pendingRoutes = computed(() => routes.value.filter(r => !r.approved))

function dateLabel(value) {
  if (!value) return '未采集'
  if (['永不过期', '刚刚', '已过期'].includes(value)) return value
  const n = Date.parse(value)
  return Number.isFinite(n) ? new Date(n).toLocaleString('zh-CN', { hour12: false }) : value
}

function expiryLabel(d) {
  if (!d.expiry) return '不设过期'
  if (isExpired(d)) return '已过期'
  const n = expiryMs(d)
  if (Number.isFinite(n) && n <= Date.now() + 7 * 86400000) {
    return `${Math.max(1, Math.ceil((n - Date.now()) / 86400000))} 天后到期`
  }
  return dateLabel(d.expiry)
}

const metricValue = (k, v) => (state[k].loaded ? v : '—')
const filteredDevices = computed(() =>
  devices.value.filter(
    d =>
      `${d.name} ${d.ip} ${d.owner} ${(d.tags || []).join(' ')}`
        .toLowerCase()
        .includes(query.value.toLowerCase()) &&
      (deviceTab.value === 'all' ||
        (deviceTab.value === 'online' && d.online === true) ||
        (deviceTab.value === 'offline' && d.online === false) ||
        (deviceTab.value === 'attention' && attention.value.includes(d))) &&
      (!osFilter.value || d.platform === osFilter.value)
  )
)

const deviceIcon = d => (d.platform === 'iOS' ? Smartphone : d.platform === 'Linux' ? Server : Monitor)
const statusNode = online =>
  h('span', { class: `online-status ${online === true ? '' : 'offline'}` }, [
    h('i'),
    online === true ? '在线' : online === false ? '离线' : '未采集'
  ])
const tagNode = (text, type = 'default') => h(NTag, { size: 'small', bordered: false, type }, { default: () => text })

const deviceColumns = computed(() => [
  {
    title: '设备',
    key: 'name',
    minWidth: 226,
    render: d =>
      h('div', { class: 'device-cell' }, [
        h('span', { class: 'device-symbol' }, [h(deviceIcon(d), { size: 17 })]),
        h('div', [
          h('button', { class: 'device-link', onClick: () => openDevice(d) }, d.name),
          h('small', d.os || '系统未采集')
        ])
      ])
  },
  { title: '状态', key: 'online', width: 100, render: d => statusNode(d.online) },
  { title: 'IP 地址', key: 'ip', width: 142, render: d => h('span', { class: 'mono' }, d.ip || '—') },
  { title: '所属用户', key: 'owner', minWidth: 155 },
  {
    title: '标签',
    key: 'tags',
    minWidth: 148,
    render: d => (d.tags?.length ? h('div', { class: 'tags' }, d.tags.map(t => tagNode(`tag:${t}`))) : '—')
  },
  {
    title: '节点过期',
    key: 'expiry',
    width: 140,
    render: d => (isExpired(d) ? tagNode('已过期', 'error') : expiryLabel(d))
  },
  {
    title: '',
    key: 'action',
    width: 44,
    render: d =>
      h(NButton, { text: true, 'aria-label': `查看 ${d.name}`, onClick: () => openDevice(d) }, { default: () => h(ChevronRight, { size: 16 }) })
  }
])

const overviewColumns = computed(() => [
  ...deviceColumns.value.filter(c => !['expiry', 'action'].includes(c.key)),
  { title: '最近活跃', key: 'last', minWidth: 160, render: d => activityLabel(d, dateLabel) },
  deviceColumns.value.at(-1)
])

const pagination = { pageSize: 10 }
const rowProps = d => ({ onDblclick: () => openDevice(d) })

const editForm = reactive({ name: '', tags: [] })
function openDevice(d) {
  if (!d) return
  selected.value = d
  editMode.value = false
  drawer.value = true
}
function beginEdit() {
  editForm.name = selected.value.name
  editForm.tags = [...(selected.value.tags || [])]
  editMode.value = true
}
async function saveDevice() {
  if (!canWrite.value || actionBusy.value) return
  if (!/^[a-zA-Z0-9][a-zA-Z0-9-]{0,62}$/.test(editForm.name) || !editForm.tags.every(t => /^[a-zA-Z0-9-]+$/.test(t))) {
    message.warning('名称和标签只能包含字母、数字或连字符。')
    return
  }
  const d = selected.value
  if (isDemo.value) {
    Object.assign(d, { name: editForm.name, tags: [...editForm.tags] })
    editMode.value = false
    message.success('设备已更新（演示）')
    return
  }
  actionBusy.value = true
  let changed = false
  try {
    if (d.name !== editForm.name) {
      await request(`/devices/${encodeURIComponent(d.id)}/rename`, { method: 'POST', body: { name: editForm.name } })
      changed = true
    }
    if (JSON.stringify(d.tags) !== JSON.stringify(editForm.tags)) {
      await request(`/devices/${encodeURIComponent(d.id)}/tags`, {
        method: 'POST',
        body: { tags: editForm.tags.map(t => `tag:${t}`) }
      })
      changed = true
    }
    editMode.value = false
    message.success('设备已更新')
  } catch (e) {
    message.error((changed ? '部分修改已生效；名称与标签不是原子操作。' : '') + explain(e))
  } finally {
    await loadResource('devices', true)
    selected.value = devices.value.find(x => x.id === d.id) || null
    actionBusy.value = false
  }
}

function expireDevice() {
  const d = selected.value
  dialog.warning({
    title: '使节点立即过期？',
    content: `${d.name} 将需要重新认证，可能中断正在进行的访问。`,
    positiveText: '确认过期',
    negativeText: '取消',
    onPositiveClick: async () => {
      if (isDemo.value) {
        d.expiry = '已过期'
        message.success('已模拟节点过期')
        return
      }
      try {
        await request(`/devices/${encodeURIComponent(d.id)}/expire`, { method: 'POST', body: {} })
        await loadResource('devices', true)
        selected.value = devices.value.find(x => x.id === d.id) || null
        message.success('节点已过期')
      } catch (e) {
        message.error(explain(e))
      }
    }
  })
}

function deleteDevice() {
  const d = selected.value
  dialog.warning({
    title: '删除设备？',
    content: `将从控制平面移除 ${d.name}。此操作不可撤销。`,
    positiveText: '确认删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        if (isDemo.value) devices.value = devices.value.filter(x => x.id !== d.id)
        else {
          await request(`/devices/${encodeURIComponent(d.id)}`, { method: 'DELETE' })
          await loadResource('devices', true)
        }
        drawer.value = false
        selected.value = null
        message.success('设备已删除')
      } catch (e) {
        message.error(explain(e))
      }
    }
  })
}

async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    message.success('已复制')
  } catch {
    message.warning('浏览器限制了复制，请手动选择文本复制。')
  }
}

const joinOwner = ref('')
const registrationAuthID = ref('')
const joinOwnerLabel = computed(() => users.value.find(u => u.id === joinOwner.value)?.name || '')
const userOptions = computed(() => users.value.map(u => ({ label: u.name, value: u.id })))

function addDevice() {
  if (!canRegister.value) return
  registrationAuthID.value = ''
  joinOwner.value = users.value[0]?.id || ''
  modal.value = 'join'
}

function registerDevice() {
  if (!canRegister.value || actionBusy.value) return
  const authId = registrationAuthID.value.trim()
  const userId = joinOwner.value
  const username = joinOwnerLabel.value
  if (!userId || !/^hskey-authreq-[A-Za-z0-9_-]{8,256}$/.test(authId)) {
    message.warning('请选择用户，并粘贴完整 hskey-authreq- 开头的 Auth ID。')
    return
  }
  dialog.warning({
    title: '确认注册设备？',
    content: `将此待注册设备归属到 ${username}。请确认请求来自可信设备。`,
    positiveText: '确认注册',
    negativeText: '取消',
    onPositiveClick: async () => {
      actionBusy.value = true
      try {
        if (isDemo.value) {
          message.info('演示模式不批准真实注册请求。')
          modal.value = ''
          return
        }
        const result = await request('/devices/register', { method: 'POST', body: { authId, userId } })
        registrationAuthID.value = ''
        modal.value = ''
        await Promise.all([loadResource('devices', true), loadResource('users', true)])
        navigate('devices')
        if (result.device) openDevice(result.device)
        message.success('设备已注册，请返回客户端确认连接')
      } catch (e) {
        message.error(
          e.message === 'registration_failed'
            ? '注册未完成，请确认 Auth ID 未过期、未使用且属于当前 Headscale，用户拥有所需标签权限。'
            : explain(e)
        )
      } finally {
        actionBusy.value = false
      }
    }
  })
}

function approveRoute(r) {
  dialog.warning({
    title: r.approved ? '撤销路由批准？' : '批准这条路由？',
    content: `${r.cidr}。批准不等于策略放行或实际可达。`,
    positiveText: r.approved ? '撤销批准' : '确认批准',
    negativeText: '取消',
    onPositiveClick: async () => {
      if (isDemo.value) {
        const target = routes.value.find(x => x.nodeId === r.nodeId && x.cidr === r.cidr)
        if (target) target.approved = !target.approved
        message.success('审批状态已更新（演示）')
        return
      }
      const d = devices.value.find(x => x.id === r.nodeId)
      const expected = [
        ...(d?.approvedRoutes || routes.value.filter(x => x.nodeId === r.nodeId && x.approved).map(x => x.cidr))
      ]
      const next = r.approved ? expected.filter(c => c !== r.cidr) : [...new Set([...expected, r.cidr])]
      try {
        await request(`/routes/${encodeURIComponent(r.nodeId)}`, {
          method: 'POST',
          body: { routes: next, expectedRoutes: expected }
        })
        await Promise.all([loadResource('routes', true), loadResource('devices', true)])
        if (selected.value?.id === r.nodeId) {
          selected.value = devices.value.find(x => x.id === r.nodeId) || selected.value
        }
        message.success('路由审批已更新')
      } catch (e) {
        await Promise.all([loadResource('routes', true), loadResource('devices', true)])
        message.error(explain(e))
      }
    }
  })
}

const routeColumns = [
  {
    title: '宣告子网',
    key: 'cidr',
    minWidth: 205,
    render: r => h('div', [h('strong', { class: 'mono route-cidr' }, r.cidr), h('small', { class: 'cell-sub' }, r.description)])
  },
  {
    title: '宣告设备',
    key: 'nodeId',
    minWidth: 208,
    render: r =>
      h('button', { class: 'device-link', onClick: () => openDevice(devices.value.find(d => d.id === r.nodeId)) }, devices.value.find(d => d.id === r.nodeId)?.name || r.nodeId)
  },
  { title: '设备状态', key: 'online', width: 114, render: r => statusNode(devices.value.find(d => d.id === r.nodeId)?.online) },
  { title: '审批状态', key: 'approved', width: 130, render: r => tagNode(r.approved ? '已批准' : '待审批', r.approved ? 'info' : 'warning') },
  { title: '正在服务', key: 'serving', width: 125, render: r => (r.serving === null ? '未采集' : r.serving ? '正在服务' : '未服务') },
  {
    title: '',
    key: 'action',
    width: 128,
    render: r =>
      h(
        NButton,
        { size: 'small', disabled: !canWrite.value, type: r.approved ? 'default' : 'primary', onClick: () => approveRoute(r) },
        { default: () => (r.approved ? '撤销批准' : '批准路由') }
      )
  }
]

const grants = computed(() => {
  try {
    const p = JSON.parse(policy.value)
    return Array.isArray(p.grants) ? p.grants : Array.isArray(p.acls) ? null : []
  } catch {
    return null
  }
})
const policyDirty = computed(() => policy.value !== savedPolicy.value)

async function validatePolicy() {
  policyError.value = ''
  if (isDemo.value) {
    try {
      const p = JSON.parse(policy.value)
      if (!Array.isArray(p.grants)) throw Error('缺少 grants')
      message.success('JSON 与原型结构检查通过。')
      return true
    } catch (e) {
      policyError.value = `格式检查未通过：${e.message}`
      message.error(policyError.value)
      return false
    }
  }
  try {
    await request('/policy/check', { method: 'POST', body: { policy: policy.value } })
    message.success('服务端策略校验通过')
    return true
  } catch (e) {
    policyError.value = e.detail ? `策略校验未通过：${e.detail}` : explain(e)
    message.error(policyError.value)
    return false
  }
}

function savePolicy() {
  if (!canPolicyWrite.value) return
  dialog.warning({
    title: isDemo.value ? '保存策略草稿' : '发布访问策略？',
    content: isDemo.value ? '仅保留当前演示草稿。' : '将发布到 Headscale，可能改变设备访问权限。请核对变更预览。',
    positiveText: isDemo.value ? '保存演示草稿' : '确认发布',
    negativeText: '返回编辑',
    onPositiveClick: async () => {
      if (isDemo.value) {
        if (await validatePolicy()) savedPolicy.value = policy.value
        return
      }
      try {
        const r = await request('/policy', { method: 'PUT', body: { policy: policy.value, revision: policyInfo.revision } })
        savedPolicy.value = policy.value
        policyInfo.revision = r.revision || policyInfo.revision
        policyError.value = ''
        await loadResource('policy', true)
        message.success('策略已发布')
      } catch (e) {
        policyError.value = e.detail ? `策略校验未通过：${e.detail}` : explain(e)
        message.error(policyError.value)
        if (e.status === 409) message.warning('草稿未丢弃，请复制草稿后刷新服务器版本。')
      }
    }
  })
}

async function saveDns() {
  if (!canDns.value) return
  if (isDemo.value) {
    message.success('DNS 演示草稿已保存')
    return
  }
  actionBusy.value = true
  try {
    dnsPreview.value = await request('/config/dns/preview', {
      method: 'POST',
      body: {
        dns: {
          magic: dns.magic,
          domain: dns.domain,
          servers: dns.servers.split('\n').map(x => x.trim()).filter(Boolean),
          override: dns.override
        },
        revision: dnsRevision.value
      }
    })
    modal.value = 'dns-confirm'
  } catch (e) {
    message.error(explain(e))
  } finally {
    actionBusy.value = false
  }
}

async function applyDns() {
  if (!dnsPreview.value) return
  actionBusy.value = true
  try {
    await request('/config/dns/apply', {
      method: 'POST',
      body: { token: dnsPreview.value.token, confirmed: true }
    })
    modal.value = ''
    await loadResource('dns', true)
    message.success('DNS 配置已应用')
  } catch (e) {
    message.error(explain(e))
    await loadResource('dns', true)
  } finally {
    actionBusy.value = false
  }
}

const keyForm = reactive({ name: '', owner: '', ttl: 7, reusable: false, ephemeral: false, tags: [] })
function createKey() {
  if (!canKeys.value) return
  Object.assign(keyForm, { name: '', owner: users.value[0]?.id || '', ttl: 7, reusable: false, ephemeral: false, tags: [] })
  newKey.value = ''
  newKeyCommand.value = ''
  modal.value = 'key'
}

async function generateKey() {
  if (!keyForm.owner) {
    message.warning('请选择所属用户。')
    return
  }
  if (!keyForm.tags.every(t => /^[a-zA-Z0-9-]+$/.test(t))) {
    message.warning('标签只能包含字母、数字或连字符。')
    return
  }
  actionBusy.value = true
  try {
    if (isDemo.value) {
      newKey.value = `DEMO_INVALID_${crypto.getRandomValues(new Uint32Array(2)).join('_')}`
      newKeyCommand.value = `tailscale up --login-server='https://headscale.example.com' --authkey='${newKey.value}'`
      keys.value.unshift({
        id: String(Date.now()),
        name: keyForm.name.trim() || `预授权密钥 #${keys.value.length + 1}`,
        prefix: `•••• ${newKey.value.slice(-4)}`,
        owner: users.value.find(u => u.id === keyForm.owner)?.name,
        reusable: keyForm.reusable,
        ephemeral: keyForm.ephemeral,
        tags: [...keyForm.tags],
        expiry: new Date(Date.now() + keyForm.ttl * 86400000).toISOString(),
        status: '有效'
      })
    } else {
      const r = await request('/keys', {
        method: 'POST',
        body: {
          userId: keyForm.owner,
          name: keyForm.name.trim(),
          ttlDays: keyForm.ttl,
          reusable: keyForm.reusable,
          ephemeral: keyForm.ephemeral,
          tags: keyForm.tags.map(t => `tag:${t}`)
        }
      })
      newKey.value = r.key
      newKeyCommand.value = r.command || ''
      await loadResource('keys', true)
    }
    modal.value = 'key-result'
  } catch (e) {
    message.error(explain(e))
  } finally {
    actionBusy.value = false
  }
}

function revokeKey(k) {
  dialog.warning({
    title: '撤销这枚密钥？',
    content: '阻止新的设备接入，不会删除已接入设备。',
    positiveText: '确认撤销',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        if (isDemo.value) k.status = '已撤销'
        else {
          await request(`/keys/${encodeURIComponent(k.id)}/expire`, { method: 'POST', body: {} })
          await loadResource('keys', true)
        }
        message.success('密钥已撤销')
      } catch (e) {
        message.error(explain(e))
      }
    }
  })
}

const keyColumns = [
  {
    title: '用途 / 密钥',
    key: 'name',
    minWidth: 235,
    render: k =>
      h('div', [
        h('strong', { class: 'table-strong' }, k.name),
        h('small', { class: 'cell-sub mono' }, k.prefix)
      ])
  },
  { title: '所属用户', key: 'owner', minWidth: 150 },
  {
    title: '标签',
    key: 'tags',
    minWidth: 130,
    render: k => (k.tags?.length ? h('div', { class: 'tags' }, k.tags.map(t => tagNode(`tag:${t}`))) : '—')
  },
  {
    title: '使用方式',
    key: 'reusable',
    width: 130,
    render: k => tagNode(k.reusable ? '可重复使用' : '单次使用')
  },
  { title: '有效至', key: 'expiry', width: 145, render: k => dateLabel(k.expiry) },
  {
    title: '状态',
    key: 'status',
    width: 96,
    render: k => tagNode(k.status, k.status === '有效' ? 'info' : 'default')
  },
  {
    title: '',
    key: 'action',
    width: 80,
    render: k =>
      k.status === '有效'
        ? h(NButton, { size: 'small', disabled: !canKeys.value, tertiary: true, type: 'error', onClick: () => revokeKey(k) }, { default: () => '撤销' })
        : '—'
  }
]

const userForm = reactive({ name: '', email: '' })
const renameUserForm = reactive({ id: '', oldName: '', name: '' })

function createUser() {
  if (!canWrite.value) return
  userForm.name = ''
  userForm.email = ''
  modal.value = 'user'
}

async function saveUser() {
  const name = userForm.name.trim()
  const email = userForm.email.trim()
  if (!/^[a-zA-Z0-9][a-zA-Z0-9._-]{0,62}$/.test(name)) {
    message.warning('用户名称须以字母或数字开头，仅包含字母、数字、点、下划线或连字符。')
    return
  }
  if (email && !/^\S+@\S+\.\S+$/.test(email)) {
    message.warning('请填写有效的邮箱地址，或留空。')
    return
  }
  actionBusy.value = true
  try {
    if (isDemo.value) {
      users.value.push({ id: String(Date.now()), name, email, initial: name.slice(0, 2).toUpperCase() })
    } else {
      await request('/users', { method: 'POST', body: { name, email } })
      await loadResource('users', true)
    }
    modal.value = ''
    message.success('用户已创建')
  } catch (e) {
    message.error(explain(e))
  } finally {
    actionBusy.value = false
  }
}

function openRenameUser(u) {
  if (!canWrite.value) return
  renameUserForm.id = u.id
  renameUserForm.oldName = u.name
  renameUserForm.name = u.name
  modal.value = 'rename-user'
}

async function submitRenameUser() {
  const name = renameUserForm.name.trim()
  if (!/^[a-zA-Z0-9][a-zA-Z0-9._-]{0,62}$/.test(name)) {
    message.warning('用户名称须以字母或数字开头，仅包含字母、数字、点、下划线或连字符。')
    return
  }
  if (name === renameUserForm.oldName) {
    modal.value = ''
    return
  }
  actionBusy.value = true
  try {
    if (isDemo.value) {
      const target = users.value.find(u => u.id === renameUserForm.id)
      if (target) {
        devices.value.forEach(d => {
          if (d.owner === target.name) d.owner = name
        })
        target.name = name
        target.initial = name.slice(0, 2).toUpperCase()
      }
    } else {
      await request(`/users/${encodeURIComponent(renameUserForm.id)}/rename`, { method: 'POST', body: { name } })
      await Promise.all([loadResource('users', true), loadResource('devices', true)])
    }
    modal.value = ''
    message.success('用户已重命名')
  } catch (e) {
    message.error(explain(e))
  } finally {
    actionBusy.value = false
  }
}

function deleteUser(u) {
  if (!canWrite.value) return
  dialog.warning({
    title: '删除用户？',
    content: `将从控制平面移除用户 ${u.name}。如该用户下仍存在设备，Headscale 会拒绝删除。`,
    positiveText: '确认删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        if (isDemo.value) users.value = users.value.filter(x => x.id !== u.id)
        else {
          await request(`/users/${encodeURIComponent(u.id)}`, { method: 'DELETE' })
          await loadResource('users', true)
        }
        message.success('用户已删除')
      } catch (e) {
        message.error(explain(e))
      }
    }
  })
}

function showUserDevices(u) {
  query.value = u.name
  deviceTab.value = 'all'
  osFilter.value = null
  navigate('devices')
}

function quickSearch() {
  if (!session.value) return
  query.value = ''
  navigate('devices')
  setTimeout(() => document.querySelector('[data-testid=device-search] input')?.focus(), 50)
}

function shortcut(e) {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    quickSearch()
  }
}

let expiryTimer
watch(session, value => {
  clearTimeout(expiryTimer)
  if (value?.expiresAt) {
    expiryTimer = setTimeout(() => {
      clearSession()
      message.warning('会话已过期，请重新登录。')
    }, Math.max(0, Date.parse(value.expiresAt) - Date.now()))
  }
})

watch(modal, value => {
  if (value !== 'key-result') {
    newKey.value = ''
    newKeyCommand.value = ''
  }
  if (value !== 'join') registrationAuthID.value = ''
  if (value !== 'dns-confirm') dnsPreview.value = null
})

onMounted(() => {
  restore()
  document.addEventListener('keydown', shortcut)
  window.addEventListener('resize', resizeViewport)
})
onUnmounted(() => {
  clearTimeout(expiryTimer)
  document.removeEventListener('keydown', shortcut)
  window.removeEventListener('resize', resizeViewport)
})
</script>

<template>
  <div v-if="booting" class="boot-screen">
    <n-spin size="large" />
    <p>正在验证控制台会话</p>
  </div>

  <LoginView
    v-else-if="!session"
    :login-form="loginForm"
    :boot-error="bootError"
    :login-busy="loginBusy"
    :login-error="loginError"
    :captcha-challenge="captchaChallenge"
    :captcha-busy="captchaBusy"
    :captcha-error="captchaError"
    @login="login"
    @restore="restore"
    @refresh-captcha="refreshCaptcha"
  />

  <div v-else class="console-shell" :class="{ 'sidebar-collapsed': menuCollapsed }">
    <aside class="sidebar" :class="{ open: mobileMenu }">
      <div class="sidebar-header">
        <a href="#" class="brand headscale-brand" @click.prevent="navigate('overview')" aria-label="Headscale Console">
          <span class="brand-symbol"><Network :size="24" /></span>
          <span v-if="!menuCollapsed">Headscale</span>
        </a>
        <n-button text class="mobile-close" aria-label="关闭导航" @click="mobileMenu = false">
          <X :size="17" />
        </n-button>
      </div>
      <n-menu
        :value="page"
        :options="navOptions"
        :collapsed="menuCollapsed"
        :collapsed-width="72"
        :collapsed-icon-size="20"
        @update:value="navigate"
      />
      <div class="sidebar-bottom">
        <n-dropdown :options="[{ label: '退出登录', key: 'logout', icon: () => h(LogOut, { size: 16 }) }]" @select="logout" trigger="click">
          <button class="account-button" aria-label="账号菜单">
            <n-avatar :size="32" color="#E9EDFA" text-color="#30498E">
              {{ (session.username || session.user?.username || 'AD').slice(0, 2).toUpperCase() }}
            </n-avatar>
            <div v-if="!menuCollapsed">
              <strong>{{ session.username || session.user?.username || 'admin' }}</strong>
              <small>管理员</small>
            </div>
            <ChevronRight v-if="!menuCollapsed" :size="15" />
          </button>
        </n-dropdown>
      </div>
    </aside>

    <div v-if="mobileMenu" class="mobile-backdrop" @click="mobileMenu = false"></div>

    <div class="main-shell">
      <header class="topbar">
        <div class="topbar-location">
          <n-button text class="mobile-trigger" aria-label="打开导航" @click="mobileMenu = true">
            <Menu :size="21" />
          </n-button>
          <n-button
            v-if="!isMobile"
            text
            :aria-label="menuCollapsed ? '展开侧栏' : '收起侧栏'"
            :aria-expanded="!menuCollapsed"
            @click="sidebarCollapsed = !sidebarCollapsed"
            data-testid="sidebar-toggle"
          >
            <Menu :size="21" />
          </n-button>
        </div>
        <div class="topbar-actions">
          <button class="global-search" @click="quickSearch">
            <Search :size="15" />
            <span>搜索设备</span>
            <kbd>⌘ / Ctrl K</kbd>
          </button>
          <n-tag :bordered="false" size="small" :type="isDemo || connection.connected ? 'info' : 'warning'">
            {{ isDemo ? '演示模式' : connection.connected ? '已连接' : '未连接' }}
          </n-tag>
        </div>
      </header>

      <main class="page-content">
        <header class="page-heading">
          <div>
            <h1>{{ current.label }}</h1>
            <span v-if="page === 'devices'" class="page-subtitle">{{ metricValue('devices', devices.length) }} 台设备</span>
          </div>
          <div class="page-actions">
            <n-button v-if="page === 'overview' || page === 'settings'" @click="refresh" data-testid="refresh">
              <template #icon><RefreshCw :size="15" /></template>刷新
            </n-button>
            <n-button v-if="page === 'overview' || page === 'devices'" type="primary" @click="addDevice" :disabled="!canRegister" data-testid="add-device">
              <template #icon><Plus :size="17" /></template>添加设备
            </n-button>
            <n-button v-if="page === 'users'" type="primary" @click="createUser" :disabled="!canWrite">
              <template #icon><Plus :size="17" /></template>创建用户
            </n-button>
            <n-button v-if="page === 'routes'" @click="modal = 'route-guide'">
              <template #icon><Terminal :size="16" /></template>接入指南
            </n-button>
            <template v-if="page === 'policy'">
              <n-button @click="validatePolicy" :disabled="!canPolicyCheck" data-testid="validate-policy">
                <template #icon><Check :size="16" /></template>检查格式
              </n-button>
              <n-button type="primary" @click="savePolicy" :disabled="!canPolicyWrite">
                {{ isDemo ? '保存草稿' : '发布策略' }}
              </n-button>
            </template>
            <n-button v-if="page === 'dns'" type="primary" @click="saveDns" :disabled="!canDns" :loading="actionBusy" data-testid="dns-preview">
              {{ isDemo ? '保存草稿' : '预览变更' }}
            </n-button>
            <n-button v-if="page === 'keys'" type="primary" @click="createKey" :disabled="!canKeys" data-testid="create-key">
              <template #icon><Plus :size="17" /></template>创建密钥
            </n-button>
          </div>
        </header>

        <n-alert v-for="error in pageErrors" :key="error" type="error" :bordered="false" class="page-alert" data-testid="load-error">
          {{ error }} <n-button text @click="refresh">重试</n-button>
        </n-alert>
        <n-alert v-if="!isDemo && connection.connected && !canWrite" type="warning" :bordered="false" class="page-alert">
          Headscale {{ connection.version || '版本未识别' }}：当前版本或部署配置不支持写入，只读浏览。
        </n-alert>
        <div v-if="pageLoading" class="loading-note"><n-spin size="small" />加载数据…</div>

        <OverviewPage
          v-if="page === 'overview'"
          :is-demo="isDemo"
          :is-mobile="isMobile"
          :connection="connection"
          :state="state"
          :devices="devices"
          :users="users"
          :routes="routes"
          :attention="attention"
          :pending-routes="pendingRoutes"
          :overview-devices="overviewDevices"
          :overview-columns="overviewColumns"
          :online-count="onlineCount"
          :offline-count="offlineCount"
          :unknown-count="unknownCount"
          :online-percent="onlinePercent"
          :metric-value="metricValue"
          :is-expired="isExpired"
          :expiry-label="expiryLabel"
          :date-label="dateLabel"
          @navigate="navigate"
          @open-device="openDevice"
          @view-status="viewDeviceStatus"
        />

        <DevicesPage
          v-else-if="page === 'devices'"
          v-model:device-tab="deviceTab"
          v-model:query="query"
          v-model:os-filter="osFilter"
          :is-mobile="isMobile"
          :os-options="osOptions"
          :devices="devices"
          :filtered-devices="filteredDevices"
          :device-columns="deviceColumns"
          :online-count="onlineCount"
          :offline-count="offlineCount"
          :attention-count="attention.length"
          :loaded="state.devices.loaded"
          :expiry-label="expiryLabel"
          :pagination="pagination"
          :row-props="rowProps"
          @open-device="openDevice"
        />

        <UsersPage
          v-else-if="page === 'users'"
          :users="users"
          :devices="devices"
          :can-write="canWrite"
          @show-devices="showUserDevices"
          @rename-user="openRenameUser"
          @delete-user="deleteUser"
        />

        <RoutesPage
          v-else-if="page === 'routes'"
          :routes="routes"
          :pending-routes="pendingRoutes"
          :route-columns="routeColumns"
          @open-guide="modal = 'route-guide'"
        />

        <PolicyPage
          v-else-if="page === 'policy'"
          v-model:policy-tab="policyTab"
          v-model:policy="policy"
          :is-demo="isDemo"
          :saved-policy="savedPolicy"
          :grants="grants"
          :policy-dirty="policyDirty"
          :validation-error="policyError"
        />

        <DnsPage
          v-else-if="page === 'dns'"
          :is-demo="isDemo"
          :loading="state.dns.loading"
          :loaded="state.dns.loaded"
          :can-dns="canDns"
          :dns="dns"
        />

        <KeysPage
          v-else-if="page === 'keys'"
          :is-demo="isDemo"
          :keys="keys"
          :key-columns="keyColumns"
        />

        <SettingsPage
          v-else-if="page === 'settings'"
          :is-demo="isDemo"
          :connection="connection"
          :session="session"
          @logout="logout"
        />
      </main>
    </div>
  </div>

  <DeviceDrawer
    v-model:show="drawer"
    :viewport-width="viewportWidth"
    :selected="selected"
    :routes="routes"
    :dns-domain="dns.domain"
    :edit-mode="editMode"
    :edit-form="editForm"
    :action-busy="actionBusy"
    :is-demo="isDemo"
    :can-write="canWrite"
    :can-register="canRegister"
    :device-icon="deviceIcon"
    :date-label="dateLabel"
    :expiry-label="expiryLabel"
    :is-expired="isExpired"
    @begin-edit="beginEdit"
    @cancel-edit="editMode = false"
    @save-device="saveDevice"
    @expire-device="expireDevice"
    @delete-device="deleteDevice"
    @add-device="addDevice"
    @approve-route="approveRoute"
    @copy="copy"
  />

  <ConsoleModals
    :modal="modal"
    :is-demo="isDemo"
    :action-busy="actionBusy"
    :can-register="canRegister"
    :dns-preview="dnsPreview"
    v-model:registration-auth-i-d="registrationAuthID"
    v-model:join-owner="joinOwner"
    :user-options="userOptions"
    :key-form="keyForm"
    :new-key="newKey"
    :new-key-command="newKeyCommand"
    :user-form="userForm"
    :rename-user-form="renameUserForm"
    @close="modal = ''"
    @apply-dns="applyDns"
    @register-device="registerDevice"
    @generate-key="generateKey"
    @save-user="saveUser"
    @submit-rename-user="submitRenameUser"
    @copy="copy"
  />
</template>
