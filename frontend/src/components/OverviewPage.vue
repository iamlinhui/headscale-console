<script setup>
import { NButton, NDataTable, NEmpty, NTag } from 'naive-ui'
import { ArrowRight, ChevronRight, LockKeyhole, Monitor, Network, Route, ShieldCheck, Users } from 'lucide-vue-next'
import { activityLabel } from '../overview'

defineProps({
  isDemo: { type: Boolean, default: false },
  isMobile: { type: Boolean, default: false },
  connection: { type: Object, required: true },
  state: { type: Object, required: true },
  devices: { type: Array, required: true },
  users: { type: Array, required: true },
  routes: { type: Array, required: true },
  attention: { type: Array, required: true },
  pendingRoutes: { type: Array, required: true },
  overviewDevices: { type: Array, required: true },
  overviewColumns: { type: Array, required: true },
  onlineCount: { type: Number, default: 0 },
  offlineCount: { type: Number, default: 0 },
  unknownCount: { type: Number, default: 0 },
  onlinePercent: { type: Number, default: 0 },
  metricValue: { type: Function, required: true },
  isExpired: { type: Function, required: true },
  expiryLabel: { type: Function, required: true },
  dateLabel: { type: Function, required: true }
})

const emit = defineEmits(['navigate', 'open-device', 'view-status'])
</script>

<template>
  <section class="metrics-strip">
    <div class="metric">
      <div class="metric-label">接入设备<Monitor :size="16" /></div>
      <div class="metric-number">{{ metricValue('devices', devices.length) }}<span>台</span></div>
      <div class="metric-detail" v-if="state.devices.loaded">
        <span class="status-dot"></span>{{ onlineCount }} 台在线
        <span class="metric-sep">·</span>{{ offlineCount }} 台离线
      </div>
    </div>
    <div class="metric">
      <div class="metric-label">网络用户<Users :size="16" /></div>
      <div class="metric-number">{{ metricValue('users', users.length) }}<span>位</span></div>
    </div>
    <div class="metric">
      <div class="metric-label">子网路由<Route :size="16" /></div>
      <div class="metric-number">{{ metricValue('routes', routes.length) }}<span>条</span></div>
      <div class="metric-detail" v-if="state.routes.loaded">
        {{ routes.filter(r => r.approved).length }} 已批准
        <span class="metric-sep">·</span>
        <span :class="{ 'text-amber': pendingRoutes.length }">{{ pendingRoutes.length }} 待审批</span>
      </div>
    </div>
    <div class="metric">
      <div class="metric-label">需要关注<ShieldCheck :size="16" /></div>
      <div class="metric-number">{{ metricValue('devices', attention.length) }}<span>台</span></div>
      <div class="metric-detail" v-if="state.devices.loaded">
        {{ attention.filter(d => !isExpired(d)).length }} 即将到期
        <span class="metric-sep">·</span>
        {{ attention.filter(d => isExpired(d)).length }} 已过期
      </div>
    </div>
  </section>

  <section class="connection-summary" data-testid="connection-summary">
    <div class="section-heading">
      <h2>网络连接概况</h2>
      <span class="section-meta">控制面状态 · 非流量监控</span>
    </div>
    <div class="connection-content">
      <div class="connection-state">
        <Network :size="24" />
        <div>
          <strong>{{ isDemo ? '演示网络' : connection.connected && state.connection.loaded ? 'Headscale 已连接' : '连接状态待确认' }}</strong>
          <p>{{ isDemo ? '内置演示快照' : connection.version || '版本未识别' }}</p>
        </div>
      </div>
      <div class="connection-details">
        <div class="connection-counts">
          <button @click="emit('view-status', 'online')"><span class="status-dot"></span>在线 <strong>{{ metricValue('devices', onlineCount) }}</strong></button>
          <button @click="emit('view-status', 'offline')"><span class="status-dot offline-dot"></span>离线 <strong>{{ metricValue('devices', offlineCount) }}</strong></button>
          <span v-if="unknownCount">未采集 {{ unknownCount }}</span>
        </div>
        <div
          class="connection-bar"
          v-if="state.devices.loaded && devices.length"
          role="img"
          :aria-label="`${onlineCount} 台在线，${offlineCount} 台离线，${unknownCount} 台状态未知`"
        >
          <span :style="{ width: onlinePercent + '%' }"></span>
        </div>
        <p>子网路由：{{ metricValue('routes', routes.filter(r => r.approved).length) }} 已批准 · {{ metricValue('routes', pendingRoutes.length) }} 待审批</p>
      </div>
    </div>
  </section>

  <section v-if="pendingRoutes.length || attention.length" class="overview-todos">
    <h2>待处理</h2>
    <div class="todo-list">
      <button v-for="r in pendingRoutes" :key="'r' + r.id" class="todo-compact" @click="emit('navigate', 'routes')">
        <Route :size="17" />
        <span>{{ r.cidr }}</span>
        <span class="todo-label">待批准</span>
        <ChevronRight :size="16" />
      </button>
      <button v-for="d in attention" :key="d.id" class="todo-compact" @click="emit('open-device', d)">
        <LockKeyhole :size="17" />
        <span>{{ d.name }}</span>
        <span class="todo-label">{{ expiryLabel(d) }}</span>
        <ChevronRight :size="16" />
      </button>
    </div>
  </section>

  <section class="device-preview">
    <div class="section-heading">
      <div class="heading-inline">
        <h2>设备速览</h2>
        <span class="section-meta">最近活跃的设备</span>
      </div>
      <n-button text type="primary" @click="emit('navigate', 'devices')">
        全部设备
        <template #icon><ArrowRight :size="15" /></template>
      </n-button>
    </div>
    <div v-if="isMobile" class="mobile-device-list">
      <article v-for="d in overviewDevices" :key="d.id" class="mobile-device-card" data-testid="device-card">
        <header>
          <button class="device-link" @click="emit('open-device', d)">{{ d.name }}</button>
          <span :class="['online-status', { offline: d.online !== true }]">
            <i></i>{{ d.online === true ? '在线' : d.online === false ? '离线' : '未采集' }}
          </span>
        </header>
        <div class="mobile-device-ip">
          <code>{{ d.ip || '—' }}</code>
          <span>{{ d.os || '系统未采集' }}</span>
        </div>
        <dl>
          <div><dt>所属用户</dt><dd>{{ d.owner || '—' }}</dd></div>
          <div><dt>节点过期</dt><dd>{{ expiryLabel(d) }}</dd></div>
          <div><dt>最近活跃</dt><dd>{{ activityLabel(d, dateLabel) }}</dd></div>
        </dl>
        <div class="mobile-device-footer">
          <div class="tags">
            <n-tag v-for="t in d.tags" :key="t" :bordered="false" size="small">tag:{{ t }}</n-tag>
          </div>
          <n-button size="small" @click="emit('open-device', d)">
            详情
            <template #icon><ChevronRight :size="14" /></template>
          </n-button>
        </div>
      </article>
      <n-empty v-if="!overviewDevices.length && state.devices.loaded" description="没有匹配设备" />
    </div>
    <n-data-table
      v-else
      :columns="overviewColumns"
      :data="overviewDevices"
      :bordered="false"
      :single-line="true"
      :scroll-x="1060"
      :row-key="d => d.id"
    />
  </section>
</template>
