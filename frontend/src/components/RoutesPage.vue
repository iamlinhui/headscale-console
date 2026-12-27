<script setup>
import { NButton, NDataTable } from 'naive-ui'
import { Globe2 } from 'lucide-vue-next'

defineProps({
  routes: { type: Array, required: true },
  pendingRoutes: { type: Array, required: true },
  routeColumns: { type: Array, required: true }
})

const emit = defineEmits(['open-guide'])
</script>

<template>
  <div class="compact-stats">
    <span><strong>{{ routes.length }}</strong> 已宣告</span>
    <span><strong>{{ routes.filter(r => r.approved).length }}</strong> 已批准</span>
    <span class="text-amber"><strong>{{ pendingRoutes.length }}</strong> 待审批</span>
  </div>
  <n-data-table :columns="routeColumns" :data="routes" :bordered="false" :scroll-x="950" :row-key="r => r.id" />
  <div v-if="!routes.some(r => r.cidr === '0.0.0.0/0' || r.cidr === '::/0')" class="exit-section">
    <div class="exit-icon"><Globe2 :size="23" /></div>
    <div>
      <h3>退出节点</h3>
      <p>目前没有已加载的默认路由。由设备宣告、管理员批准，再由客户端选用。</p>
    </div>
    <n-button @click="emit('open-guide')">查看配置</n-button>
  </div>
  <p class="helper-note">已批准不等于实际可达；未知的服务状态显示“未采集”。</p>
</template>
