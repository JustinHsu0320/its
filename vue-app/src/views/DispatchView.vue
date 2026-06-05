<script setup lang="ts">
/** 派工詳情 — SLA 時效 + 派工資訊 + 費用小計 + 回執及配件費用 */
import { computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { useTechStore } from '@/stores'
import { HANDLE_TYPE, money } from '@/constants/dict'
import AppBar from '@/components/AppBar.vue'
import StatusTag from '@/components/StatusTag.vue'

const route = useRoute()
const router = useRouter()
const tech = useTechStore()
const id = route.params.id as string

const job = computed(() => tech.current)
const s = computed(() => job.value?.subjob)

onMounted(() => { if (!job.value || job.value.id !== id) tech.openJob(id) })

// SLA 提示
const phase = computed(() => {
  const o = job.value, sj = s.value
  if (!o || !sj) return null
  if (o.state === '3') return { action: '接單', ex: sj.receivingtimeex, over: sj.overreceiving === '01' }
  if (o.state === '4') return { action: '開始作業', ex: sj.startworktimeex, over: sj.overstartwork === '01' }
  if (o.state === '5') return { action: '完工', ex: sj.endworktimeex, over: sj.overendwork === '01' }
  return null
})

const slaRows = computed(() => {
  const sj = s.value; if (!sj) return []
  const row = (lbl: string, ex: string, act: string, over: string) => ({ lbl, ex, act, over })
  return [
    row('預計接單', '', sj.receivingtimeex, ''), row('實際接單', sj.receivingtimeex, sj.receivingtimeact, sj.overreceiving),
    row('預計開始', '', sj.startworktimeex, ''), row('實際開始', sj.startworktimeex, sj.startworktimeact, sj.overstartwork),
    row('預計完成', '', sj.endworktimeex, ''), row('實際完成', sj.endworktimeex, sj.endworktimeact, sj.overendwork),
  ]
})

// 底部主行動
const primary = computed<{ act: string; label: string; cls: string } | null>(() => {
  const st = String(job.value?.state)
  if (st === '3') return { act: 'accept', label: '接單', cls: 'btn-primary block' }
  if (st === '4') return { act: 'start', label: '開始作業', cls: 'btn-primary block' }
  if (st === '5' || st === '8') return { act: 'report', label: '完工回報', cls: 'btn-success block' }
  return null
})
async function onPrimary() {
  const p = primary.value; if (!p) return
  if (p.act === 'accept') { await tech.accept(id); toast.success('已接單', { description: `POST /its-biz-job/${id}/accept` }) }
  else if (p.act === 'start') { await tech.start(id); toast.success('已開始作業', { description: `POST /its-biz-job/${id}/report` }) }
  else router.push({ name: 'Report', params: { id } })
}
</script>

<template>
  <AppBar title="派工詳情" back />
  <div class="screen" :class="{ 'has-actionbar': primary }">
    <template v-if="job && s">
      <div class="pad section-gap">
        <!-- SLA -->
        <div v-if="phase" class="alert" :class="phase.over ? 'over' : 'ontrack'">
          <div class="a-ic"><iconify-icon :icon="phase.over ? 'solar:danger-triangle-linear' : 'solar:clock-circle-linear'"></iconify-icon></div>
          <div>
            <div class="a-t">{{ phase.over ? '您已超時' : '尚在時效內' }}</div>
            <div class="a-s">請於 <b>{{ phase.ex }}</b> 前{{ phase.action }}</div>
          </div>
        </div>

        <!-- 派工資訊 -->
        <div class="card">
          <div class="card-head"><span class="accent"></span><span class="ct">派工資訊</span><StatusTag :value="job.state" /></div>
          <div class="fields">
            <div class="field"><span class="lbl">工單編號</span><span class="val">{{ job.jobcode }} - {{ s.subjobcode }}</span></div>
            <div v-if="s.completestate_dictText" class="field"><span class="lbl">完工狀態</span><span class="val">{{ s.completestate_dictText }}</span></div>
            <div class="field"><span class="lbl">處理類型</span><span class="val">{{ HANDLE_TYPE[s.handletype] }}</span></div>
            <div class="field"><span class="lbl">維護廠商</span><span class="val link" @click="router.push({ name: 'Maker' })">{{ s.makername }} ›</span></div>
            <div class="field" v-for="r in slaRows" :key="r.lbl">
              <span class="lbl">{{ r.lbl }}</span>
              <span class="val">
                <template v-if="r.act">{{ r.act }}</template><span v-else class="muted">{{ r.ex || '—' }}</span>
                <span v-if="r.over === '01'" class="tag tag-over" style="margin-left:6px">超時</span>
                <span v-else-if="r.over === '02' && r.act" class="tag tag-ok" style="margin-left:6px">達標</span>
              </span>
            </div>
            <div class="field"><span class="lbl">服務次數</span><span class="val">{{ s.appointcount }} 次</span></div>
            <div class="field"><span class="lbl">催修次數</span><span class="val">{{ s.repaircount }} 次</span></div>
          </div>
          <div class="fields" style="padding-top:0">
            <div class="field-block" style="border:0"><div class="lbl">問題描述</div><div class="note green">{{ job.depict }}</div></div>
          </div>
        </div>

        <!-- 費用小計 -->
        <div class="card pad">
          <div class="sec-title"><span class="bar"></span><span class="t">費用小計</span></div>
          <div class="totals" style="box-shadow:none;padding:0">
            <div class="tot-row"><span class="tk">配件費用</span><span class="tv">{{ money(s.partscharge) }}</span></div>
            <div class="tot-row"><span class="tk">服務費用</span><span class="tv">{{ money(s.servicecharge) }}</span></div>
            <div class="tot-row"><span class="tk">優惠抵扣</span><span class="tv">{{ s.discount ? '- ' + money(s.discount) : money(0) }}</span></div>
            <div class="tot-row grand"><span class="tk">本單合計</span><span class="tv">{{ money(s.totalpay) }}</span></div>
          </div>
          <div v-if="s.reviewcomment" class="field-block" style="margin-top:8px"><div class="lbl">審批備註</div><div class="note" :class="job.state === '8.5' ? 'purple' : 'orange'">{{ s.reviewcomment }}</div></div>
          <div v-if="s.refusereason" class="field-block" style="border:0"><div class="lbl">拒絕理由</div><div class="note orange">{{ s.refusereason }}</div></div>
        </div>

        <!-- 回執及配件費用 -->
        <div class="card">
          <div class="card-head"><span class="accent" style="background:var(--ok-500)"></span><span class="ct">工單回執及配件費用</span></div>
          <div class="pad" style="padding-top:8px">
            <div v-if="s.svrcptcmfm === '01'" class="note green" style="margin-bottom:10px">✓ 客服已確認回執</div>
            <div v-if="s.svrcptcmfm === '03'" class="note orange" style="margin-bottom:10px">✕ 客服已駁回回執</div>
            <template v-if="s.receipts.length">
              <div v-for="r in s.receipts" :key="r.receiptcode" class="charge-item">
                <div class="ci-top"><span class="tag tag-soft">{{ r.receiptcode }}</span><span class="name" style="flex:1;text-align:right">{{ r.completestate_dictText }}</span></div>
                <div class="fields" style="padding:8px 0 0">
                  <div class="field"><span class="lbl">服務類型</span><span class="val">{{ r.servicetype_dictText }}</span></div>
                  <div class="field"><span class="lbl">故障原因</span><span class="val">{{ r.reason_dictText }}</span></div>
                  <div class="field"><span class="lbl">處理分類</span><span class="val">{{ r.handleclass_dictText }}</span></div>
                </div>
                <div class="note gray" style="margin-top:8px">{{ r.content }}</div>
                <div class="ci-grid" style="margin-top:10px">
                  <div class="ci-f"><div class="l">配件費</div><div class="ci-price">{{ money(r.partscharge) }}</div></div>
                  <div class="ci-f"><div class="l">服務費</div><div class="ci-price">{{ money(r.servicecharge) }}</div></div>
                </div>
                <div class="tl-meta" style="margin-top:8px">{{ r.createTime }} · {{ r.createBy }}</div>
              </div>
            </template>
            <div v-else class="empty" style="padding:24px"><div class="et">暫無回執及配件費用資訊</div></div>
          </div>
        </div>
      </div>
    </template>
    <div v-else class="empty"><iconify-icon class="ei" icon="svg-spinners:ring-resize"></iconify-icon><div class="et">載入中…</div></div>
  </div>

  <div v-if="primary" class="actionbar">
    <button class="btn" :class="primary.cls" :disabled="tech.actionLoading" @click="onPrimary">{{ primary.label }}</button>
  </div>
</template>
