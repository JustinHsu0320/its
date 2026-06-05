/**
 * 主檔 API — 廠商 / 工程師 / 費用 / 派案規則
 *
 * 端點對映：
 *   GET /ssp-mst-assets-maker   廠商主檔
 *   GET /its-mst-user?makercode= 工程師
 *   GET /its-mst-charge          費用主檔
 *   /its-biz-assign              派案規則（Generic CRUD）
 */
import { api } from '@/lib/api'
import type { Vendor, Engineer, Charge, AssignRule } from '@/types/oss'
import { mockMasterApi } from '@/api/mock'

const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'

export const masterApi = {
  async listVendors(q = ''): Promise<Vendor[]> {
    if (USE_MOCK) return mockMasterApi.listVendors()
    return (await api.list<Vendor>('/ssp-mst-assets-maker', { q })).data
  },
  async listEngineers(makercode: string): Promise<Engineer[]> {
    if (USE_MOCK) return mockMasterApi.listEngineers(makercode)
    return (await api.list<Engineer>('/its-mst-user', { filters: { makercode } })).data
  },
  async listCharges(makercode = ''): Promise<Charge[]> {
    if (USE_MOCK) return mockMasterApi.listCharges()
    return (await api.list<Charge>('/its-mst-charge', { filters: makercode ? { makercode } : {} })).data
  },
  async listAssignRules(): Promise<AssignRule[]> {
    if (USE_MOCK) return mockMasterApi.listAssignRules()
    return (await api.list<AssignRule>('/its-biz-assign')).data
  },
}
