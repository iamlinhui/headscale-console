<script setup>
import { NButton, NDataTable, NEmpty, NInput, NSelect, NSpace, NTab, NTabs, NTag } from 'naive-ui'
import { ChevronRight, Search } from 'lucide-vue-next'

defineProps({
  isMobile: { type: Boolean, default: false },
  deviceTab: { type: String, required: true },
  query: { type: String, default: '' },
  osFilter: { type: String, default: null },
  osOptions: { type: Array, required: true },
  devices: { type: Array, required: true },
  filteredDevices: { type: Array, required: true },
  deviceColumns: { type: Array, required: true },
  onlineCount: { type: Number, default: 0 },
  offlineCount: { type: Number, default: 0 },
  attentionCount: { type: Number, default: 0 },
  loaded: { type: Boolean, default: false },
  expiryLabel: { type: Function, required: true },
  pagination: { type: Object, required: true },
  rowProps: { type: Function, required: true }
})

const emit = defineEmits(['update:deviceTab', 'update:query', 'update:osFilter', 'open-device'])
</script>

<template>
  <n-tabs :value="deviceTab" @update:value="v => emit('update:deviceTab', v)" type="line" class="main-tabs">
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="all" :tab="`全部设备 ${devices.length}`" />
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="online" :tab="`在线 ${onlineCount}`" />
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="offline" :tab="`离线 ${offlineCount}`" />
    <n-tab role="tab" tabindex="0" @keydown.enter="$event.currentTarget.click()" @keydown.space.prevent="$event.currentTarget.click()" name="attention" :tab="`需要关注 ${attentionCount}`" />
  </n-tabs>
  <div class="table-toolbar">
    <n-space>
      <n-input
        :value="query"
        @update:value="v => emit('update:query', v)"
        clearable
        placeholder="搜索名称、IP、所属用户…"
        class="device-search"
        data-testid="device-search"
      >
        <template #prefix><Search :size="16" /></template>
      </n-input>
      <n-select
        :value="osFilter"
        @update:value="v => emit('update:osFilter', v)"
        :options="osOptions"
        clearable
        placeholder="所有操作系统"
        class="os-filter"
      />
    </n-space>
    <span class="section-meta">{{ loaded ? filteredDevices.length : '—' }} 台设备</span>
  </div>
  <div v-if="isMobile" class="mobile-device-list">
    <article v-for="d in filteredDevices" :key="d.id" class="mobile-device-card" data-testid="device-card">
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
    <n-empty v-if="!filteredDevices.length && loaded" description="没有匹配设备" />
  </div>
  <n-data-table
    v-else
    :columns="deviceColumns"
    :data="filteredDevices"
    :bordered="false"
    :pagination="pagination"
    :scroll-x="1040"
    :row-key="d => d.id"
    :row-props="rowProps"
  />
</template>
