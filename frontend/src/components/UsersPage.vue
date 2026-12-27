<script setup>
import { NAvatar, NButton, NEmpty } from 'naive-ui'
import { ArrowRight, Pencil, Trash2 } from 'lucide-vue-next'

defineProps({
  users: { type: Array, required: true },
  devices: { type: Array, required: true },
  canWrite: { type: Boolean, default: false }
})

const emit = defineEmits(['show-devices', 'rename-user', 'delete-user'])
</script>

<template>
  <div class="users-grid">
    <article v-for="u in users" :key="u.id" class="user-item">
      <div class="user-heading">
        <n-avatar :size="43" color="#EFF2FA" text-color="#3C4E7E">{{ u.initial }}</n-avatar>
        <div class="user-identity">
          <h3>{{ u.name }}</h3>
          <p>{{ u.email || '未设置邮箱' }}</p>
        </div>
      </div>
      <div class="user-stats">
        <span><strong>{{ devices.filter(d => d.owner === u.name).length }}</strong> 台设备</span>
        <span><i class="status-dot"></i>{{ devices.filter(d => d.owner === u.name && d.online).length }} 台在线</span>
      </div>
      <div class="user-actions">
        <n-button secondary @click="emit('show-devices', u)">
          查看所属设备
          <template #icon><ArrowRight :size="15" /></template>
        </n-button>
        <div class="user-manage-actions">
          <n-button text size="small" :disabled="!canWrite" @click="emit('rename-user', u)">
            <template #icon><Pencil :size="14" /></template>重命名
          </n-button>
          <n-button text size="small" type="error" :disabled="!canWrite" @click="emit('delete-user', u)">
            <template #icon><Trash2 :size="14" /></template>删除
          </n-button>
        </div>
      </div>
    </article>
  </div>
  <n-empty v-if="!users.length" description="尚未加载网络用户" />
</template>
