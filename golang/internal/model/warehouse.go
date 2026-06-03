package model

import (
	"time"

	"gorm.io/gorm"
)

// ItsMstWareHouse 對應舊 NECSL-ITS 的 its_mst_ware_house 主檔（倉庫主檔）。
//
// 來源對照（舊 JeecgBoot ItsMstWareHouse.java）：
//
//	ware_house_code 倉庫ID  / ware_house_name 描述 / zipcode 郵編 / address 地址
//	person 負責人 / telephoneno 聯繫電話 / mailaddress 郵件地址
//
// 重構說明（對齊 set-usc 風格，見 .spec/SPEC.md §A 欄位對照）：
//   - 主鍵由舊雪花字串 id 改為 PostgreSQL identity（bigint），業務鍵 ware_house_code 設 UNIQUE。
//   - 稽核欄 create_by/create_time/update_by/update_time → creator/create_date/modifier/modify_date。
//   - 軟刪除 del_flag(0/1) → deleted_at(timestamptz)，由 GORM gorm.DeletedAt 自動過濾。
//   - 多租戶/多通路欄 business_no 對齊 set-usc 主檔慣例（RBAC + business_no 過濾）。
//
// 本檔走 Generic CRUD（見 internal/handler/generic_crud.go），不需任何自訂 handler：
// migration 建表 → 本 model → routes.go 的 genericEntities 註冊一行 → 即得 list/detail/POST/PUT/DELETE。
type ItsMstWareHouse struct {
	ID            int64          `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	WareHouseCode string         `gorm:"column:ware_house_code;uniqueIndex;not null" json:"ware_house_code" binding:"required"`
	WareHouseName string         `gorm:"column:ware_house_name;not null" json:"ware_house_name" binding:"required"`
	Zipcode       string         `gorm:"column:zipcode" json:"zipcode"`
	Address       string         `gorm:"column:address" json:"address"`
	Person        string         `gorm:"column:person" json:"person"`
	Telephoneno   string         `gorm:"column:telephoneno" json:"telephoneno"`
	Mailaddress   string         `gorm:"column:mailaddress" json:"mailaddress"`
	BusinessNo    string         `gorm:"column:business_no;index" json:"business_no"`
	Creator       string         `gorm:"column:creator" json:"creator"`
	CreateDate    time.Time      `gorm:"column:create_date;not null;default:now()" json:"create_date"`
	Modifier      string         `gorm:"column:modifier" json:"modifier"`
	ModifyDate    *time.Time     `gorm:"column:modify_date" json:"modify_date"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (ItsMstWareHouse) TableName() string { return "its_mst_ware_house" }
