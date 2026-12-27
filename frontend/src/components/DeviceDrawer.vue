<script setup>
import { NButton, NDescriptions, NDescriptionsItem, NDrawer, NDrawerContent, NForm, NFormItem, NInput, NSelect, NSpace, NTag } from 'naive-ui'
import { Copy, SlidersHorizontal } from 'lucide-vue-next'

const props = defineProps({
  show: { type: Boolean, default: false },
  viewportWidth: { type: Number, default: 1440 },
  selected: { type: Object, default: null },
  routes: { type: Array, required: true },
  dnsDomain: { type: String, default: '' },
  editMode: { type: Boolean, default: false },
  editForm: { type: Object, required: true },
  actionBusy: { type: Boolean, default: false },
  isDemo: { type: Boolean, default: false },
  canWrite: { type: Boolean, default: false },
  canRegister: { type: Boolean, default: false },
  deviceIcon: { type: Function, required: true },
  dateLabel: { type: Function, required: true },
  expiryLabel: { type: Function, required: true },
  isExpired: { type: Function, required: true }
})

const emit = defineEmits([
  'update:show',
  'begin-edit',
  'cancel-edit',
  'save-device',
  'expire-device',
  'delete-device',
  'add-device',
  'approve-route',
  'copy'
])

function isRouteApproved(cidr) {
  if (!props.selected) return false
  if (Array.isArray(props.selected.approvedRoutes) && !props.isDemo) {
    return props.selected.approvedRoutes.includes(cidr)
  }
  const match = props.routes.find(r => r.nodeId === props.selected.id && r.cidr === cidr)
  return match ? match.approved === true : false
}

function ipList() {
  if (!props.selected) return []
  if (Array.isArray(props.selected.ipAddresses) && props.selected.ipAddresses.length) {
    return props.selected.ipAddresses
  }
  return props.selected.ip ? [props.selected.ip] : []
}

function triggerRouteApproval(cidr) {
  if (!props.selected) return
  emit('approve-route', {
    id: `${props.selected.id}|${cidr}`,
    nodeId: props.selected.id,
    cidr,
    approved: isRouteApproved(cidr)
  })
}
</script>

<template>
  <n-drawer :show="show" @update:show="v => emit('update:show', v)" :width="Math.min(460, viewportWidth)" :auto-focus="true" placement="right">
    <n-drawer-content title="设备详情" closable>
      <template v-if="selected">
        <div class="drawer-device-heading">
          <div class="drawer-device-icon">
            <component :is="deviceIcon(selected)" :size="26" />
          </div>
          <div>
            <h2>{{ selected.name }}</h2>
            <span :class="['online-status', { offline: !selected.online }]">
              <i></i>{{ selected.online === true ? '在线' : selected.online === false ? '离线' : '未采集' }}
            </span>
            <span class="drawer-os">{{ selected.os }}</span>
          </div>
        </div>

        <n-form v-if="editMode" label-placement="top">
          <n-form-item label="设备名称">
            <n-input v-model:value="editForm.name" data-testid="edit-device-name" />
          </n-form-item>
          <n-form-item label="所属用户">
            <n-input :value="selected.owner" disabled />
          </n-form-item>
          <p class="field-help">新版 Headscale 不支持直接修改节点所有权。</p>
          <n-form-item label="标签">
            <n-select
              v-model:value="editForm.tags"
              multiple
              filterable
              tag
              :options="['prod', 'dev', 'router', 'office', 'ci', 'test'].map(t => ({ label: t, value: t }))"
            />
          </n-form-item>
          <n-space>
            <n-button @click="emit('cancel-edit')">取消</n-button>
            <n-button type="primary" @click="emit('save-device')" data-testid="save-device" :loading="actionBusy">
              {{ isDemo ? '保存演示修改' : '保存修改' }}
            </n-button>
          </n-space>
        </n-form>

        <template v-else>
          <n-descriptions label-placement="left" :column="1" :bordered="false" class="device-descriptions">
            <n-descriptions-item label="IP 地址">
              <div v-if="ipList().length" class="drawer-ip-list">
                <div v-for="ip in ipList()" :key="ip" class="drawer-ip-item">
                  <code class="break-word">{{ ip }}</code>
                  <n-button text size="tiny" :aria-label="`复制 ${ip}`" @click="emit('copy', ip)">
                    <Copy :size="13" />
                  </n-button>
                </div>
              </div>
              <span v-else>—</span>
            </n-descriptions-item>
            <n-descriptions-item label="所属用户">{{ selected.owner }}</n-descriptions-item>
            <n-descriptions-item label="客户端版本">{{ selected.version || '未采集' }}</n-descriptions-item>
            <n-descriptions-item label="最后在线">{{ dateLabel(selected.last) }}</n-descriptions-item>
            <n-descriptions-item label="节点密钥过期">{{ expiryLabel(selected) }}</n-descriptions-item>
            <n-descriptions-item label="MagicDNS">
              <code v-if="dnsDomain" class="break-word">{{ selected.name }}.{{ dnsDomain }}</code>
              <span v-else>未采集</span>
            </n-descriptions-item>
          </n-descriptions>

          <div class="drawer-section">
            <h3>访问标签</h3>
            <n-space v-if="selected.tags.length">
              <n-tag v-for="t in selected.tags" :key="t" :bordered="false" size="small">tag:{{ t }}</n-tag>
            </n-space>
            <span v-else class="muted">未设置标签</span>
          </div>

          <div class="drawer-section">
            <h3>宣告路由</h3>
            <div v-for="cidr in selected.routes" :key="cidr" class="drawer-route">
              <code>{{ cidr }}</code>
              <div class="drawer-route-actions">
                <n-tag :bordered="false" size="small" :type="isRouteApproved(cidr) ? 'info' : 'warning'">
                  {{ isRouteApproved(cidr) ? '已批准' : '待审批' }}
                </n-tag>
                <n-button size="tiny" :disabled="!canWrite" @click="triggerRouteApproval(cidr)">
                  {{ isRouteApproved(cidr) ? '撤销' : '批准' }}
                </n-button>
              </div>
            </div>
            <span v-if="!selected.routes.length" class="muted">此设备没有宣告子网路由</span>
          </div>

          <n-space class="drawer-actions">
            <n-button @click="emit('begin-edit')" :disabled="!canWrite" data-testid="edit-device">
              <template #icon><SlidersHorizontal :size="15" /></template>
              编辑设备
            </n-button>
            <n-button @click="emit('copy', selected.ip)">
              <template #icon><Copy :size="15" /></template>
              复制 IP
            </n-button>
          </n-space>

          <div class="drawer-danger">
            <h3>节点认证</h3>
            <p>立即过期可能中断访问，设备需要重新认证。</p>
            <n-button v-if="!isExpired(selected)" type="error" secondary @click="emit('expire-device')" :disabled="!canWrite">
              使节点立即过期
            </n-button>
            <n-button v-else @click="emit('update:show', false); emit('add-device')" :disabled="!canRegister">
              重新接入
            </n-button>
            <n-button type="error" text @click="emit('delete-device')" :disabled="!canWrite" style="margin-left: 14px">
              删除设备
            </n-button>
          </div>
        </template>
      </template>
    </n-drawer-content>
  </n-drawer>
</template>
