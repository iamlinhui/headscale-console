<script setup>
import { NDataTable } from 'naive-ui'

defineProps({
  isDemo: { type: Boolean, default: false },
  keys: { type: Array, required: true },
  keyColumns: { type: Array, required: true }
})
</script>

<template>
  <n-data-table :columns="keyColumns" :data="keys" :bordered="false" :scroll-x="920" :row-key="k => k.id" />
  <p class="helper-note keys-note" data-testid="keys-note">
    {{ isDemo ? '演示密钥不可用于接入；明文仅展示一次。' : '密钥明文仅展示一次，不在列表中保存。' }}
  </p>
</template>
