/**
 * 主檔 API（技師端）— 費用主檔 / 廠商資訊
 *   GET /its-mst-charge?makercode=&jobtypecode=&state=0
 *   GET /ssp-mst-assets-maker?makercode=
 */
import { api } from '@/lib/api'
import type { Charge, Maker } from '@/types/oss'
import { mockMasterApi } from '@/api/mock'

const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'

export const masterApi = {
  async listCharges(makercode = ''): Promise<Charge[]> {
    if (USE_MOCK) return mockMasterApi.listCharges()
    return (await api.list<Charge>('/its-mst-charge', { filters: { state: '0', ...(makercode ? { makercode } : {}) }, pageSize: 600 })).data
  },
  async getMaker(makercode = ''): Promise<Maker> {
    if (USE_MOCK) return mockMasterApi.getMaker()
    const res = await api.list<Maker>('/ssp-mst-assets-maker', { filters: makercode ? { makercode } : {} })
    return res.data[0] as Maker
  },
}
