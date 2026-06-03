-- seeder_ware_house.sql — 倉庫主檔示範資料（僅 DEV）
-- 以 ware_house_code 為自然鍵 upsert，重跑安全。
INSERT INTO its_mst_ware_house (ware_house_code, ware_house_name, zipcode, address, person, telephoneno, mailaddress, business_no, creator)
VALUES
    ('WH001', '臺北物流中心', '104', '臺北市中山區民生東路三段',   '王大明', '02-2712-0001', 'wh001@its.example', '711', 'seed'),
    ('WH002', '桃園物流中心', '330', '桃園市桃園區中正路一段',     '李美華', '03-3360-0002', 'wh002@its.example', '711', 'seed'),
    ('WH003', '臺中物流中心', '407', '臺中市西屯區臺灣大道三段',   '陳志強', '04-2358-0003', 'wh003@its.example', '711', 'seed'),
    ('WH004', '臺南物流中心', '710', '臺南市永康區中山南路',       '林淑芬', '06-3025-0004', 'wh004@its.example', '711', 'seed'),
    ('WH005', '高雄物流中心', '807', '高雄市三民區九如二路',       '張俊雄', '07-3850-0005', 'wh005@its.example', '711', 'seed')
ON CONFLICT (ware_house_code) DO NOTHING;
