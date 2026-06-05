-- 000007_legacy_indexes.up.sql — 為 175 張舊表的 ExactFilters + 排序欄建 btree 索引
-- 由 .spec/gen_indexes.py 產生；共 174 張表 / 674 條索引。
-- 等值過濾（?col=value）與 ORDER BY 走 btree；模糊搜尋（?q= ILIKE）若要加速需另建 pg_trgm GIN。

-- ssp_mst_assets
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_sys_org_code ON "ssp_mst_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_class_code ON "ssp_mst_assets" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_sup_cd ON "ssp_mst_assets" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_cd ON "ssp_mst_assets" ("maker_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_create_time ON "ssp_mst_assets" ("create_time");

-- ssp_mst_assets_price
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_price_sys_org_code ON "ssp_mst_assets_price" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_price_state ON "ssp_mst_assets_price" ("state");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_price_dept_code ON "ssp_mst_assets_price" ("dept_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_price_assets_cd ON "ssp_mst_assets_price" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_price_create_time ON "ssp_mst_assets_price" ("create_time");

-- ssp_mst_sync_store_if
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_store_if_sys_org_code ON "ssp_mst_sync_store_if" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_store_if_create_time ON "ssp_mst_sync_store_if" ("create_time");

-- ssp_mst_assets_match_error
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_error_store_code ON "ssp_mst_assets_match_error" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_error_sys_org_code ON "ssp_mst_assets_match_error" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_error_create_time ON "ssp_mst_assets_match_error" ("create_time");

-- ssp_mst_mailcfg
CREATE INDEX IF NOT EXISTS idx_ssp_mst_mailcfg_sys_org_code ON "ssp_mst_mailcfg" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_mailcfg_dept_code ON "ssp_mst_mailcfg" ("dept_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_mailcfg_create_time ON "ssp_mst_mailcfg" ("create_time");

-- ssp_mst_sync_store
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_store_sys_org_code ON "ssp_mst_sync_store" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_store_create_time ON "ssp_mst_sync_store" ("create_time");

-- ssp_mst_assets_class
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_class_sys_org_code ON "ssp_mst_assets_class" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_class_create_time ON "ssp_mst_assets_class" ("create_time");

-- ssp_mst_store
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_store_code ON "ssp_mst_store" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_state ON "ssp_mst_store" ("state");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_jobtype ON "ssp_mst_store" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_supervise ON "ssp_mst_store" ("supervise");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_manager ON "ssp_mst_store" ("manager");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_district_manager ON "ssp_mst_store" ("district_manager");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_district_director ON "ssp_mst_store" ("district_director");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_parent_depart ON "ssp_mst_store" ("parent_depart");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_create_time ON "ssp_mst_store" ("create_time");

-- ssp_mst_assets_refs
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_refs_sys_org_code ON "ssp_mst_assets_refs" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_refs_create_time ON "ssp_mst_assets_refs" ("create_time");

-- ssp_mst_store_temp
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_store_code ON "ssp_mst_store_temp" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_state ON "ssp_mst_store_temp" ("state");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_jobtype ON "ssp_mst_store_temp" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_supervise ON "ssp_mst_store_temp" ("supervise");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_manager ON "ssp_mst_store_temp" ("manager");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_district_manager ON "ssp_mst_store_temp" ("district_manager");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_district_director ON "ssp_mst_store_temp" ("district_director");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_parent_depart ON "ssp_mst_store_temp" ("parent_depart");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_temp_create_time ON "ssp_mst_store_temp" ("create_time");

-- ssp_mst_gift
CREATE INDEX IF NOT EXISTS idx_ssp_mst_gift_sys_org_code ON "ssp_mst_gift" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_gift_class_code ON "ssp_mst_gift" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_gift_create_time ON "ssp_mst_gift" ("create_time");

-- ssp_mst_store_class
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_class_sys_org_code ON "ssp_mst_store_class" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_class_create_time ON "ssp_mst_store_class" ("create_time");

-- ssp_mst_hs_registrant
CREATE INDEX IF NOT EXISTS idx_ssp_mst_hs_registrant_create_time ON "ssp_mst_hs_registrant" ("create_time");

-- ssp_mst_assets_ph
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_ph_sys_org_code ON "ssp_mst_assets_ph" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_ph_status ON "ssp_mst_assets_ph" ("status");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_ph_classcode ON "ssp_mst_assets_ph" ("classcode");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_ph_create_time ON "ssp_mst_assets_ph" ("create_time");

-- ssp_mst_store_point
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_point_store_code ON "ssp_mst_store_point" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_point_sys_org_code ON "ssp_mst_store_point" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_store_point_create_time ON "ssp_mst_store_point" ("create_time");

-- ssp_mst_sync_assets_if_it
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_if_it_sys_org_code ON "ssp_mst_sync_assets_if_it" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_if_it_create_time ON "ssp_mst_sync_assets_if_it" ("create_time");

-- ssp_mst_assets_vendor
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_vendor_sys_org_code ON "ssp_mst_assets_vendor" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_vendor_supclass ON "ssp_mst_assets_vendor" ("supclass");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_vendor_create_time ON "ssp_mst_assets_vendor" ("create_time");

-- ssp_mst_class
CREATE INDEX IF NOT EXISTS idx_ssp_mst_class_sys_org_code ON "ssp_mst_class" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_class_create_time ON "ssp_mst_class" ("create_time");

-- ssp_mst_vendor
CREATE INDEX IF NOT EXISTS idx_ssp_mst_vendor_sys_org_code ON "ssp_mst_vendor" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_vendor_create_time ON "ssp_mst_vendor" ("create_time");

-- ssp_mst_data_sync_sys
CREATE INDEX IF NOT EXISTS idx_ssp_mst_data_sync_sys_sys_org_code ON "ssp_mst_data_sync_sys" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_data_sync_sys_create_time ON "ssp_mst_data_sync_sys" ("create_time");

-- ssp_mst_assets_match_fa
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_fa_sys_org_code ON "ssp_mst_assets_match_fa" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_fa_assets_cd ON "ssp_mst_assets_match_fa" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_match_fa_create_time ON "ssp_mst_assets_match_fa" ("create_time");

-- ssp_mst_assets_org_guarantee
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_org_guarantee_sys_org_code ON "ssp_mst_assets_org_guarantee" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_org_guarantee_org_code ON "ssp_mst_assets_org_guarantee" ("org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_org_guarantee_assets_cd ON "ssp_mst_assets_org_guarantee" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_org_guarantee_create_time ON "ssp_mst_assets_org_guarantee" ("create_time");

-- ssp_mst_problemtype
CREATE INDEX IF NOT EXISTS idx_ssp_mst_problemtype_create_time ON "ssp_mst_problemtype" ("create_time");

-- ssp_mst_custom_depart
CREATE INDEX IF NOT EXISTS idx_ssp_mst_custom_depart_sys_org_code ON "ssp_mst_custom_depart" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_custom_depart_depart_store ON "ssp_mst_custom_depart" ("depart_store");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_custom_depart_depart_supplier ON "ssp_mst_custom_depart" ("depart_supplier");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_custom_depart_depart_service ON "ssp_mst_custom_depart" ("depart_service");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_custom_depart_create_time ON "ssp_mst_custom_depart" ("create_time");

-- ssp_mst_sync_assets_if
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_if_sys_org_code ON "ssp_mst_sync_assets_if" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_if_create_time ON "ssp_mst_sync_assets_if" ("create_time");

-- ssp_mst_sync_assets
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_sys_org_code ON "ssp_mst_sync_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_sync_assets_create_time ON "ssp_mst_sync_assets" ("create_time");

-- ssp_mst_consumable
CREATE INDEX IF NOT EXISTS idx_ssp_mst_consumable_sys_org_code ON "ssp_mst_consumable" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_consumable_class_code ON "ssp_mst_consumable" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_consumable_vendor_code ON "ssp_mst_consumable" ("vendor_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_consumable_create_time ON "ssp_mst_consumable" ("create_time");

-- ssp_mst_assets_maker
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_sys_org_code ON "ssp_mst_assets_maker" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_status ON "ssp_mst_assets_maker" ("status");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_jobtype ON "ssp_mst_assets_maker" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_classcode ON "ssp_mst_assets_maker" ("classcode");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_handletype ON "ssp_mst_assets_maker" ("handletype");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_assets_maker_create_time ON "ssp_mst_assets_maker" ("create_time");

-- ssp_biz_order_d
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_d_sys_org_code ON "ssp_biz_order_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_d_code ON "ssp_biz_order_d" ("code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_d_create_time ON "ssp_biz_order_d" ("create_time");

-- ssp_biz_order_feedback
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_feedback_sys_org_code ON "ssp_biz_order_feedback" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_feedback_create_time ON "ssp_biz_order_feedback" ("create_time");

-- ssp_biz_task_h
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_h_sys_org_code ON "ssp_biz_task_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_h_task_executor ON "ssp_biz_task_h" ("task_executor");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_h_create_time ON "ssp_biz_task_h" ("create_time");

-- ssp_biz_ordervendor_d
CREATE INDEX IF NOT EXISTS idx_ssp_biz_ordervendor_d_store_code ON "ssp_biz_ordervendor_d" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_ordervendor_d_sys_org_code ON "ssp_biz_ordervendor_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_ordervendor_d_status ON "ssp_biz_ordervendor_d" ("status");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_ordervendor_d_vendor_code ON "ssp_biz_ordervendor_d" ("vendor_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_ordervendor_d_create_time ON "ssp_biz_ordervendor_d" ("create_time");

-- ssp_biz_assets_reg_route
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_store_code ON "ssp_biz_assets_reg_route" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_sys_org_code ON "ssp_biz_assets_reg_route" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_class_code ON "ssp_biz_assets_reg_route" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_assets_cd ON "ssp_biz_assets_reg_route" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_under_guarantee ON "ssp_biz_assets_reg_route" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_out_guarantee1 ON "ssp_biz_assets_reg_route" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_out_guarantee2 ON "ssp_biz_assets_reg_route" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_sup_cd ON "ssp_biz_assets_reg_route" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_create_time ON "ssp_biz_assets_reg_route" ("create_time");

-- ssp_biz_order_h
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_h_store_code ON "ssp_biz_order_h" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_h_sys_org_code ON "ssp_biz_order_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_h_requestor ON "ssp_biz_order_h" ("requestor");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_h_approver ON "ssp_biz_order_h" ("approver");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_h_create_time ON "ssp_biz_order_h" ("create_time");

-- ssp_biz_task_d
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_d_sys_org_code ON "ssp_biz_task_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_d_create_time ON "ssp_biz_task_d" ("create_time");

-- ssp_biz_asset_count_plan
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_store_code ON "ssp_biz_asset_count_plan" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_sys_org_code ON "ssp_biz_asset_count_plan" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_counter ON "ssp_biz_asset_count_plan" ("counter");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_count_dept ON "ssp_biz_asset_count_plan" ("count_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_count_reviewer ON "ssp_biz_asset_count_plan" ("count_reviewer");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_count_review_dept ON "ssp_biz_asset_count_plan" ("count_review_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_plan_creater ON "ssp_biz_asset_count_plan" ("plan_creater");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_plan_create_dept ON "ssp_biz_asset_count_plan" ("plan_create_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_create_time ON "ssp_biz_asset_count_plan" ("create_time");

-- ssp_biz_task_def_h
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_h_sys_org_code ON "ssp_biz_task_def_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_h_task_follow_users ON "ssp_biz_task_def_h" ("task_follow_users");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_h_task_executor ON "ssp_biz_task_def_h" ("task_executor");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_h_create_time ON "ssp_biz_task_def_h" ("create_time");

-- ssp_mst_freshness_goods
CREATE INDEX IF NOT EXISTS idx_ssp_mst_freshness_goods_store_code ON "ssp_mst_freshness_goods" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_freshness_goods_sys_org_code ON "ssp_mst_freshness_goods" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_freshness_goods_store_id ON "ssp_mst_freshness_goods" ("store_id");
CREATE INDEX IF NOT EXISTS idx_ssp_mst_freshness_goods_create_time ON "ssp_mst_freshness_goods" ("create_time");

-- ssp_biz_task_def_d
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_d_sys_org_code ON "ssp_biz_task_def_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_def_d_create_time ON "ssp_biz_task_def_d" ("create_time");

-- ssp_biz_assets_trans_info
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_trans_info_store_code ON "ssp_biz_assets_trans_info" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_trans_info_sys_org_code ON "ssp_biz_assets_trans_info" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_trans_info_assets_cd ON "ssp_biz_assets_trans_info" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_trans_info_handle_dept ON "ssp_biz_assets_trans_info" ("handle_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_trans_info_create_time ON "ssp_biz_assets_trans_info" ("create_time");

-- ssp_biz_mkt_gift_stock
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_stock_store_code ON "ssp_biz_mkt_gift_stock" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_stock_sys_org_code ON "ssp_biz_mkt_gift_stock" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_stock_class_code ON "ssp_biz_mkt_gift_stock" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_stock_vendor_code ON "ssp_biz_mkt_gift_stock" ("vendor_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_stock_create_time ON "ssp_biz_mkt_gift_stock" ("create_time");

-- ssp_biz_bill
CREATE INDEX IF NOT EXISTS idx_ssp_biz_bill_store_code ON "ssp_biz_bill" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_bill_sys_org_code ON "ssp_biz_bill" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_bill_requestor ON "ssp_biz_bill" ("requestor");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_bill_dealer ON "ssp_biz_bill" ("dealer");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_bill_create_time ON "ssp_biz_bill" ("create_time");

-- ssp_biz_inventory_manage
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_store_code ON "ssp_biz_inventory_manage" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_sys_org_code ON "ssp_biz_inventory_manage" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_sender ON "ssp_biz_inventory_manage" ("sender");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_sender_dept ON "ssp_biz_inventory_manage" ("sender_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_receiver ON "ssp_biz_inventory_manage" ("receiver");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_receive_dept ON "ssp_biz_inventory_manage" ("receive_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_handler ON "ssp_biz_inventory_manage" ("handler");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_handle_dept ON "ssp_biz_inventory_manage" ("handle_dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_create_time ON "ssp_biz_inventory_manage" ("create_time");

-- ssp_biz_assets_reg_route_bak
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_store_code ON "ssp_biz_assets_reg_route_bak" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_sys_org_code ON "ssp_biz_assets_reg_route_bak" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_class_code ON "ssp_biz_assets_reg_route_bak" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_assets_cd ON "ssp_biz_assets_reg_route_bak" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_under_guarantee ON "ssp_biz_assets_reg_route_bak" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_out_guarantee1 ON "ssp_biz_assets_reg_route_bak" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_out_guarantee2 ON "ssp_biz_assets_reg_route_bak" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_sup_cd ON "ssp_biz_assets_reg_route_bak" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_route_bak_create_time ON "ssp_biz_assets_reg_route_bak" ("create_time");

-- ssp_biz_high_sales_regist
CREATE INDEX IF NOT EXISTS idx_ssp_biz_high_sales_regist_store_code ON "ssp_biz_high_sales_regist" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_high_sales_regist_sys_org_code ON "ssp_biz_high_sales_regist" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_high_sales_regist_registrant ON "ssp_biz_high_sales_regist" ("registrant");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_high_sales_regist_create_time ON "ssp_biz_high_sales_regist" ("create_time");

-- ssp_biz_asset_count_plan_detail
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_detail_store_code ON "ssp_biz_asset_count_plan_detail" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_detail_sys_org_code ON "ssp_biz_asset_count_plan_detail" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_count_plan_detail_create_time ON "ssp_biz_asset_count_plan_detail" ("create_time");

-- ssp_biz_store_point
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_point_store_code ON "ssp_biz_store_point" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_point_sys_org_code ON "ssp_biz_store_point" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_point_point_code ON "ssp_biz_store_point" ("point_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_point_create_time ON "ssp_biz_store_point" ("create_time");

-- ssp_biz_mkt_gift_daysum
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_daysum_store_code ON "ssp_biz_mkt_gift_daysum" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_daysum_sys_org_code ON "ssp_biz_mkt_gift_daysum" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_daysum_code ON "ssp_biz_mkt_gift_daysum" ("code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_daysum_create_time ON "ssp_biz_mkt_gift_daysum" ("create_time");

-- ssp_biz_wkc_order
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_store_code ON "ssp_biz_wkc_order" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_sys_org_code ON "ssp_biz_wkc_order" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_prd_code ON "ssp_biz_wkc_order" ("prd_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_create_time ON "ssp_biz_wkc_order" ("create_time");

-- ssp_biz_assets_inv_scan
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_store_code ON "ssp_biz_assets_inv_scan" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_sys_org_code ON "ssp_biz_assets_inv_scan" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_class_code ON "ssp_biz_assets_inv_scan" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_assets_cd ON "ssp_biz_assets_inv_scan" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_under_guarantee ON "ssp_biz_assets_inv_scan" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_out_guarantee1 ON "ssp_biz_assets_inv_scan" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_out_guarantee2 ON "ssp_biz_assets_inv_scan" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_sup_cd ON "ssp_biz_assets_inv_scan" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_scan_create_time ON "ssp_biz_assets_inv_scan" ("create_time");

-- ssp_biz_assets_inv_stock
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_store_code ON "ssp_biz_assets_inv_stock" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_sys_org_code ON "ssp_biz_assets_inv_stock" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_class_code ON "ssp_biz_assets_inv_stock" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_assets_cd ON "ssp_biz_assets_inv_stock" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_under_guarantee ON "ssp_biz_assets_inv_stock" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_out_guarantee1 ON "ssp_biz_assets_inv_stock" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_out_guarantee2 ON "ssp_biz_assets_inv_stock" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_sup_cd ON "ssp_biz_assets_inv_stock" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_stock_create_time ON "ssp_biz_assets_inv_stock" ("create_time");

-- ssp_biz_freshness_manage
CREATE INDEX IF NOT EXISTS idx_ssp_biz_freshness_manage_store_code ON "ssp_biz_freshness_manage" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_freshness_manage_sys_org_code ON "ssp_biz_freshness_manage" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_freshness_manage_status ON "ssp_biz_freshness_manage" ("status");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_freshness_manage_create_time ON "ssp_biz_freshness_manage" ("create_time");

-- ssp_biz_pb_prd_cpm
CREATE INDEX IF NOT EXISTS idx_ssp_biz_pb_prd_cpm_store_code ON "ssp_biz_pb_prd_cpm" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_pb_prd_cpm_sys_org_code ON "ssp_biz_pb_prd_cpm" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_pb_prd_cpm_create_time ON "ssp_biz_pb_prd_cpm" ("create_time");

-- ssp_biz_assets_inv_plan
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_store_code ON "ssp_biz_assets_inv_plan" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_sys_org_code ON "ssp_biz_assets_inv_plan" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_inv_dpt ON "ssp_biz_assets_inv_plan" ("inv_dpt");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_inv_class ON "ssp_biz_assets_inv_plan" ("inv_class");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_inv_assets_cd ON "ssp_biz_assets_inv_plan" ("inv_assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_plan_create_time ON "ssp_biz_assets_inv_plan" ("create_time");

-- ssp_biz_government_visit
CREATE INDEX IF NOT EXISTS idx_ssp_biz_government_visit_store_code ON "ssp_biz_government_visit" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_government_visit_sys_org_code ON "ssp_biz_government_visit" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_government_visit_create_time ON "ssp_biz_government_visit" ("create_time");

-- ssp_biz_task_follow_users
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_follow_users_sys_org_code ON "ssp_biz_task_follow_users" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_task_follow_users_create_time ON "ssp_biz_task_follow_users" ("create_time");

-- ssp_biz_dep_feedback_detail
CREATE INDEX IF NOT EXISTS idx_ssp_biz_dep_feedback_detail_create_time ON "ssp_biz_dep_feedback_detail" ("create_time");

-- ssp_biz_emplye_info
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_info_store_code ON "ssp_biz_emplye_info" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_info_sys_org_code ON "ssp_biz_emplye_info" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_info_create_time ON "ssp_biz_emplye_info" ("create_time");

-- ssp_biz_assets_reg_info_temp
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_store_code ON "ssp_biz_assets_reg_info_temp" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_sys_org_code ON "ssp_biz_assets_reg_info_temp" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_class_code ON "ssp_biz_assets_reg_info_temp" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_assets_cd ON "ssp_biz_assets_reg_info_temp" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_under_guarantee ON "ssp_biz_assets_reg_info_temp" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_out_guarantee1 ON "ssp_biz_assets_reg_info_temp" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_out_guarantee2 ON "ssp_biz_assets_reg_info_temp" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_sup_cd ON "ssp_biz_assets_reg_info_temp" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_temp_create_time ON "ssp_biz_assets_reg_info_temp" ("create_time");

-- ssp_biz_dep_feedback
CREATE INDEX IF NOT EXISTS idx_ssp_biz_dep_feedback_store_code ON "ssp_biz_dep_feedback" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_dep_feedback_sys_org_code ON "ssp_biz_dep_feedback" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_dep_feedback_create_time ON "ssp_biz_dep_feedback" ("create_time");

-- ssp_biz_order_daigou
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_daigou_store_code ON "ssp_biz_order_daigou" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_daigou_sys_org_code ON "ssp_biz_order_daigou" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_order_daigou_create_time ON "ssp_biz_order_daigou" ("create_time");

-- ssp_biz_cs_damage
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cs_damage_store_code ON "ssp_biz_cs_damage" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cs_damage_sys_org_code ON "ssp_biz_cs_damage" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cs_damage_create_time ON "ssp_biz_cs_damage" ("create_time");

-- ssp_biz_cctv_copy_rec
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cctv_copy_rec_store_code ON "ssp_biz_cctv_copy_rec" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cctv_copy_rec_sys_org_code ON "ssp_biz_cctv_copy_rec" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_cctv_copy_rec_create_time ON "ssp_biz_cctv_copy_rec" ("create_time");

-- ssp_biz_assets_inv_diff
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_store_code ON "ssp_biz_assets_inv_diff" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_sys_org_code ON "ssp_biz_assets_inv_diff" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_class_code ON "ssp_biz_assets_inv_diff" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_assets_cd ON "ssp_biz_assets_inv_diff" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_under_guarantee ON "ssp_biz_assets_inv_diff" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_out_guarantee1 ON "ssp_biz_assets_inv_diff" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_out_guarantee2 ON "ssp_biz_assets_inv_diff" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_sup_cd ON "ssp_biz_assets_inv_diff" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_inv_diff_create_time ON "ssp_biz_assets_inv_diff" ("create_time");

-- ssp_biz_store_safe_risk
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_safe_risk_store_code ON "ssp_biz_store_safe_risk" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_safe_risk_sys_org_code ON "ssp_biz_store_safe_risk" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_store_safe_risk_create_time ON "ssp_biz_store_safe_risk" ("create_time");

-- ssp_biz_wkc_order_sum
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_sum_store_code ON "ssp_biz_wkc_order_sum" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_sum_sys_org_code ON "ssp_biz_wkc_order_sum" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_wkc_order_sum_create_time ON "ssp_biz_wkc_order_sum" ("create_time");

-- ssp_biz_staff_safe_emergency
CREATE INDEX IF NOT EXISTS idx_ssp_biz_staff_safe_emergency_store_code ON "ssp_biz_staff_safe_emergency" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_staff_safe_emergency_sys_org_code ON "ssp_biz_staff_safe_emergency" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_staff_safe_emergency_create_time ON "ssp_biz_staff_safe_emergency" ("create_time");

-- ssp_biz_assets_info
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_info_store_code ON "ssp_biz_assets_info" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_info_sys_org_code ON "ssp_biz_assets_info" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_info_dept ON "ssp_biz_assets_info" ("dept");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_info_create_time ON "ssp_biz_assets_info" ("create_time");

-- daily_manage_view
CREATE INDEX IF NOT EXISTS idx_daily_manage_view_requestor ON "daily_manage_view" ("requestor");
CREATE INDEX IF NOT EXISTS idx_daily_manage_view_approver ON "daily_manage_view" ("approver");
CREATE INDEX IF NOT EXISTS idx_daily_manage_view_dealer ON "daily_manage_view" ("dealer");

-- ssp_biz_emplye_work_exp
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_work_exp_store_code ON "ssp_biz_emplye_work_exp" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_work_exp_sys_org_code ON "ssp_biz_emplye_work_exp" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_emplye_work_exp_create_time ON "ssp_biz_emplye_work_exp" ("create_time");

-- ssp_biz_assets_reg_info
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_store_code ON "ssp_biz_assets_reg_info" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_sys_org_code ON "ssp_biz_assets_reg_info" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_class_code ON "ssp_biz_assets_reg_info" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_assets_cd ON "ssp_biz_assets_reg_info" ("assets_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_under_guarantee ON "ssp_biz_assets_reg_info" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_out_guarantee1 ON "ssp_biz_assets_reg_info" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_out_guarantee2 ON "ssp_biz_assets_reg_info" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_sup_cd ON "ssp_biz_assets_reg_info" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_info_create_time ON "ssp_biz_assets_reg_info" ("create_time");

-- ssp_biz_hot_box_bread_picture
CREATE INDEX IF NOT EXISTS idx_ssp_biz_hot_box_bread_picture_store_code ON "ssp_biz_hot_box_bread_picture" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_hot_box_bread_picture_sys_org_code ON "ssp_biz_hot_box_bread_picture" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_hot_box_bread_picture_create_time ON "ssp_biz_hot_box_bread_picture" ("create_time");

-- ssp_biz_inventory_manage_detail
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_detail_store_code ON "ssp_biz_inventory_manage_detail" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_detail_sys_org_code ON "ssp_biz_inventory_manage_detail" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_inventory_manage_detail_create_time ON "ssp_biz_inventory_manage_detail" ("create_time");

-- ssp_biz_asset_trans_req
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_trans_req_store_code ON "ssp_biz_asset_trans_req" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_trans_req_sys_org_code ON "ssp_biz_asset_trans_req" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_asset_trans_req_create_time ON "ssp_biz_asset_trans_req" ("create_time");

-- ssp_biz_mkt_gift_manage
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_manage_store_code ON "ssp_biz_mkt_gift_manage" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_manage_sys_org_code ON "ssp_biz_mkt_gift_manage" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_manage_code ON "ssp_biz_mkt_gift_manage" ("code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_manage_create_by ON "ssp_biz_mkt_gift_manage" ("create_by");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_mkt_gift_manage_create_time ON "ssp_biz_mkt_gift_manage" ("create_time");

-- its_mst_user
CREATE INDEX IF NOT EXISTS idx_its_mst_user_sys_org_code ON "its_mst_user" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_user_create_time ON "its_mst_user" ("create_time");

-- its_mst_export_fields
CREATE INDEX IF NOT EXISTS idx_its_mst_export_fields_sys_org_code ON "its_mst_export_fields" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_export_fields_create_time ON "its_mst_export_fields" ("create_time");

-- its_mst_bi_certificate
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_certificate_store_code ON "its_mst_bi_certificate" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_certificate_sys_org_code ON "its_mst_bi_certificate" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_certificate_create_time ON "its_mst_bi_certificate" ("create_time");

-- its_biz_assign
CREATE INDEX IF NOT EXISTS idx_its_biz_assign_sys_org_code ON "its_biz_assign" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assign_storecode ON "its_biz_assign" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_assign_handletype ON "its_biz_assign" ("handletype");
CREATE INDEX IF NOT EXISTS idx_its_biz_assign_makercode ON "its_biz_assign" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_assign_create_time ON "its_biz_assign" ("create_time");

-- its_mst_calendar
CREATE INDEX IF NOT EXISTS idx_its_mst_calendar_sys_org_code ON "its_mst_calendar" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_calendar_create_time ON "its_mst_calendar" ("create_time");

-- its_mst_common_refs
CREATE INDEX IF NOT EXISTS idx_its_mst_common_refs_sys_org_code ON "its_mst_common_refs" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_common_refs_create_time ON "its_mst_common_refs" ("create_time");

-- its_mst_charge
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_sys_org_code ON "its_mst_charge" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_state ON "its_mst_charge" ("state");
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_jobtype ON "its_mst_charge" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_makercode ON "its_mst_charge" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_chargeclass ON "its_mst_charge" ("chargeclass");
CREATE INDEX IF NOT EXISTS idx_its_mst_charge_create_time ON "its_mst_charge" ("create_time");

-- its_mst_assets_bom
CREATE INDEX IF NOT EXISTS idx_its_mst_assets_bom_sys_org_code ON "its_mst_assets_bom" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_assets_bom_create_time ON "its_mst_assets_bom" ("create_time");

-- its_mst_quick_enter
CREATE INDEX IF NOT EXISTS idx_its_mst_quick_enter_sys_org_code ON "its_mst_quick_enter" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_quick_enter_create_time ON "its_mst_quick_enter" ("create_time");

-- its_mst_bi_contract
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_contract_store_code ON "its_mst_bi_contract" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_contract_sys_org_code ON "its_mst_bi_contract" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_contract_create_time ON "its_mst_bi_contract" ("create_time");

-- its_mst_bi_contract_detail
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_contract_detail_sys_org_code ON "its_mst_bi_contract_detail" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_mst_bi_contract_detail_create_time ON "its_mst_bi_contract_detail" ("create_time");

-- ssp_biz_assets_reg_inv_h
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_h_store_code ON "ssp_biz_assets_reg_inv_h" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_h_sys_org_code ON "ssp_biz_assets_reg_inv_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_h_create_time ON "ssp_biz_assets_reg_inv_h" ("create_time");

-- its_biz_project_sn_asset
CREATE INDEX IF NOT EXISTS idx_its_biz_project_sn_asset_sys_org_code ON "its_biz_project_sn_asset" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_sn_asset_create_time ON "its_biz_project_sn_asset" ("create_time");

-- its_biz_project_template
CREATE INDEX IF NOT EXISTS idx_its_biz_project_template_sys_org_code ON "its_biz_project_template" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_template_create_by ON "its_biz_project_template" ("create_by");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_template_create_time ON "its_biz_project_template" ("create_time");

-- its_biz_project_detail
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_store_code ON "its_biz_project_detail" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_sys_org_code ON "its_biz_project_detail" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_create_time ON "its_biz_project_detail" ("create_time");

-- its_biz_designate_org
CREATE INDEX IF NOT EXISTS idx_its_biz_designate_org_sys_org_code ON "its_biz_designate_org" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_designate_org_user_org_code ON "its_biz_designate_org" ("user_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_designate_org_designate_org_code ON "its_biz_designate_org" ("designate_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_designate_org_create_time ON "its_biz_designate_org" ("create_time");

-- its_biz_partscharge_his
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_his_sys_org_code ON "its_biz_partscharge_his" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_his_jobcode ON "its_biz_partscharge_his" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_his_chargeclass ON "its_biz_partscharge_his" ("chargeclass");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_his_create_time ON "its_biz_partscharge_his" ("create_time");

-- its_biz_assets_assetsserial_his
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_assetsserial_his_sys_org_code ON "its_biz_assets_assetsserial_his" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_assetsserial_his_create_time ON "its_biz_assets_assetsserial_his" ("create_time");

-- its_biz_message_to_service
CREATE INDEX IF NOT EXISTS idx_its_biz_message_to_service_sys_org_code ON "its_biz_message_to_service" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_message_to_service_jobcode ON "its_biz_message_to_service" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_message_to_service_create_time ON "its_biz_message_to_service" ("create_time");

-- its_biz_mntnnc
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_sys_org_code ON "its_biz_mntnnc" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_jobtype ON "its_biz_mntnnc" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_storecode ON "its_biz_mntnnc" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_classcode ON "its_biz_mntnnc" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_makercode ON "its_biz_mntnnc" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_follower ON "its_biz_mntnnc" ("follower");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_supervise ON "its_biz_mntnnc" ("supervise");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_manager ON "its_biz_mntnnc" ("manager");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_create_time ON "its_biz_mntnnc" ("create_time");

-- its_biz_assets_repair
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_store_code ON "its_biz_assets_repair" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_sys_org_code ON "its_biz_assets_repair" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_class_code ON "its_biz_assets_repair" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_create_time ON "its_biz_assets_repair" ("create_time");

-- its_biz_job_assets
CREATE INDEX IF NOT EXISTS idx_its_biz_job_assets_sys_org_code ON "its_biz_job_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_assets_jobcode ON "its_biz_job_assets" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_assets_create_time ON "its_biz_job_assets" ("create_time");

-- its_biz_delivery_order_header
CREATE INDEX IF NOT EXISTS idx_its_biz_delivery_order_header_create_time ON "its_biz_delivery_order_header" ("create_time");

-- its_biz_proj_tpl_fields
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_fields_sys_org_code ON "its_biz_proj_tpl_fields" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_fields_create_time ON "its_biz_proj_tpl_fields" ("create_time");

-- its_biz_assets_stock_holder
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_holder_store_code ON "its_biz_assets_stock_holder" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_holder_sys_org_code ON "its_biz_assets_stock_holder" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_holder_class_code ON "its_biz_assets_stock_holder" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_holder_create_time ON "its_biz_assets_stock_holder" ("create_time");

-- its_biz_apppublish
CREATE INDEX IF NOT EXISTS idx_its_biz_apppublish_sys_org_code ON "its_biz_apppublish" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_apppublish_status ON "its_biz_apppublish" ("status");
CREATE INDEX IF NOT EXISTS idx_its_biz_apppublish_create_time ON "its_biz_apppublish" ("create_time");

-- its_biz_downfile
CREATE INDEX IF NOT EXISTS idx_its_biz_downfile_sys_org_code ON "its_biz_downfile" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_downfile_create_time ON "its_biz_downfile" ("create_time");

-- its_biz_sync_subjob_if
CREATE INDEX IF NOT EXISTS idx_its_biz_sync_subjob_if_sys_org_code ON "its_biz_sync_subjob_if" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_sync_subjob_if_jobtype ON "its_biz_sync_subjob_if" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_sync_subjob_if_create_time ON "its_biz_sync_subjob_if" ("create_time");

-- its_biz_sys
CREATE INDEX IF NOT EXISTS idx_its_biz_sys_sys_org_code ON "its_biz_sys" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_sys_create_time ON "its_biz_sys" ("create_time");

-- its_biz_assets_stock_h
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_store_code ON "its_biz_assets_stock_h" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_sys_org_code ON "its_biz_assets_stock_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_class_code ON "its_biz_assets_stock_h" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_sup_cd ON "its_biz_assets_stock_h" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_create_time ON "its_biz_assets_stock_h" ("create_time");

-- its_biz_receipt
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_sys_org_code ON "its_biz_receipt" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_jobcode ON "its_biz_receipt" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_create_time ON "its_biz_receipt" ("create_time");

-- its_biz_supplier_dtc_area
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_dtc_area_sys_org_code ON "its_biz_supplier_dtc_area" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_dtc_area_supplier_org_code ON "its_biz_supplier_dtc_area" ("supplier_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_dtc_area_dtc_org_code ON "its_biz_supplier_dtc_area" ("dtc_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_dtc_area_create_time ON "its_biz_supplier_dtc_area" ("create_time");

-- its_biz_assets_stock_d_inv_stock
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_inv_stock_store_code ON "its_biz_assets_stock_d_inv_stock" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_inv_stock_sys_org_code ON "its_biz_assets_stock_d_inv_stock" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_inv_stock_class_code ON "its_biz_assets_stock_d_inv_stock" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_inv_stock_create_time ON "its_biz_assets_stock_d_inv_stock" ("create_time");

-- its_biz_assets_export_request
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_export_request_sys_org_code ON "its_biz_assets_export_request" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_export_request_create_time ON "its_biz_assets_export_request" ("create_time");

-- its_biz_job_view_past
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_jobtype ON "its_biz_job_view_past" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_jobcode ON "its_biz_job_view_past" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_storecode ON "its_biz_job_view_past" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_storemanager ON "its_biz_job_view_past" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_assetscode ON "its_biz_job_view_past" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_classcode ON "its_biz_job_view_past" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_classcode1 ON "its_biz_job_view_past" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_classcode2 ON "its_biz_job_view_past" ("classcode2");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_past_create_time ON "its_biz_job_view_past" ("create_time");

-- its_biz_mntnnc_plan_store
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_store_sys_org_code ON "its_biz_mntnnc_plan_store" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_store_create_time ON "its_biz_mntnnc_plan_store" ("create_time");

-- its_biz_job_view
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_jobtype ON "its_biz_job_view" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_jobcode ON "its_biz_job_view" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_storecode ON "its_biz_job_view" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_storemanager ON "its_biz_job_view" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_assetscode ON "its_biz_job_view" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_classcode ON "its_biz_job_view" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_classcode1 ON "its_biz_job_view" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_classcode2 ON "its_biz_job_view" ("classcode2");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_view_create_time ON "its_biz_job_view" ("create_time");

-- its_biz_assets_stock_d
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_store_code ON "its_biz_assets_stock_d" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_sys_org_code ON "its_biz_assets_stock_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_class_code ON "its_biz_assets_stock_d" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_sup_cd ON "its_biz_assets_stock_d" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_d_create_time ON "its_biz_assets_stock_d" ("create_time");

-- its_biz_job_report
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_jobtype ON "its_biz_job_report" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_jobcode ON "its_biz_job_report" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_storecode ON "its_biz_job_report" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_makercode ON "its_biz_job_report" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_storemanager ON "its_biz_job_report" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_assetscode ON "its_biz_job_report" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_classcode ON "its_biz_job_report" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_classcode1 ON "its_biz_job_report" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_create_time ON "its_biz_job_report" ("create_time");

-- its_biz_job_circulation
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_jobtype ON "its_biz_job_circulation" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_jobcode ON "its_biz_job_circulation" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_storemanager ON "its_biz_job_circulation" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_assetscode ON "its_biz_job_circulation" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_classcode ON "its_biz_job_circulation" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_classcode1 ON "its_biz_job_circulation" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_classcode2 ON "its_biz_job_circulation" ("classcode2");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_classcode3 ON "its_biz_job_circulation" ("classcode3");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_circulation_create_time ON "its_biz_job_circulation" ("create_time");

-- its_biz_project_asset
CREATE INDEX IF NOT EXISTS idx_its_biz_project_asset_sys_org_code ON "its_biz_project_asset" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_asset_create_time ON "its_biz_project_asset" ("create_time");

-- its_biz_delivery_order_line
CREATE INDEX IF NOT EXISTS idx_its_biz_delivery_order_line_receiver_org_code ON "its_biz_delivery_order_line" ("receiver_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_delivery_order_line_create_time ON "its_biz_delivery_order_line" ("create_time");

-- its_biz_user_online_status
CREATE INDEX IF NOT EXISTS idx_its_biz_user_online_status_sys_org_code ON "its_biz_user_online_status" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_user_online_status_create_time ON "its_biz_user_online_status" ("create_time");

-- its_biz_sync_status
CREATE INDEX IF NOT EXISTS idx_its_biz_sync_status_sys_org_code ON "its_biz_sync_status" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_sync_status_create_time ON "its_biz_sync_status" ("create_time");

-- its_biz_auto_returnvisit_line
CREATE INDEX IF NOT EXISTS idx_its_biz_auto_returnvisit_line_sys_org_code ON "its_biz_auto_returnvisit_line" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_auto_returnvisit_line_jobcode ON "its_biz_auto_returnvisit_line" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_auto_returnvisit_line_create_time ON "its_biz_auto_returnvisit_line" ("create_time");

-- its_biz_receipt_past
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_past_sys_org_code ON "its_biz_receipt_past" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_past_jobcode ON "its_biz_receipt_past" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_receipt_past_create_time ON "its_biz_receipt_past" ("create_time");

-- its_biz_notice_user
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_user_sys_org_code ON "its_biz_notice_user" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_user_create_time ON "its_biz_notice_user" ("create_time");

-- its_biz_tel_kpi
CREATE INDEX IF NOT EXISTS idx_its_biz_tel_kpi_sys_org_code ON "its_biz_tel_kpi" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_tel_kpi_create_time ON "its_biz_tel_kpi" ("create_time");

-- its_biz_user_performance
CREATE INDEX IF NOT EXISTS idx_its_biz_user_performance_sys_org_code ON "its_biz_user_performance" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_user_performance_create_time ON "its_biz_user_performance" ("create_time");

-- its_biz_project_detail_fields
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_fields_store_code ON "its_biz_project_detail_fields" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_fields_sys_org_code ON "its_biz_project_detail_fields" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_detail_fields_create_time ON "its_biz_project_detail_fields" ("create_time");

-- its_biz_circulation
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_sys_org_code ON "its_biz_circulation" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_jobcode ON "its_biz_circulation" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_storecode ON "its_biz_circulation" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_makercode ON "its_biz_circulation" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_create_by ON "its_biz_circulation" ("create_by");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_update_by ON "its_biz_circulation" ("update_by");
CREATE INDEX IF NOT EXISTS idx_its_biz_circulation_create_time ON "its_biz_circulation" ("create_time");

-- its_biz_partscharge
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_sys_org_code ON "its_biz_partscharge" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_jobcode ON "its_biz_partscharge" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_chargecode ON "its_biz_partscharge" ("chargecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_chargeclass ON "its_biz_partscharge" ("chargeclass");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_create_time ON "its_biz_partscharge" ("create_time");

-- its_biz_mntnnc_view
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_sys_org_code ON "its_biz_mntnnc_view" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_jobtype ON "its_biz_mntnnc_view" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_storecode ON "its_biz_mntnnc_view" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_classcode ON "its_biz_mntnnc_view" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_makercode ON "its_biz_mntnnc_view" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_follower ON "its_biz_mntnnc_view" ("follower");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_supervise ON "its_biz_mntnnc_view" ("supervise");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_manager ON "its_biz_mntnnc_view" ("manager");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_view_create_time ON "its_biz_mntnnc_view" ("create_time");

-- its_biz_supplier_assets_summary_v
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_summary_v_sys_org_code ON "its_biz_supplier_assets_summary_v" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_summary_v_create_time ON "its_biz_supplier_assets_summary_v" ("create_time");

-- its_biz_assets_stock_h_snapshot
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_snapshot_store_code ON "its_biz_assets_stock_h_snapshot" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_snapshot_sys_org_code ON "its_biz_assets_stock_h_snapshot" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_snapshot_class_code ON "its_biz_assets_stock_h_snapshot" ("class_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_h_snapshot_create_time ON "its_biz_assets_stock_h_snapshot" ("create_time");

-- its_biz_subjob
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_sys_org_code ON "its_biz_subjob" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_state ON "its_biz_subjob" ("state");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_jobcode ON "its_biz_subjob" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_storecode ON "its_biz_subjob" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_handletype ON "its_biz_subjob" ("handletype");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_makercode ON "its_biz_subjob" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_engineer ON "its_biz_subjob" ("engineer");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_satis_tip_service ON "its_biz_subjob" ("satis_tip_service");
CREATE INDEX IF NOT EXISTS idx_its_biz_subjob_create_time ON "its_biz_subjob" ("create_time");

-- its_biz_supplier_assets
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_store_code ON "its_biz_supplier_assets" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_sys_org_code ON "its_biz_supplier_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_store_area ON "its_biz_supplier_assets" ("store_area");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_assets_create_time ON "its_biz_supplier_assets" ("create_time");

-- its_biz_supplier_service_area
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_service_area_sys_org_code ON "its_biz_supplier_service_area" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_service_area_supplier_org_code ON "its_biz_supplier_service_area" ("supplier_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_service_area_area_org_code ON "its_biz_supplier_service_area" ("area_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_supplier_service_area_create_time ON "its_biz_supplier_service_area" ("create_time");

-- its_biz_assets_repair_circulation
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_circulation_sys_org_code ON "its_biz_assets_repair_circulation" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_repair_circulation_create_time ON "its_biz_assets_repair_circulation" ("create_time");

-- assets_info_view
CREATE INDEX IF NOT EXISTS idx_assets_info_view_store_code ON "assets_info_view" ("store_code");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_sys_org_code ON "assets_info_view" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_dept ON "assets_info_view" ("dept");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_under_guarantee ON "assets_info_view" ("under_guarantee");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_out_guarantee1 ON "assets_info_view" ("out_guarantee1");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_out_guarantee2 ON "assets_info_view" ("out_guarantee2");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_vendor_cd ON "assets_info_view" ("vendor_cd");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_maker_cd ON "assets_info_view" ("maker_cd");
CREATE INDEX IF NOT EXISTS idx_assets_info_view_create_time ON "assets_info_view" ("create_time");

-- its_biz_notice_confirm
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_confirm_sys_org_code ON "its_biz_notice_confirm" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_confirm_publisher ON "its_biz_notice_confirm" ("publisher");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_confirm_confirmer ON "its_biz_notice_confirm" ("confirmer");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_confirm_create_time ON "its_biz_notice_confirm" ("create_time");

-- its_biz_task_assets
CREATE INDEX IF NOT EXISTS idx_its_biz_task_assets_sys_org_code ON "its_biz_task_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_assets_create_time ON "its_biz_task_assets" ("create_time");

-- its_biz_job
CREATE INDEX IF NOT EXISTS idx_its_biz_job_sys_org_code ON "its_biz_job" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_state ON "its_biz_job" ("state");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_jobtype ON "its_biz_job" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_jobcode ON "its_biz_job" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_storecode ON "its_biz_job" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_assetscode ON "its_biz_job" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_classcode ON "its_biz_job" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_create_by ON "its_biz_job" ("create_by");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_create_time ON "its_biz_job" ("create_time");

-- its_biz_project_checklist
CREATE INDEX IF NOT EXISTS idx_its_biz_project_checklist_sys_org_code ON "its_biz_project_checklist" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_checklist_create_time ON "its_biz_project_checklist" ("create_time");

-- its_biz_job_downfile
CREATE INDEX IF NOT EXISTS idx_its_biz_job_downfile_sys_org_code ON "its_biz_job_downfile" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_downfile_create_time ON "its_biz_job_downfile" ("create_time");

-- ssp_biz_assets_reg_inv_s
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_s_sys_org_code ON "ssp_biz_assets_reg_inv_s" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_s_create_time ON "ssp_biz_assets_reg_inv_s" ("create_time");

-- its_biz_proj_tpl_asset
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_asset_sys_org_code ON "its_biz_proj_tpl_asset" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_asset_create_time ON "its_biz_proj_tpl_asset" ("create_time");

-- its_biz_task
CREATE INDEX IF NOT EXISTS idx_its_biz_task_sys_org_code ON "its_biz_task" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_jobtype ON "its_biz_task" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_storecode ON "its_biz_task" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_assetscode ON "its_biz_task" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_classcode ON "its_biz_task" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_handletype ON "its_biz_task" ("handletype");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_makercode ON "its_biz_task" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_task_create_time ON "its_biz_task" ("create_time");

-- its_biz_returnvisit
CREATE INDEX IF NOT EXISTS idx_its_biz_returnvisit_sys_org_code ON "its_biz_returnvisit" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_returnvisit_jobcode ON "its_biz_returnvisit" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_returnvisit_returnvisitclass ON "its_biz_returnvisit" ("returnvisitclass");
CREATE INDEX IF NOT EXISTS idx_its_biz_returnvisit_create_time ON "its_biz_returnvisit" ("create_time");

-- its_biz_partscharge_past
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_past_sys_org_code ON "its_biz_partscharge_past" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_past_jobcode ON "its_biz_partscharge_past" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_past_chargecode ON "its_biz_partscharge_past" ("chargecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_past_chargeclass ON "its_biz_partscharge_past" ("chargeclass");
CREATE INDEX IF NOT EXISTS idx_its_biz_partscharge_past_create_time ON "its_biz_partscharge_past" ("create_time");

-- its_biz_pushmsg
CREATE INDEX IF NOT EXISTS idx_its_biz_pushmsg_sys_org_code ON "its_biz_pushmsg" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_pushmsg_status ON "its_biz_pushmsg" ("status");
CREATE INDEX IF NOT EXISTS idx_its_biz_pushmsg_maker_code ON "its_biz_pushmsg" ("maker_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_pushmsg_create_time ON "its_biz_pushmsg" ("create_time");

-- its_biz_notice
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_sys_org_code ON "its_biz_notice" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_create_by ON "its_biz_notice" ("create_by");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_publisher ON "its_biz_notice" ("publisher");
CREATE INDEX IF NOT EXISTS idx_its_biz_notice_create_time ON "its_biz_notice" ("create_time");

-- its_biz_job_report_past
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_jobtype ON "its_biz_job_report_past" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_jobcode ON "its_biz_job_report_past" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_storecode ON "its_biz_job_report_past" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_makercode ON "its_biz_job_report_past" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_storemanager ON "its_biz_job_report_past" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_assetscode ON "its_biz_job_report_past" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_classcode ON "its_biz_job_report_past" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_classcode1 ON "its_biz_job_report_past" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_past_create_time ON "its_biz_job_report_past" ("create_time");

-- ssp_biz_assets_reg_inv
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_store_code ON "ssp_biz_assets_reg_inv" ("store_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_sys_org_code ON "ssp_biz_assets_reg_inv" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_class_code ON "ssp_biz_assets_reg_inv" ("class_code");
CREATE INDEX IF NOT EXISTS idx_ssp_biz_assets_reg_inv_create_time ON "ssp_biz_assets_reg_inv" ("create_time");

-- its_biz_assets_stock_trans_h
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_trans_h_sys_org_code ON "its_biz_assets_stock_trans_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_trans_h_create_time ON "its_biz_assets_stock_trans_h" ("create_time");

-- its_biz_job_starbucks
CREATE INDEX IF NOT EXISTS idx_its_biz_job_starbucks_store_code ON "its_biz_job_starbucks" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_starbucks_sys_org_code ON "its_biz_job_starbucks" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_starbucks_create_time ON "its_biz_job_starbucks" ("create_time");

-- its_biz_proj_tpl_checklist
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_checklist_sys_org_code ON "its_biz_proj_tpl_checklist" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_proj_tpl_checklist_create_time ON "its_biz_proj_tpl_checklist" ("create_time");

-- its_biz_project_head
CREATE INDEX IF NOT EXISTS idx_its_biz_project_head_store_code ON "its_biz_project_head" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_head_sys_org_code ON "its_biz_project_head" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_project_head_create_time ON "its_biz_project_head" ("create_time");

-- its_biz_job_report_rcpt
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_jobtype ON "its_biz_job_report_rcpt" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_jobcode ON "its_biz_job_report_rcpt" ("jobcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_storecode ON "its_biz_job_report_rcpt" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_storemanager ON "its_biz_job_report_rcpt" ("storemanager");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_assetscode ON "its_biz_job_report_rcpt" ("assetscode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_classcode ON "its_biz_job_report_rcpt" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_classcode1 ON "its_biz_job_report_rcpt" ("classcode1");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_classcode2 ON "its_biz_job_report_rcpt" ("classcode2");
CREATE INDEX IF NOT EXISTS idx_its_biz_job_report_rcpt_create_time ON "its_biz_job_report_rcpt" ("create_time");

-- its_biz_assets_stock_trans_d
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_trans_d_store_code ON "its_biz_assets_stock_trans_d" ("store_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_trans_d_sys_org_code ON "its_biz_assets_stock_trans_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_assets_stock_trans_d_create_time ON "its_biz_assets_stock_trans_d" ("create_time");

-- its_biz_mntnnc_plan
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_sys_org_code ON "its_biz_mntnnc_plan" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_jobtype ON "its_biz_mntnnc_plan" ("jobtype");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_storecode ON "its_biz_mntnnc_plan" ("storecode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_classcode ON "its_biz_mntnnc_plan" ("classcode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_makercode ON "its_biz_mntnnc_plan" ("makercode");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_follower ON "its_biz_mntnnc_plan" ("follower");
CREATE INDEX IF NOT EXISTS idx_its_biz_mntnnc_plan_create_time ON "its_biz_mntnnc_plan" ("create_time");

-- frc_biz_store_assess
CREATE INDEX IF NOT EXISTS idx_frc_biz_store_assess_sys_org_code ON "frc_biz_store_assess" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_frc_biz_store_assess_create_time ON "frc_biz_store_assess" ("create_time");

-- frc_biz_progress
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_sys_org_code ON "frc_biz_progress" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_status ON "frc_biz_progress" ("status");
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_create_time ON "frc_biz_progress" ("create_time");

-- frc_biz_progress_status
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_status_sys_org_code ON "frc_biz_progress_status" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_status_status ON "frc_biz_progress_status" ("status");
CREATE INDEX IF NOT EXISTS idx_frc_biz_progress_status_create_time ON "frc_biz_progress_status" ("create_time");

-- frc_biz_contract
CREATE INDEX IF NOT EXISTS idx_frc_biz_contract_sys_org_code ON "frc_biz_contract" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_frc_biz_contract_create_time ON "frc_biz_contract" ("create_time");

-- srm_mst_contract
CREATE INDEX IF NOT EXISTS idx_srm_mst_contract_sys_org_code ON "srm_mst_contract" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_contract_class_code ON "srm_mst_contract" ("class_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_contract_create_time ON "srm_mst_contract" ("create_time");

-- srm_mst_assets
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_sys_org_code ON "srm_mst_assets" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_class_code ON "srm_mst_assets" ("class_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_maker_cd ON "srm_mst_assets" ("maker_cd");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_sup_cd ON "srm_mst_assets" ("sup_cd");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_under_period_mkr ON "srm_mst_assets" ("under_period_mkr");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_outof_period_mkr1 ON "srm_mst_assets" ("outof_period_mkr1");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_outof_period_mkr2 ON "srm_mst_assets" ("outof_period_mkr2");
CREATE INDEX IF NOT EXISTS idx_srm_mst_assets_create_time ON "srm_mst_assets" ("create_time");

-- srm_mst_supplier_class
CREATE INDEX IF NOT EXISTS idx_srm_mst_supplier_class_sys_org_code ON "srm_mst_supplier_class" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_supplier_class_create_time ON "srm_mst_supplier_class" ("create_time");

-- srm_mst_supplier
CREATE INDEX IF NOT EXISTS idx_srm_mst_supplier_sys_org_code ON "srm_mst_supplier" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_mst_supplier_supclass ON "srm_mst_supplier" ("supclass");
CREATE INDEX IF NOT EXISTS idx_srm_mst_supplier_create_time ON "srm_mst_supplier" ("create_time");

-- its_w_delivery_order_line_its
CREATE INDEX IF NOT EXISTS idx_its_w_delivery_order_line_its_create_time ON "its_w_delivery_order_line_its" ("create_time");

-- srm_biz_order_daigou
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_daigou_store_code ON "srm_biz_order_daigou" ("store_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_daigou_sys_org_code ON "srm_biz_order_daigou" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_daigou_create_time ON "srm_biz_order_daigou" ("create_time");

-- its_w_delivery_order_header_its
CREATE INDEX IF NOT EXISTS idx_its_w_delivery_order_header_its_create_time ON "its_w_delivery_order_header_its" ("create_time");

-- srm_biz_order_feedback
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_feedback_sys_org_code ON "srm_biz_order_feedback" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_feedback_create_time ON "srm_biz_order_feedback" ("create_time");

-- w_stock_purchase_hander_its
CREATE INDEX IF NOT EXISTS idx_w_stock_purchase_hander_its_create_time ON "w_stock_purchase_hander_its" ("create_time");

-- srm_biz_order_d
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_d_sys_org_code ON "srm_biz_order_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_d_create_time ON "srm_biz_order_d" ("create_time");

-- srm_biz_order_h
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_sys_org_code ON "srm_biz_order_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_class_code ON "srm_biz_order_h" ("class_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_requestor ON "srm_biz_order_h" ("requestor");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_order_org_code ON "srm_biz_order_h" ("order_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_approver ON "srm_biz_order_h" ("approver");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_deliver ON "srm_biz_order_h" ("deliver");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_receiver ON "srm_biz_order_h" ("receiver");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_h_create_time ON "srm_biz_order_h" ("create_time");

-- w_stock_purchase_yanshou_its
CREATE INDEX IF NOT EXISTS idx_w_stock_purchase_yanshou_its_create_time ON "w_stock_purchase_yanshou_its" ("create_time");

-- srm_biz_order_if_h
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_h_sys_org_code ON "srm_biz_order_if_h" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_h_order_org_code ON "srm_biz_order_if_h" ("order_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_h_requestor ON "srm_biz_order_if_h" ("requestor");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_h_supplier_code ON "srm_biz_order_if_h" ("supplier_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_h_create_time ON "srm_biz_order_if_h" ("create_time");

-- srm_biz_order_if_d
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_d_sys_org_code ON "srm_biz_order_if_d" ("sys_org_code");
CREATE INDEX IF NOT EXISTS idx_srm_biz_order_if_d_create_time ON "srm_biz_order_if_d" ("create_time");

