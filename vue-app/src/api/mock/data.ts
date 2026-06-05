/**
 * 模擬資料種子（無後端時的離線示範）
 * 取自 its/app-redesign/data.js（6 張工單涵蓋技師所有狀態 + 廠商 + 費用主檔）。
 * 欄位 1:1 沿用舊系統；狀態碼採 SPEC §10.1。僅在 VITE_USE_MOCK=true 時載入。
 */
import type { Job, Charge, Maker } from '@/types/oss'

// 現場照片佔位（漸層 SVG data-uri）
const IMG = (a: string, b: string): string =>
  'data:image/svg+xml;utf8,' + encodeURIComponent(
    `<svg xmlns='http://www.w3.org/2000/svg' width='160' height='160'><defs><linearGradient id='g' x1='0' y1='0' x2='1' y2='1'><stop offset='0' stop-color='${a}'/><stop offset='1' stop-color='${b}'/></linearGradient></defs><rect width='160' height='160' rx='10' fill='url(%23g)'/><text x='50%' y='54%' font-size='15' fill='white' text-anchor='middle' font-family='sans-serif' opacity='.85'>現場照片</text></svg>`)
export const PHOTO1 = IMG('#5b9eff', '#0066d6')
export const PHOTO2 = IMG('#ffb86b', '#f08a24')
export const PHOTO3 = IMG('#5bd6a8', '#16a36a')

export const CURRENT_USER = {
  username: 'eng_lin', realname: '林志明', itsPost: '3', postName: '維護廠商 · 工程師',
  makercode: 'MK1023', makername: '宏達設備維護', phone: '0912-345-678',
  org: '宏達設備維護有限公司', avatarText: '林',
}

export const CHARGES_MASTER: Charge[] = [
  { chargecode: 'P001', chargename: 'LED 燈管 T8 4 呎', chargetype: '1', chargetype_dictText: '配件費', pricenet: 180, taxrate: 5, chargeclass_dictText: '照明', unit: '支' },
  { chargecode: 'P002', chargename: '壓縮機啟動電容 35μF', chargetype: '1', chargetype_dictText: '配件費', pricenet: 650, taxrate: 5, chargeclass_dictText: '冷凍', unit: '個' },
  { chargecode: 'P003', chargename: 'POS 熱感應印字頭', chargetype: '1', chargetype_dictText: '配件費', pricenet: 1280, taxrate: 5, chargeclass_dictText: '資訊', unit: '個' },
  { chargecode: 'P004', chargename: '冷媒 R134a 補充', chargetype: '1', chargetype_dictText: '配件費', pricenet: 900, taxrate: 5, chargeclass_dictText: '冷凍', unit: '罐' },
  { chargecode: 'S001', chargename: '一般工時（每小時）', chargetype: '2', chargetype_dictText: '服務費', pricenet: 600, taxrate: 5, chargeclass_dictText: '工時', unit: '時' },
  { chargecode: 'S002', chargename: '夜間/假日加班工時', chargetype: '2', chargetype_dictText: '服務費', pricenet: 900, taxrate: 5, chargeclass_dictText: '工時', unit: '時' },
  { chargecode: 'S003', chargename: '緊急到場服務費', chargetype: '2', chargetype_dictText: '服務費', pricenet: 800, taxrate: 5, chargeclass_dictText: '出勤', unit: '次' },
  { chargecode: 'O001', chargename: '交通/運費', chargetype: '3', chargetype_dictText: '其它', pricenet: 300, taxrate: 5, chargeclass_dictText: '雜支', unit: '次' },
]

export const MAKER: Maker = {
  makercode: 'MK1023', name: '宏達設備維護有限公司', classcode_dictText: '冷凍空調', handletype_dictText: '到場維修',
  jobtype_dictText: '維修,保養,安裝', work24h: '02', workstarttime: '08:30', workendtime: '21:00', respondHours: 1,
  sla: [
    { lv: '一般', start: 4, end: 24, dot: 'gray' },
    { lv: '重要', start: 2, end: 8, dot: 'warn' },
    { lv: '緊急', start: 1, end: 4, dot: 'danger' },
  ],
  contacts: [
    { contacts: '陳大維', tel: '02-2756-1234', role: '第一聯絡人' },
    { contacts: '王淑芬', tel: '02-2756-5678', role: '第二聯絡人' },
    { emergcontacts: '24H 派遣中心', emergtel: '0800-200-100', role: '緊急聯絡人', urgent: true },
  ],
}

export const ORDERS: Job[] = [
  { id: 'J-0001', jobcode: 'OSS24060001', state: '3', jobtype: '1', priority: '3',
    storecode: '7-11 永和門市 (12345)', storename: '7-11 永和門市', address: '新北市永和區永和路一段 12 號',
    createTime: '2026-06-04 08:12', repair: '門市店長 黃小姐', repaircontact: '02-2921-0001',
    jobfrom: '2', assetscode: 'AS-FRZ-009', assetsname: '開放式冷凍櫃 #2',
    depict: '冷凍櫃溫度無法降到 -18°C，內部結霜嚴重，冰品已開始軟化，需盡快處理以免報廢。', appendix: [PHOTO1, PHOTO2],
    subjob: { subjobcode: 'SUB-0001-1', state: '3', completestate: '', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '',
      receivingtimeex: '2026-06-04 09:12', receivingtimeact: '', overreceiving: '', startworktimeex: '2026-06-04 11:12', startworktimeact: '', overstartwork: '', endworktimeex: '2026-06-04 15:12', endworktimeact: '', overendwork: '',
      appointcount: 1, repaircount: 0, partscharge: null, servicecharge: null, discount: null, totalpay: null, svrcptcmfm: '', satisfaction: 0, receipts: [] },
    circulations: [{ circulationtype: '3', type: '派工', createTime: '2026-06-04 08:12', createBy: '系統客服 / 服務台', makercode: '宏達設備維護', content: '已將工單派發至貴司，請於 1 小時內接單。', appendix: [] }] },

  { id: 'J-0002', jobcode: 'OSS24060002', state: '4', jobtype: '1', priority: '2',
    storecode: '7-11 中山門市 (22871)', storename: '7-11 中山門市', address: '台北市中山區南京東路二段 88 號',
    createTime: '2026-06-04 07:40', repair: '副店長 張先生', repaircontact: '02-2511-2200',
    jobfrom: '1', assetscode: 'AS-POS-014', assetsname: 'POS 收銀機 1 號',
    depict: 'POS 收據列印出現斷字、紙張卡住，已影響結帳速度。', appendix: [PHOTO3],
    subjob: { subjobcode: 'SUB-0002-1', state: '4', completestate: '', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '林志明',
      receivingtimeex: '2026-06-04 08:40', receivingtimeact: '2026-06-04 08:05', overreceiving: '02', startworktimeex: '2026-06-04 09:40', startworktimeact: '', overstartwork: '', endworktimeex: '2026-06-04 12:40', endworktimeact: '', overendwork: '',
      appointcount: 1, repaircount: 0, partscharge: null, servicecharge: null, discount: null, totalpay: null, svrcptcmfm: '', satisfaction: 0, receipts: [] },
    circulations: [
      { circulationtype: '3', type: '派工', createTime: '2026-06-04 07:40', createBy: '服務台', makercode: '宏達設備維護', content: '請協助處理 POS 列印異常。', appendix: [] },
      { circulationtype: '4', type: '接單', createTime: '2026-06-04 08:05', createBy: '林志明', makercode: '宏達設備維護', content: '已接單，預計上午到場。', appendix: [] }] },

  { id: 'J-0003', jobcode: 'OSS24060003', state: '5', jobtype: '2', priority: '1',
    storecode: '7-11 板橋門市 (30562)', storename: '7-11 板橋門市', address: '新北市板橋區文化路一段 25 號',
    createTime: '2026-06-03 16:20', repair: '店長 李小姐', repaircontact: '02-2960-3300',
    jobfrom: '3', assetscode: 'AS-SGN-003', assetsname: '門口招牌燈箱',
    depict: '招牌右側燈管不亮，夜間辨識度不足，安排例行保養時一併更換。', appendix: [],
    subjob: { subjobcode: 'SUB-0003-1', state: '5', completestate: '', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '林志明',
      receivingtimeex: '2026-06-03 17:20', receivingtimeact: '2026-06-03 16:45', overreceiving: '02', startworktimeex: '2026-06-04 09:00', startworktimeact: '2026-06-04 09:05', overstartwork: '02', endworktimeex: '2026-06-04 18:00', endworktimeact: '', overendwork: '',
      appointcount: 1, repaircount: 0, partscharge: null, servicecharge: null, discount: null, totalpay: null, svrcptcmfm: '', satisfaction: 0, receipts: [] },
    circulations: [
      { circulationtype: '3', type: '派工', createTime: '2026-06-03 16:20', createBy: '服務台', makercode: '宏達設備維護', content: '例行保養＋燈管更換。', appendix: [] },
      { circulationtype: '4', type: '接單', createTime: '2026-06-03 16:45', createBy: '林志明', makercode: '宏達設備維護', content: '已接單。', appendix: [] },
      { circulationtype: '90', type: '開始作業', createTime: '2026-06-04 09:05', createBy: '林志明', makercode: '宏達設備維護', content: '已到場開始作業。', appendix: [] }] },

  { id: 'J-0004', jobcode: 'OSS24060004', state: '8.5', jobtype: '1', priority: '2',
    storecode: '7-11 信義門市 (44120)', storename: '7-11 信義門市', address: '台北市信義區松壽路 11 號',
    createTime: '2026-06-02 10:00', repair: '店長 周先生', repaircontact: '02-8780-4400',
    jobfrom: '1', assetscode: 'AS-AC-021', assetsname: '營業區分離式冷氣', depict: '冷氣不冷、室內機滴水。', appendix: [],
    subjob: { subjobcode: 'SUB-0004-1', state: '8.5', completestate: '1', completestate_dictText: '已完工', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '林志明',
      receivingtimeex: '2026-06-02 11:00', receivingtimeact: '2026-06-02 10:30', overreceiving: '02', startworktimeex: '2026-06-02 13:00', startworktimeact: '2026-06-02 13:10', overstartwork: '02', endworktimeex: '2026-06-02 17:00', endworktimeact: '2026-06-02 16:20', overendwork: '02',
      appointcount: 1, repaircount: 0, partscharge: 1550, servicecharge: 1200, discount: 200, totalpay: 2550, reviewcomment: '服務費依合約調整為一般工時 2 小時，請確認。', svrcptcmfm: '', satisfaction: 0,
      receipts: [{ receiptcode: 'RCPT-0004-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換壓縮機啟動電容並補充冷媒，測試運轉正常。', partscharge: 1550, servicecharge: 1200, discount: 200, createTime: '2026-06-02 16:25', createBy: '林志明' }] },
    circulations: [
      { circulationtype: '3', type: '派工', createTime: '2026-06-02 10:00', createBy: '服務台', makercode: '宏達設備維護', content: '冷氣不冷請處理。', appendix: [] },
      { circulationtype: '5', type: '完工回報', createTime: '2026-06-02 16:25', createBy: '林志明', makercode: '宏達設備維護', content: '已完工並提交回執。', appendix: [PHOTO1] },
      { circulationtype: '95', type: '費用調整', createTime: '2026-06-03 09:10', createBy: '審核人員 / 總部', makercode: '', content: '服務費調整為 1,200 元，請廠商確認。', appendix: [] }] },

  { id: 'J-0005', jobcode: 'OSS24060005', state: '6', jobtype: '1', priority: '1',
    storecode: '7-11 大安門市 (51008)', storename: '7-11 大安門市', address: '台北市大安區復興南路一段 5 號',
    createTime: '2026-06-01 14:00', repair: '店長 吳小姐', repaircontact: '02-2700-5500',
    jobfrom: '2', assetscode: 'AS-DRK-007', assetsname: '飲料冷藏櫃', depict: '冷藏櫃門封條老化導致溫度偏高。', appendix: [],
    subjob: { subjobcode: 'SUB-0005-1', state: '6', completestate: '1', completestate_dictText: '已完工', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '林志明',
      receivingtimeex: '2026-06-01 15:00', receivingtimeact: '2026-06-01 14:20', overreceiving: '02', startworktimeex: '2026-06-01 16:00', startworktimeact: '2026-06-01 16:30', overstartwork: '01', endworktimeex: '2026-06-01 19:00', endworktimeact: '2026-06-01 18:10', overendwork: '02',
      appointcount: 1, repaircount: 0, partscharge: 450, servicecharge: 600, discount: 0, totalpay: 1050, svrcptcmfm: '01', satisfaction: 50, satisfactiontiptext: '服務態度佳,處理快速',
      receipts: [{ receiptcode: 'RCPT-0005-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換門封條一組，測試密閉良好，溫度回復正常。', partscharge: 450, servicecharge: 600, discount: 0, createTime: '2026-06-01 18:05', createBy: '林志明' }] },
    circulations: [
      { circulationtype: '3', type: '派工', createTime: '2026-06-01 14:00', createBy: '服務台', makercode: '宏達設備維護', content: '封條老化請更換。', appendix: [] },
      { circulationtype: '5', type: '完工回報', createTime: '2026-06-01 18:05', createBy: '林志明', makercode: '宏達設備維護', content: '已完工。', appendix: [PHOTO3] },
      { circulationtype: '6', type: '結算', createTime: '2026-06-01 18:40', createBy: '系統', makercode: '', content: '回執已確認，工單完工。', appendix: [] }] },

  { id: 'J-0006', jobcode: 'OSS24060006', state: '8', jobtype: '1', priority: '2',
    storecode: '7-11 士林門市 (60233)', storename: '7-11 士林門市', address: '台北市士林區中正路 200 號',
    createTime: '2026-05-31 09:30', repair: '店長 蔡先生', repaircontact: '02-2880-6600',
    jobfrom: '1', assetscode: 'AS-OVN-002', assetsname: '熱食烤箱', depict: '烤箱無法加熱。', appendix: [],
    subjob: { subjobcode: 'SUB-0006-1', state: '8', completestate: '2', completestate_dictText: '部分完工', handletype: '1', makercode: 'MK1023', makername: '宏達設備維護', makertype: '2', engineer: '林志明',
      receivingtimeex: '2026-05-31 10:30', receivingtimeact: '2026-05-31 10:00', overreceiving: '02', startworktimeex: '2026-05-31 13:00', startworktimeact: '2026-05-31 14:30', overstartwork: '01', endworktimeex: '2026-05-31 17:00', endworktimeact: '2026-05-31 16:50', overendwork: '02',
      appointcount: 2, repaircount: 1, partscharge: 0, servicecharge: 800, discount: 0, totalpay: 800, reviewcomment: '回執未附更換零件照片，且故障原因描述不足，請補件後重新提交。', refusereason: '', svrcptcmfm: '03', satisfaction: 0,
      receipts: [{ receiptcode: 'RCPT-0006-1', servicetype_dictText: '現場維修', reason_dictText: '原因不明', handleclass_dictText: '暫時處理', completestate_dictText: '部分完工', content: '初步檢測為加熱管異常，已暫時處理，待備料更換。', partscharge: 0, servicecharge: 800, discount: 0, createTime: '2026-05-31 16:45', createBy: '林志明' }] },
    circulations: [
      { circulationtype: '3', type: '派工', createTime: '2026-05-31 09:30', createBy: '服務台', makercode: '宏達設備維護', content: '烤箱無法加熱。', appendix: [] },
      { circulationtype: '5', type: '完工回報', createTime: '2026-05-31 16:45', createBy: '林志明', makercode: '宏達設備維護', content: '已暫時處理。', appendix: [] },
      { circulationtype: '94', type: '駁回', createTime: '2026-06-01 08:30', createBy: '審核人員 / 總部', makercode: '', content: '回執資料不足，退回補件。', appendix: [] }] },
]
