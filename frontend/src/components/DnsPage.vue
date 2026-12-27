<script setup>
import { NAlert, NForm, NFormItem, NInput, NSwitch } from 'naive-ui'

defineProps({
  isDemo: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
  loaded: { type: Boolean, default: false },
  canDns: { type: Boolean, default: false },
  dns: { type: Object, required: true }
})
</script>

<template>
  <n-alert v-if="!isDemo && !loading && !loaded" type="info" :bordered="false">
    DNS 需要读取当前 Headscale 配置；挂载 configuration.path 后可只读查看，不必开启写入。
  </n-alert>
  <div class="settings-layout" v-if="isDemo || loaded">
    <section class="settings-main">
      <div class="section-heading"><h2>名称解析</h2></div>
      <div class="setting-row">
        <div>
          <h3>MagicDNS</h3>
          <p>为网络内设备生成可解析的域名</p>
        </div>
        <n-switch v-model:value="dns.magic" :disabled="!canDns" aria-label="MagicDNS" />
      </div>
      <n-form label-placement="top" class="dns-form">
        <n-form-item label="网络基础域名">
          <n-input v-model:value="dns.domain" :disabled="!canDns" placeholder="mesh.example.com" data-testid="dns-domain" />
        </n-form-item>
        <p class="field-help">对应 Headscale 的 base_domain 配置。</p>
        <n-form-item label="全局 DNS 服务器">
          <n-input v-model:value="dns.servers" :disabled="!canDns" type="textarea" :autosize="{ minRows: 3 }" placeholder="每行一个 IP 地址" />
        </n-form-item>
        <p class="field-help">每行一个 DNS 服务器地址。</p>
      </n-form>
      <div class="setting-row">
        <div>
          <h3>覆盖客户端本地 DNS</h3>
          <p>优先使用配置的全局名称服务器</p>
        </div>
        <n-switch v-model:value="dns.override" :disabled="!canDns" aria-label="覆盖本地 DNS" />
      </div>
    </section>
  </div>
</template>
