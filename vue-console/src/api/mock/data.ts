/**
 * 模擬資料種子（無後端時的離線示範）
 *
 * 取自 its/admin-redesign/data.js（12 張工單涵蓋全生命週期 + 廠商/工程師/費用）。
 * 欄位 1:1 沿用舊系統；狀態碼採 SPEC §10.1。僅在 VITE_USE_MOCK=true 時載入。
 */
import type { Job, Vendor, Engineer, Charge, AssignRule, Circulation } from '@/types/oss'

const C = (type: string, t: string, by: string, content: string, maker = ''): Circulation =>
  ({ type, createTime: t, createBy: by, makercode: maker, content })

export const VENDORS: Vendor[] = [
  { makercode: 'MK1023', name: '宏達設備維護', classcode_dictText: '冷凍空調', handletype: '1', tel: '02-2756-1234',
    contacts: '陳大維', work24h: false, workstart: '08:30', workend: '21:00', respond: 1,
    sla: { '1': { s: 4, e: 24 }, '2': { s: 2, e: 8 }, '3': { s: 1, e: 4 } } },
  { makercode: 'MK1088', name: '全能電器服務', classcode_dictText: '資訊設備', handletype: '1', tel: '02-2999-5678',
    contacts: '林佳穎', work24h: true, workstart: '00:00', workend: '24:00', respond: 1,
    sla: { '1': { s: 3, e: 12 }, '2': { s: 2, e: 6 }, '3': { s: 1, e: 3 } } },
  { makercode: 'MK1140', name: '明潔照明工程', classcode_dictText: '照明招牌', handletype: '1', tel: '02-2511-3344',
    contacts: '王俊豪', work24h: false, workstart: '09:00', workend: '18:00', respond: 2,
    sla: { '1': { s: 6, e: 48 }, '2': { s: 4, e: 24 }, '3': { s: 2, e: 8 } } },
]

export const ENGINEERS: Record<string, Engineer[]> = {
  MK1023: [{ code: 'E01', name: '林志明' }, { code: 'E02', name: '吳建宏' }],
  MK1088: [{ code: 'E11', name: '張庭瑋' }, { code: 'E12', name: '李冠霖' }],
  MK1140: [{ code: 'E21', name: '黃柏睿' }],
}

export const CHARGES_MASTER: Charge[] = [
  { chargecode: 'P001', chargename: 'LED 燈管 T8 4 呎', chargetype: '1', chargetype_dictText: '配件費', pricenet: 180, taxrate: 5, unit: '支' },
  { chargecode: 'P002', chargename: '壓縮機啟動電容 35μF', chargetype: '1', chargetype_dictText: '配件費', pricenet: 650, taxrate: 5, unit: '個' },
  { chargecode: 'P003', chargename: 'POS 熱感應印字頭', chargetype: '1', chargetype_dictText: '配件費', pricenet: 1280, taxrate: 5, unit: '個' },
  { chargecode: 'S001', chargename: '一般工時（每小時）', chargetype: '2', chargetype_dictText: '服務費', pricenet: 600, taxrate: 5, unit: '時' },
  { chargecode: 'S003', chargename: '緊急到場服務費', chargetype: '2', chargetype_dictText: '服務費', pricenet: 800, taxrate: 5, unit: '次' },
  { chargecode: 'O001', chargename: '交通/運費', chargetype: '3', chargetype_dictText: '其它', pricenet: 300, taxrate: 5, unit: '次' },
]

export const ASSIGN_RULES: AssignRule[] = [
  { id: 'AR1', store: '7-11 永和門市', handletype: '到場維修', vendor: '宏達設備維護', orderlevel: 1, remarks: '冷凍空調優先' },
  { id: 'AR2', store: '7-11 中山門市', handletype: '到場維修', vendor: '全能電器服務', orderlevel: 1, remarks: '資訊設備' },
  { id: 'AR3', store: '7-11 大安門市', handletype: '到場維修', vendor: '明潔照明工程', orderlevel: 2, remarks: '招牌照明' },
]

const blank = {
  makercode: '', makername: '', engineer: '', handletype: '', completestate: '',
  receivingtimeex: '', receivingtimeact: '', startworktimeex: '', startworktimeact: '', endworktimeex: '', endworktimeact: '',
  overreceiving: '', overstartwork: '', overendwork: '', repaircount: 0, appointcount: 0,
  partscharge: null, servicecharge: null, discount: null, totalpay: null, svrcptcmfm: '', satisfaction: 0,
}

export const ORDERS: Job[] = [
  { id: 'J-1001', jobcode: 'OSS24060011', state: '1', subjobcode: '', jobtype: '1', priority: '3', jobfrom: '1',
    storecode: '12345', storename: '7-11 永和門市', storegroup: '雙北一區', address: '新北市永和區永和路一段 12 號',
    assetscode: 'AS-FRZ-009', assetsname: '開放式冷凍櫃 #2', model: 'FRZ-2000', depict: '冷凍櫃無法降溫，內部結霜嚴重，冰品開始軟化。',
    repair: '店長 黃小姐', repaircontact: '02-2921-0001', createTime: '2026-06-04 08:12', createBy: '門市報修', ...blank,
    circulations: [C('報修', '2026-06-04 08:12', '門市報修', '冷凍櫃故障報修')], receipts: [] },
  { id: 'J-1002', jobcode: 'OSS24060012', state: '1', subjobcode: '', jobtype: '1', priority: '2', jobfrom: '1',
    storecode: '22871', storename: '7-11 中山門市', storegroup: '雙北一區', address: '台北市中山區南京東路二段 88 號',
    assetscode: 'AS-POS-014', assetsname: 'POS 收銀機 1 號', model: 'POS-X3', depict: '收據列印斷字、卡紙，影響結帳。',
    repair: '副店長 張先生', repaircontact: '02-2511-2200', createTime: '2026-06-04 07:40', createBy: '客服建單', ...blank,
    circulations: [C('報修', '2026-06-04 07:40', '客服建單', 'POS 列印異常')], receipts: [] },
  { id: 'J-1003', jobcode: 'OSS24060008', state: '3', subjobcode: 'SUB-08-1', jobtype: '1', priority: '3', jobfrom: '1',
    storecode: '30562', storename: '7-11 板橋門市', storegroup: '雙北二區', address: '新北市板橋區文化路一段 25 號',
    assetscode: 'AS-AC-021', assetsname: '營業區分離式冷氣', model: 'AC-5K', depict: '冷氣不冷、室內機滴水。',
    repair: '店長 李小姐', repaircontact: '02-2960-3300', createTime: '2026-06-04 06:30', createBy: '門市報修', ...blank,
    makercode: 'MK1023', makername: '宏達設備維護', handletype: '1',
    receivingtimeex: '2026-06-04 07:30', startworktimeex: '2026-06-04 09:30', endworktimeex: '2026-06-04 13:30', overreceiving: '01',
    repaircount: 1, appointcount: 1, subcreateby: '周雅婷', subcreatetime: '2026-06-04 06:35',
    circulations: [C('報修', '2026-06-04 06:30', '門市報修', '冷氣故障'), C('派工', '2026-06-04 06:35', '周雅婷', '已派工宏達設備維護', 'MK1023')], receipts: [] },
  { id: 'J-1004', jobcode: 'OSS24060007', state: '4', subjobcode: 'SUB-07-1', jobtype: '2', priority: '1', jobfrom: '3',
    storecode: '51008', storename: '7-11 大安門市', storegroup: '雙北一區', address: '台北市大安區復興南路一段 5 號',
    assetscode: 'AS-SGN-003', assetsname: '門口招牌燈箱', model: 'SGN-LED', depict: '招牌右側燈管不亮，安排保養一併更換。',
    repair: '店長 吳小姐', repaircontact: '02-2700-5500', createTime: '2026-06-03 16:20', createBy: '系統派發', ...blank,
    makercode: 'MK1140', makername: '明潔照明工程', engineer: '黃柏睿', handletype: '1',
    receivingtimeex: '2026-06-03 22:20', receivingtimeact: '2026-06-03 17:00', startworktimeex: '2026-06-04 09:00', endworktimeex: '2026-06-04 18:00', overreceiving: '02',
    appointcount: 1, subcreateby: '周雅婷', subcreatetime: '2026-06-03 16:25',
    circulations: [C('派工', '2026-06-03 16:25', '周雅婷', '派工明潔照明', 'MK1140'), C('接單', '2026-06-03 17:00', '黃柏睿', '已接單', 'MK1140')], receipts: [] },
  { id: 'J-1005', jobcode: 'OSS24060006', state: '5', subjobcode: 'SUB-06-1', jobtype: '1', priority: '2', jobfrom: '1',
    storecode: '60233', storename: '7-11 信義門市', storegroup: '雙北一區', address: '台北市信義區松壽路 11 號',
    assetscode: 'AS-DRK-007', assetsname: '飲料冷藏櫃', model: 'DRK-450', depict: '冷藏櫃門封條老化導致溫度偏高。',
    repair: '店長 周先生', repaircontact: '02-8780-4400', createTime: '2026-06-03 10:00', createBy: '門市報修', ...blank,
    makercode: 'MK1023', makername: '宏達設備維護', engineer: '吳建宏', handletype: '1',
    receivingtimeex: '2026-06-03 11:00', receivingtimeact: '2026-06-03 10:30', startworktimeex: '2026-06-03 13:00', startworktimeact: '2026-06-03 13:10', endworktimeex: '2026-06-04 17:00', overreceiving: '02', overstartwork: '02',
    appointcount: 1, subcreateby: '周雅婷', subcreatetime: '2026-06-03 10:05',
    circulations: [C('派工', '2026-06-03 10:05', '周雅婷', '派工宏達', 'MK1023'), C('接單', '2026-06-03 10:30', '吳建宏', '已接單', 'MK1023'), C('開始作業', '2026-06-03 13:10', '吳建宏', '到場開始', 'MK1023')], receipts: [] },
  { id: 'J-1006', jobcode: 'OSS24060005', state: '6', subjobcode: 'SUB-05-1', jobtype: '1', priority: '2', jobfrom: '1',
    storecode: '44120', storename: '7-11 士林門市', storegroup: '雙北二區', address: '台北市士林區中正路 200 號',
    assetscode: 'AS-OVN-002', assetsname: '熱食烤箱', model: 'OVN-700', depict: '烤箱無法加熱。',
    repair: '店長 蔡先生', repaircontact: '02-2880-6600', createTime: '2026-06-02 09:30', createBy: '門市報修', ...blank,
    makercode: 'MK1088', makername: '全能電器服務', engineer: '張庭瑋', handletype: '1', completestate: '1',
    receivingtimeex: '2026-06-02 10:30', receivingtimeact: '2026-06-02 10:00', startworktimeex: '2026-06-02 13:00', startworktimeact: '2026-06-02 12:50', endworktimeex: '2026-06-02 17:00', endworktimeact: '2026-06-02 15:40', overreceiving: '02', overstartwork: '02', overendwork: '02',
    appointcount: 1, partscharge: 1280, servicecharge: 600, discount: 0, totalpay: 1880, svrcptcmfm: '02', subcreateby: '周雅婷', subcreatetime: '2026-06-02 09:35',
    circulations: [C('派工', '2026-06-02 09:35', '周雅婷', '派工全能', 'MK1088'), C('接單', '2026-06-02 10:00', '張庭瑋', '已接單', 'MK1088'), C('完工回報', '2026-06-02 15:40', '張庭瑋', '更換印字頭，測試列印正常', 'MK1088')],
    receipts: [{ receiptcode: 'RCPT-05-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換 POS 熱感應印字頭，測試列印清晰正常。', partscharge: 1280, servicecharge: 600, discount: 0, createTime: '2026-06-02 15:40', createBy: '張庭瑋', charges: [{ chargename: 'POS 熱感應印字頭', chargetype_dictText: '配件費', qty: 1, price: 1280, discount: 0 }, { chargename: '一般工時（每小時）', chargetype_dictText: '服務費', qty: 1, price: 600, discount: 0 }] }] },
  { id: 'J-1007', jobcode: 'OSS24060004', state: '6', subjobcode: 'SUB-04-1', jobtype: '1', priority: '1', jobfrom: '1',
    storecode: '70551', storename: '7-11 內湖門市', storegroup: '雙北二區', address: '台北市內湖區成功路四段 18 號',
    assetscode: 'AS-FRZ-015', assetsname: '冷凍冰櫃', model: 'FRZ-1500', depict: '冰櫃結霜異常。',
    repair: '店長 鄭小姐', repaircontact: '02-2790-7700', createTime: '2026-06-01 14:00', createBy: '門市報修', ...blank,
    makercode: 'MK1023', makername: '宏達設備維護', engineer: '林志明', handletype: '1', completestate: '1',
    receivingtimeex: '2026-06-01 18:00', receivingtimeact: '2026-06-01 14:30', startworktimeex: '2026-06-01 20:00', startworktimeact: '2026-06-01 20:30', endworktimeex: '2026-06-02 14:00', endworktimeact: '2026-06-02 11:00', overreceiving: '02', overstartwork: '01', overendwork: '02',
    appointcount: 1, partscharge: 650, servicecharge: 600, discount: 100, totalpay: 1150, svrcptcmfm: '02', subcreateby: '周雅婷', subcreatetime: '2026-06-01 14:05',
    circulations: [C('派工', '2026-06-01 14:05', '周雅婷', '派工宏達', 'MK1023'), C('完工回報', '2026-06-02 11:00', '林志明', '更換啟動電容', 'MK1023')],
    receipts: [{ receiptcode: 'RCPT-04-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換壓縮機啟動電容，運轉降溫正常。', partscharge: 650, servicecharge: 600, discount: 100, createTime: '2026-06-02 11:00', createBy: '林志明', charges: [{ chargename: '壓縮機啟動電容 35μF', chargetype_dictText: '配件費', qty: 1, price: 650, discount: 0 }, { chargename: '一般工時（每小時）', chargetype_dictText: '服務費', qty: 1, price: 600, discount: 100 }] }] },
  { id: 'J-1008', jobcode: 'OSS24060003', state: '8.5', subjobcode: 'SUB-03-1', jobtype: '1', priority: '2', jobfrom: '1',
    storecode: '80012', storename: '7-11 三重門市', storegroup: '雙北二區', address: '新北市三重區重新路三段 50 號',
    assetscode: 'AS-AC-030', assetsname: '分離式冷氣（後場）', model: 'AC-3K', depict: '冷氣不冷。',
    repair: '店長 許先生', repaircontact: '02-2971-8800', createTime: '2026-05-31 10:00', createBy: '門市報修', ...blank,
    makercode: 'MK1023', makername: '宏達設備維護', engineer: '林志明', handletype: '1', completestate: '1',
    receivingtimeex: '2026-05-31 11:00', receivingtimeact: '2026-05-31 10:30', startworktimeex: '2026-05-31 13:00', startworktimeact: '2026-05-31 13:10', endworktimeex: '2026-05-31 17:00', endworktimeact: '2026-05-31 16:20', overreceiving: '02', overstartwork: '02', overendwork: '02',
    appointcount: 1, partscharge: 1550, servicecharge: 1200, discount: 200, totalpay: 2550, svrcptcmfm: '02', subcreateby: '周雅婷', subcreatetime: '2026-05-31 10:05', reviewcomment: '服務費依合約調整為一般工時 2 小時，待廠商確認。',
    circulations: [C('派工', '2026-05-31 10:05', '周雅婷', '派工宏達', 'MK1023'), C('完工回報', '2026-05-31 16:20', '林志明', '更換電容並補冷媒', 'MK1023'), C('費用調整', '2026-06-01 09:10', '周雅婷', '服務費調整待廠商確認')],
    receipts: [{ receiptcode: 'RCPT-03-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換啟動電容並補充冷媒，測試正常。', partscharge: 1550, servicecharge: 1200, discount: 200, createTime: '2026-05-31 16:25', createBy: '林志明', charges: [] }] },
  { id: 'J-1009', jobcode: 'OSS24060002', state: '9', subjobcode: 'SUB-02-1', jobtype: '1', priority: '1', jobfrom: '1',
    storecode: '90334', storename: '7-11 新莊門市', storegroup: '雙北二區', address: '新北市新莊區中正路 300 號',
    assetscode: 'AS-DRK-022', assetsname: '飲料冷藏櫃 B', model: 'DRK-450', depict: '溫度偏高。',
    repair: '店長 簡小姐', repaircontact: '02-2992-9900', createTime: '2026-05-29 11:00', createBy: '門市報修', ...blank,
    makercode: 'MK1023', makername: '宏達設備維護', engineer: '林志明', handletype: '1', completestate: '1',
    receivingtimeex: '2026-05-29 15:00', receivingtimeact: '2026-05-29 11:30', startworktimeex: '2026-05-29 17:00', startworktimeact: '2026-05-29 17:10', endworktimeex: '2026-05-30 11:00', endworktimeact: '2026-05-30 09:00', overreceiving: '02', overstartwork: '02', overendwork: '02',
    appointcount: 1, partscharge: 450, servicecharge: 600, discount: 0, totalpay: 1050, svrcptcmfm: '01', satisfaction: 50, satisfactiontiptext: '服務態度佳,處理快速', subcreateby: '周雅婷', subcreatetime: '2026-05-29 11:05', reviewcomment: '費用合理，審批通過。', approver: '王經理', approveTime: '2026-05-30 14:00',
    circulations: [C('派工', '2026-05-29 11:05', '周雅婷', '派工宏達', 'MK1023'), C('完工回報', '2026-05-30 09:00', '林志明', '更換門封條', 'MK1023'), C('簽核通過', '2026-05-30 14:00', '王經理', '費用合理，審批通過')],
    receipts: [{ receiptcode: 'RCPT-02-1', servicetype_dictText: '更換零件', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '更換門封條一組，密閉正常。', partscharge: 450, servicecharge: 600, discount: 0, createTime: '2026-05-30 09:00', createBy: '林志明', charges: [] }] },
  { id: 'J-1010', jobcode: 'OSS24060001', state: '10', subjobcode: 'SUB-01-1', jobtype: '2', priority: '1', jobfrom: '3',
    storecode: '10220', storename: '7-11 松山門市', storegroup: '雙北一區', address: '台北市松山區八德路四段 100 號',
    assetscode: 'AS-SGN-008', assetsname: '騎樓招牌', model: 'SGN-LED', depict: '例行招牌保養。',
    repair: '店長 高先生', repaircontact: '02-2747-1100', createTime: '2026-05-26 09:00', createBy: '系統派發', ...blank,
    makercode: 'MK1140', makername: '明潔照明工程', engineer: '黃柏睿', handletype: '1', completestate: '1',
    receivingtimeex: '2026-05-26 15:00', receivingtimeact: '2026-05-26 09:40', startworktimeex: '2026-05-26 18:00', startworktimeact: '2026-05-26 14:00', endworktimeex: '2026-05-27 09:00', endworktimeact: '2026-05-26 16:00', overreceiving: '02', overstartwork: '02', overendwork: '02',
    appointcount: 1, partscharge: 360, servicecharge: 600, discount: 0, totalpay: 960, svrcptcmfm: '01', satisfaction: 40, subcreateby: '周雅婷', subcreatetime: '2026-05-26 09:05', reviewcomment: '通過', approver: '王經理', approveTime: '2026-05-27 10:00', settlecomment: '2026-05 月結，已撥款。',
    circulations: [C('完工回報', '2026-05-26 16:00', '黃柏睿', '保養完成', 'MK1140'), C('簽核通過', '2026-05-27 10:00', '王經理', '通過'), C('結算', '2026-05-31 17:00', '財務', '月結撥款')],
    receipts: [{ receiptcode: 'RCPT-01-1', servicetype_dictText: '保養清潔', reason_dictText: '自然耗損', handleclass_dictText: '已修復', completestate_dictText: '已完工', content: '招牌清潔＋更換燈管 2 支。', partscharge: 360, servicecharge: 600, discount: 0, createTime: '2026-05-26 16:00', createBy: '黃柏睿', charges: [] }] },
  { id: 'J-1011', jobcode: 'OSS24059988', state: '8', subjobcode: 'SUB-88-1', jobtype: '1', priority: '2', jobfrom: '1',
    storecode: '11290', storename: '7-11 文山門市', storegroup: '雙北一區', address: '台北市文山區木柵路二段 60 號',
    assetscode: 'AS-OVN-009', assetsname: '熱食蒸櫃', model: 'STM-300', depict: '蒸櫃漏水。',
    repair: '店長 范先生', repaircontact: '02-2236-1100', createTime: '2026-05-28 10:00', createBy: '門市報修', ...blank,
    makercode: 'MK1088', makername: '全能電器服務', engineer: '李冠霖', handletype: '1', completestate: '2',
    receivingtimeex: '2026-05-28 13:00', receivingtimeact: '2026-05-28 10:30', startworktimeex: '2026-05-28 16:00', startworktimeact: '2026-05-28 17:30', endworktimeex: '2026-05-29 10:00', endworktimeact: '2026-05-28 19:00', overreceiving: '02', overstartwork: '01', overendwork: '02',
    repaircount: 1, appointcount: 2, partscharge: 0, servicecharge: 800, discount: 0, totalpay: 800, svrcptcmfm: '03', subcreateby: '周雅婷', subcreatetime: '2026-05-28 10:05', reviewcomment: '回執未附更換零件照片，故障原因描述不足，退回補件。',
    circulations: [C('派工', '2026-05-28 10:05', '周雅婷', '派工全能', 'MK1088'), C('完工回報', '2026-05-28 19:00', '李冠霖', '暫時處理', 'MK1088'), C('駁回', '2026-05-29 08:30', '王經理', '資料不足，退回補件')],
    receipts: [{ receiptcode: 'RCPT-88-1', servicetype_dictText: '現場維修', reason_dictText: '原因不明', handleclass_dictText: '暫時處理', completestate_dictText: '部分完工', content: '初步檢測為排水管阻塞，暫時處理，待備料。', partscharge: 0, servicecharge: 800, discount: 0, createTime: '2026-05-28 19:00', createBy: '李冠霖', charges: [] }] },
  { id: 'J-1012', jobcode: 'OSS24059977', state: '99', subjobcode: '', jobtype: '1', priority: '1', jobfrom: '1',
    storecode: '12044', storename: '7-11 萬華門市', storegroup: '雙北一區', address: '台北市萬華區西園路一段 8 號',
    assetscode: 'AS-DRK-031', assetsname: '冷藏櫃 C', model: 'DRK-450', depict: '重複報修，門市自行排除。',
    repair: '店長 賴小姐', repaircontact: '02-2306-2200', createTime: '2026-05-27 15:00', createBy: '門市報修', ...blank,
    cancelreason: '門市自行排除，重複報修作廢。',
    circulations: [C('報修', '2026-05-27 15:00', '門市報修', '冷藏櫃異常'), C('作廢', '2026-05-27 16:00', '周雅婷', '門市自行排除，作廢')], receipts: [] },
]

export const CURRENT_USER = { display_name: '周雅婷', post: '內勤 / 督導' }
