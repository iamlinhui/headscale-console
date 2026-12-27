<script setup>
import { NAlert, NButton, NCode, NForm, NFormItem, NInput, NModal, NSelect, NSwitch } from 'naive-ui'
import { Copy } from 'lucide-vue-next'

defineProps({
  modal: { type: String, default: '' },
  isDemo: { type: Boolean, default: false },
  actionBusy: { type: Boolean, default: false },
  canRegister: { type: Boolean, default: false },
  dnsPreview: { type: Object, default: null },
  registrationAuthID: { type: String, default: '' },
  joinOwner: { type: String, default: '' },
  userOptions: { type: Array, required: true },
  keyForm: { type: Object, required: true },
  newKey: { type: String, default: '' },
  newKeyCommand: { type: String, default: '' },
  userForm: { type: Object, required: true },
  renameUserForm: { type: Object, required: true }
})

const emit = defineEmits([
  'close',
  'apply-dns',
  'update:registrationAuthID',
  'update:joinOwner',
  'register-device',
  'generate-key',
  'save-user',
  'submit-rename-user',
  'copy'
])

const titles = {
  'dns-confirm': '确认 DNS 配置变更',
  join: '接入一台设备',
  key: '创建预授权密钥',
  'key-result': '密钥已创建',
  user: '创建网络用户',
  'rename-user': '重命名网络用户',
  'route-guide': '路由接入指南'
}
</script>

<template>
  <n-modal
    :show="!!modal"
    @update:show="v => { if (!v) emit('close') }"
    preset="card"
    :title="titles[modal]"
    class="console-modal"
    :bordered="false"
    :mask-closable="modal !== 'key-result'"
  >
    <template v-if="modal === 'dns-confirm' && dnsPreview">
      <n-alert :type="dnsPreview.requiresRestart ? 'warning' : 'info'" :bordered="false">
        {{ dnsPreview.requiresRestart ? '应用后将重启 Headscale，可能短暂中断控制面。' : '应用 DNS 配置变更。' }}
      </n-alert>
      <div class="diff-view">
        <div><h4>修改前</h4><n-code :code="JSON.stringify(dnsPreview.before, null, 2)" word-wrap /></div>
        <div><h4>修改后</h4><n-code :code="JSON.stringify(dnsPreview.after, null, 2)" word-wrap /></div>
      </div>
      <p class="helper-note">确认令牌短时有效；并发修改或超时后需重新预览。</p>
      <div class="modal-actions">
        <n-button @click="emit('close')">取消</n-button>
        <n-button type="primary" :loading="actionBusy" @click="emit('apply-dns')" data-testid="apply-dns">确认应用</n-button>
      </div>
    </template>

    <template v-else-if="modal === 'join'">
      <n-form label-placement="top">
        <n-form-item label="注册 Auth ID">
          <n-input
            :value="registrationAuthID"
            @update:value="v => emit('update:registrationAuthID', v)"
            placeholder="hskey-authreq-...（从客户端注册网页复制）"
            :input-props="{ autocomplete: 'off', spellcheck: false }"
            data-testid="register-auth-id"
          />
        </n-form-item>
        <n-form-item label="所属用户">
          <n-select
            :value="joinOwner"
            @update:value="v => emit('update:joinOwner', v)"
            :options="userOptions"
            placeholder="选择设备归属用户"
          />
        </n-form-item>
      </n-form>
      <p class="helper-note">客户端先登录 Headscale，复制注册网页的 Auth ID，在这里批准注册。</p>
      <div class="modal-actions">
        <n-button @click="emit('close')">取消</n-button>
        <n-button type="primary" @click="emit('register-device')" :loading="actionBusy" :disabled="!canRegister" data-testid="join-next">
          注册设备
        </n-button>
      </div>
    </template>

    <template v-else-if="modal === 'key'">
      <n-form label-placement="top">
        <n-form-item label="用途备注（可选）">
          <n-input v-model:value="keyForm.name" placeholder="例如：生产服务器接入" data-testid="key-name" />
        </n-form-item>
        <p class="field-help">{{ isDemo ? '演示模式仅保存在当前页面内存。' : 'Headscale API 不存储密钥备注，真实列表中显示为预授权密钥 #ID。' }}</p>
        <n-form-item label="所属用户">
          <n-select v-model:value="keyForm.owner" :options="userOptions" />
        </n-form-item>
        <n-form-item label="有效期">
          <n-select
            v-model:value="keyForm.ttl"
            :options="[{ label: '1 天', value: 1 }, { label: '7 天', value: 7 }, { label: '30 天', value: 30 }]"
          />
        </n-form-item>
        <n-form-item label="ACL 标签（可选）">
          <n-select
            v-model:value="keyForm.tags"
            multiple
            filterable
            tag
            placeholder="例如：prod、ci、router"
            :options="['prod', 'dev', 'router', 'office', 'ci', 'test'].map(t => ({ label: t, value: t }))"
          />
        </n-form-item>
        <div class="setting-row">
          <div>
            <h3>可重复使用</h3>
            <p>仅用于受控批量接入；泄露后可被复用。</p>
          </div>
          <n-switch v-model:value="keyForm.reusable" />
        </div>
        <div class="setting-row">
          <div>
            <h3>临时节点（Ephemeral）</h3>
            <p>适合容器或 CI Runner；离线超时后自动移除。</p>
          </div>
          <n-switch v-model:value="keyForm.ephemeral" />
        </div>
      </n-form>
      <div class="modal-actions">
        <n-button @click="emit('close')">取消</n-button>
        <n-button type="primary" @click="emit('generate-key')" :loading="actionBusy" data-testid="generate-key">
          {{ isDemo ? '创建演示密钥' : '创建密钥' }}
        </n-button>
      </div>
    </template>

    <template v-else-if="modal === 'key-result'">
      <n-alert type="warning" :bordered="false">
        {{ isDemo ? '此值仅供演示，不能接入设备。' : '明文仅展示一次，请妥善保管。' }}
      </n-alert>
      <div class="key-result-section">
        <span class="key-result-label">预授权密钥</span>
        <div class="command-box" data-testid="new-key">{{ newKey }}</div>
        <n-button size="small" @click="emit('copy', newKey)">
          <template #icon><Copy :size="14" /></template>
          {{ isDemo ? '复制演示值' : '复制密钥' }}
        </n-button>
      </div>
      <div v-if="newKeyCommand" class="key-result-section">
        <span class="key-result-label">客户端接入命令</span>
        <div class="command-box" data-testid="new-key-command">{{ newKeyCommand }}</div>
        <n-button size="small" @click="emit('copy', newKeyCommand)">
          <template #icon><Copy :size="14" /></template>
          复制命令
        </n-button>
      </div>
      <div class="modal-actions">
        <n-button type="primary" @click="emit('close')">我已知晓</n-button>
      </div>
    </template>

    <template v-else-if="modal === 'user'">
      <n-form label-placement="top">
        <n-form-item label="用户名称">
          <n-input v-model:value="userForm.name" placeholder="字母、数字、点、下划线或连字符" />
        </n-form-item>
        <n-form-item label="邮箱（可选）">
          <n-input v-model:value="userForm.email" placeholder="name@example.com" />
        </n-form-item>
      </n-form>
      <p class="helper-note">网络用户不赋予控制台登录权限。</p>
      <div class="modal-actions">
        <n-button @click="emit('close')">取消</n-button>
        <n-button type="primary" @click="emit('save-user')" :loading="actionBusy">
          {{ isDemo ? '创建演示用户' : '创建用户' }}
        </n-button>
      </div>
    </template>

    <template v-else-if="modal === 'rename-user'">
      <n-form label-placement="top">
        <n-form-item label="新用户名称">
          <n-input v-model:value="renameUserForm.name" placeholder="字母、数字、点、下划线或连字符" />
        </n-form-item>
      </n-form>
      <p class="helper-note">重命名可能影响 ACL / Grants 中引用旧用户名的规则，请同步检查策略。</p>
      <div class="modal-actions">
        <n-button @click="emit('close')">取消</n-button>
        <n-button type="primary" @click="emit('submit-rename-user')" :loading="actionBusy">确认重命名</n-button>
      </div>
    </template>

    <template v-else-if="modal === 'route-guide'">
      <div class="guide-step"><b>01</b><div><h3>启用 IP 转发</h3><p>按操作系统开启 IPv4 / IPv6 forwarding，检查防火墙。</p></div></div>
      <div class="guide-step"><b>02</b><div><h3>客户端宣告子网</h3><div class="command-box">tailscale set --advertise-routes=172.16.0.0/16</div></div></div>
      <div class="guide-step"><b>03</b><div><h3>批准并配置访问策略</h3><p>控制台批准路由，Linux 使用方通常还需启用 accept-routes。</p></div></div>
      <div class="guide-step"><b>04</b><div><h3>按需宣告退出节点</h3><div class="command-box">tailscale set --advertise-exit-node</div><p>批准默认路由后，由客户端主动选用互联网出口。</p></div></div>
    </template>
  </n-modal>
</template>
