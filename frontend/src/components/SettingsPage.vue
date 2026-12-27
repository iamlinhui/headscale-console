<script setup>
import { NButton, NTag } from 'naive-ui'
import { LockKeyhole, LogOut, ShieldCheck } from 'lucide-vue-next'

defineProps({
  isDemo: { type: Boolean, default: false },
  connection: { type: Object, required: true },
  session: { type: Object, required: true }
})

const emit = defineEmits(['logout'])
</script>

<template>
  <div class="settings-layout">
    <section class="settings-main">
      <div class="section-heading">
        <h2>Headscale 连接</h2>
        <n-tag size="small" :bordered="false" type="info">部署时配置</n-tag>
      </div>
      <div class="deployment-field">
        <span>服务地址</span>
        <code data-testid="configured-url">{{ connection.url || '尚未配置' }}</code>
        <p>控制台后端请求地址，部署配置只读。</p>
      </div>
      <div class="deployment-field">
        <span>客户端接入地址</span>
        <code data-testid="public-url">{{ connection.publicUrl || '尚未配置' }}</code>
        <p>普通设备连接 Headscale 时使用的公网地址（不含 /admin）。</p>
      </div>
      <div class="deployment-field">
        <span>策略模式</span>
        <div data-testid="policy-mode">{{ connection.policyMode || 'unknown' }}</div>
        <p>database 且版本 0.29.x 支持在线校验与发布；file 模式仅只读。</p>
      </div>
      <div class="deployment-field">
        <span>管理 API Key</span>
        <div class="key-config-status" data-testid="key-status">
          <ShieldCheck :size="17" />
          {{ connection.apiKeyConfigured ? '已在服务端配置' : '尚未配置' }}
        </div>
        <p>凭据仅保存在后端。</p>
      </div>
      <div class="deployment-field">
        <span>业务状态</span>
        <div>{{ isDemo ? '演示模式' : connection.connected ? 'Headscale ' + connection.version : '连接失败或尚未配置' }}</div>
        <p>后端：Go。页面不会持有管理 API Key。</p>
      </div>
      <div class="section-heading security-title">
        <h2>控制台访问</h2>
        <LockKeyhole :size="17" />
      </div>
      <div class="setting-row">
        <div>
          <h3>独立账号密码</h3>
          <p>当前账号：{{ session.username || session.user?.username || 'admin' }}</p>
        </div>
        <n-tag size="small" :bordered="false" type="info">已启用</n-tag>
      </div>
      <div class="setting-row">
        <div>
          <h3>服务端会话</h3>
          <p>HttpOnly Cookie，不使用前端 Token 持久化。</p>
        </div>
        <n-button @click="emit('logout')" data-testid="logout">
          <template #icon><LogOut :size="15" /></template>
          退出登录
        </n-button>
      </div>
    </section>
  </div>
</template>
