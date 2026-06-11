package service

import (
	"context"
	"fmt"
	"time"

	"github.com/anti-projects/oss-backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// JobWorkflowService 實作工單（its_biz_job）的「非 CRUD 工作流」：派工 / 接受 / 完工回報 / 簽核 / 結算。
//
// 設計（對齊 set-usc「自訂 handler/service 疊在 Generic CRUD 之上」）：
//   - 單純欄位 CRUD 走 Generic CRUD（/its-biz-job）。
//   - 涉及「狀態機轉移 + 多表寫入」的動作走本 service，全部包在 DB transaction（§13 可靠性）。
//   - 每個動作寫一筆 its_biz_circulation 作為流轉軌跡（對應舊系統 ItsBizCirculation）。
//
// 狀態機（JOB_STATE，沿用舊系統碼；舊系統為 subjob 級，此處示範以 job 級操作，語意相同）：
//
//	(新建/'') ──assign──▶ 3 待接受 ──accept──▶ 4 已接受 ──report──▶ 5 已處理
//	     ▲   reject(3→2)                                              │ settle
//	     └────────────── 2 拒絕                                        ▼
//	          11 已關閉 ◀─close── 10 已結算 ◀─finance── 9 已審批 ◀─approve── 6 已完工
//	                                                     └─reject──▶ 8 審批駁回
//	          99 作廢 ◀─cancel（多狀態）
//
// 對應舊 ItsBizJobController.updateStateN()；舊系統另有 SLA 計算 / 推播 / 8.5 費用確認 /
// 廠商 maker 邏輯，屬業務細節，本樣板以 TODO 標註，待與舊系統 owner 確認後補。
type JobWorkflowService struct {
	db *gorm.DB
}

// NewJobWorkflowService creates a new JobWorkflowService.
func NewJobWorkflowService(db *gorm.DB) *JobWorkflowService {
	return &JobWorkflowService{db: db}
}

// JOB_STATE 狀態碼（對應 sys_dict_item JOB_STATE；舊系統碼）。
const (
	JobStateRejected   = "2"   // 拒絕（廠商拒接）
	JobStateAwaiting   = "3"   // 待接受（已派工）
	JobStateAccepted   = "4"   // 已接受
	JobStateProcessed  = "5"   // 已處理（完工回報）
	JobStateCompleted  = "6"   // 已完工（結算單已建立）
	JobStateVisited    = "7"   // 已回訪
	JobStateApprReject = "8"   // 審批駁回
	JobStateFeeConfirm = "8.5" // 費用確認中（廠商確認調整後費用）
	JobStateApproved   = "9"   // 已審批
	JobStateSettled    = "10"  // 已結算（財務）
	JobStateClosed     = "11"  // 已關閉
	JobStateCancelled  = "99"  // 作廢
)

// circulationtype（對應舊 CIRCULATION_TYPE；流轉軌跡分類）。
const (
	circAssign     = "3"  // 派工
	circReject     = "2"  // 拒接
	circReport     = "5"  // 完工回報
	circReceipt    = "6"  // 結算單建立
	circApprove    = "93" // 簽核通過
	circRefuse     = "94" // 簽核駁回
	circFinance    = "10" // 財務結算
	circFeeConfirm = "85" // 費用確認
	circCancel     = "99" // 作廢
)

// AssignInput / ReportInput / SettleInput / DecisionInput 為各動作輸入（由 handler 綁定）。
type AssignInput struct {
	Engineer  string `json:"engineer"`
	Makercode string `json:"makercode"`
	Content   string `json:"content"`
}
type ReportInput struct {
	Completestate string  `json:"completestate"`
	Engineer      string  `json:"engineer"`
	Content       string  `json:"content"`
	Partscharge   float64 `json:"partscharge"`
	Servicecharge float64 `json:"servicecharge"`
	Discount      float64 `json:"discount"`
}
type ChargeLine struct {
	Chargetype  string  `json:"chargetype"` // 1=耗材 2=服務費 3=替換配件 4=整機替換
	Chargecode  string  `json:"chargecode"`
	Chargename  string  `json:"chargename"`
	Chargeclass string  `json:"chargeclass"`
	Quantity    float64 `json:"quantity"`
	Price       float64 `json:"price"`
	Discount    float64 `json:"discount"`
}
type SettleInput struct {
	Completestate string       `json:"completestate"`
	Content       string       `json:"content"`
	Charges       []ChargeLine `json:"charges"`
}

// Assign 派工：{新建/2/3/6} → 3 待接受；寫流轉軌跡。對應舊 updateState()（2/6→3）。
func (s *JobWorkflowService) Assign(ctx context.Context, jobID string, in AssignInput, actor string) (*model.ItsBizJob, error) {
	return s.transition(ctx, jobID, actor,
		[]string{"", JobStateRejected, JobStateAwaiting, JobStateCompleted}, JobStateAwaiting,
		circAssign, fallback(in.Content, fmt.Sprintf("派工給 %s / %s", in.Engineer, in.Makercode)),
		func(tx *gorm.DB, job *model.ItsBizJob) error {
			// TODO（待 owner 確認）：SLA 時間計算（receivingtimeex/startworktimeex/endworktimeex）、
			// 推播通知廠商/工程師、maker 設定。本樣板僅記錄 makercode 於流轉軌跡。
			return nil
		})
}

// Accept 接受：3 → 4。對應舊 updateState4()。
func (s *JobWorkflowService) Accept(ctx context.Context, jobID, actor, content string) (*model.ItsBizJob, error) {
	return s.transition(ctx, jobID, actor, []string{JobStateAwaiting}, JobStateAccepted, circAssign,
		fallback(content, "工程師已接受工單"), nil)
}

// Reject 拒接：3 → 2。對應舊 updateState2()。
func (s *JobWorkflowService) Reject(ctx context.Context, jobID, actor, reason string) (*model.ItsBizJob, error) {
	return s.transition(ctx, jobID, actor, []string{JobStateAwaiting}, JobStateRejected, circReject,
		fallback(reason, "廠商拒接"), nil)
}

// Report 完工回報：4 → 5；寫 its_biz_job_report。對應舊 updateState5()。
func (s *JobWorkflowService) Report(ctx context.Context, jobID string, in ReportInput, actor string) (*model.ItsBizJob, error) {
	return s.transition(ctx, jobID, actor, []string{JobStateAccepted}, JobStateProcessed, circReport,
		fallback(in.Content, "完工回報"),
		func(tx *gorm.DB, job *model.ItsBizJob) error {
			now := time.Now()
			report := &model.ItsBizJobReport{
				Jobcode:       job.Jobcode,
				Completestate: sp(in.Completestate),
				Completeuser:  sp(actor),
				Engineer:      sp(fallback(in.Engineer, actor)),
				CompleteTime:  &now,
				Content:       sp(in.Content),
				Partscharge:   fp(in.Partscharge),
				Servicecharge: fp(in.Servicecharge),
				Discount:      fp(in.Discount),
				Totalpay:      fp(in.Partscharge + in.Servicecharge - in.Discount),
				CreateBy:      sp(actor),
				CreateTime:    &now,
			}
			if err := tx.Create(report).Error; err != nil {
				return fmt.Errorf("寫入完工回報失敗：%w", err)
			}
			job.CompleteTime = &now
			return tx.Model(&model.ItsBizJob{}).Where("id = ?", job.Id).
				Update("complete_time", now).Error
		})
}

// Decide 簽核：{6,7} → 9（通過）或 → 8（駁回）。對應舊 updateMainState9/8()。
func (s *JobWorkflowService) Decide(ctx context.Context, jobID, actor string, approve bool, content string) (*model.ItsBizJob, error) {
	to, ctype, msg := JobStateApproved, circApprove, "簽核通過"
	if !approve {
		to, ctype, msg = JobStateApprReject, circRefuse, "簽核駁回"
	}
	return s.transition(ctx, jobID, actor, []string{JobStateCompleted, JobStateVisited}, to, ctype,
		fallback(content, msg), nil)
}

// Settle 結算：5 → 6；建立 its_biz_receipt（彙總零件/服務/折扣）+ 寫 its_biz_partscharge 明細。
// 對應舊 ItsBizReceiptController.add() → addReceipt() → updateMainState6()。
func (s *JobWorkflowService) Settle(ctx context.Context, jobID string, in SettleInput, actor string) (*model.ItsBizJob, error) {
	// 彙總：parts = type∈{1,3,4}；service = type==2；totalpay = Σ(qty*price - discount)。
	var parts, service, discount, total float64
	for _, c := range in.Charges {
		line := c.Quantity*c.Price - c.Discount
		total += line
		discount += c.Discount
		if c.Chargetype == "2" {
			service += line
		} else {
			parts += line
		}
	}
	return s.transition(ctx, jobID, actor, []string{JobStateProcessed}, JobStateCompleted, circReceipt,
		fallback(in.Content, fmt.Sprintf("結算單建立，合計 %.2f", total)),
		func(tx *gorm.DB, job *model.ItsBizJob) error {
			now := time.Now()
			receipt := &model.ItsBizReceipt{
				Jobcode:       job.Jobcode,
				Receiptcode:   sp(deref(job.Jobcode) + "-R1"),
				Completestate: sp(in.Completestate),
				Content:       sp(in.Content),
				Partscharge:   fp(parts),
				Servicecharge: fp(service),
				Discount:      fp(discount),
				CreateBy:      sp(actor),
				CreateTime:    &now,
			}
			if err := tx.Create(receipt).Error; err != nil {
				return fmt.Errorf("建立結算單失敗：%w", err)
			}
			for _, c := range in.Charges {
				pc := &model.ItsBizPartscharge{
					Jobcode:     job.Jobcode,
					Receiptid:   sp(receipt.Id),
					Receiptcode: receipt.Receiptcode,
					Chargetype:  sp(c.Chargetype),
					Chargecode:  sp(c.Chargecode),
					Chargename:  sp(c.Chargename),
					Chargeclass: sp(c.Chargeclass),
					Quantity:    fp(c.Quantity),
					Price:       fp(c.Price),
					Discount:    fp(c.Discount),
					AllPrice:    fp(c.Quantity*c.Price - c.Discount),
					CreateBy:    sp(actor),
					CreateTime:  &now,
				}
				if err := tx.Create(pc).Error; err != nil {
					return fmt.Errorf("寫入零件計費失敗：%w", err)
				}
			}
			// TODO（待 owner 確認）：8.5 費用確認流程（ItsBizSys.chargeconfirm='01' 時 → 推播廠商確認）。
			return nil
		})
}

// FinanceSettle 財務結算：9 → 10。對應舊 updateMainState10()。
// （前端原以 Generic CRUD 直接 PUT state 達成，但 state 已被保護；改走此工作流端點。）
func (s *JobWorkflowService) FinanceSettle(ctx context.Context, jobID, actor, content string) (*model.ItsBizJob, error) {
	return s.transition(ctx, jobID, actor, []string{JobStateApproved}, JobStateSettled, circFinance,
		fallback(content, "財務結算"), nil)
}

// Cancel 作廢：多數未結束狀態 → 99；於 transaction 內一併寫入作廢原因。
// 對應舊 updateState99()。已關閉（11）/ 已作廢（99）不可再作廢。
func (s *JobWorkflowService) Cancel(ctx context.Context, jobID, actor, reason string) (*model.ItsBizJob, error) {
	allowedFrom := []string{
		"", JobStateRejected, JobStateAwaiting, JobStateAccepted, JobStateProcessed,
		JobStateCompleted, JobStateVisited, JobStateApprReject, JobStateApproved, JobStateSettled,
	}
	return s.transition(ctx, jobID, actor, allowedFrom, JobStateCancelled, circCancel,
		fallback(reason, "作廢"),
		func(tx *gorm.DB, job *model.ItsBizJob) error {
			return tx.Model(&model.ItsBizJob{}).Where("id = ?", job.Id).
				Update("cancelreason", reason).Error
		})
}

// ConfirmFee 8.5 費用確認（技師端 App 使用）：
//   - approve → 8.5→6（確認調整後費用，回到已完工）
//   - reject  → 8.5→5（不同意，退回「已處理」重新結算）
//
// 對應舊系統 8.5 費用確認子流程（§10.3）。注意：上游觸發點（結算後 ItsBizSys.chargeconfirm='01'
// 時 6→8.5 推播廠商確認）仍待 owner 確認後補；本端點負責 8.5 的下一步轉移。
func (s *JobWorkflowService) ConfirmFee(ctx context.Context, jobID, actor string, approve bool, content string) (*model.ItsBizJob, error) {
	to, msg := JobStateCompleted, "費用確認通過"
	if !approve {
		to, msg = JobStateProcessed, "費用確認退回"
	}
	return s.transition(ctx, jobID, actor, []string{JobStateFeeConfirm}, to, circFeeConfirm,
		fallback(content, msg), nil)
}

// ListCirculations 回傳某工單的流轉軌跡（時間軸；唯讀）。
func (s *JobWorkflowService) ListCirculations(ctx context.Context, jobcode string) ([]model.ItsBizCirculation, error) {
	var rows []model.ItsBizCirculation
	err := s.db.WithContext(ctx).Where("jobcode = ?", jobcode).Order("create_time ASC").Find(&rows).Error
	return rows, err
}

// ──────────────────────────────────────────────────────────────────────────
// 內部：狀態機轉移核心
// ──────────────────────────────────────────────────────────────────────────

// ErrInvalidTransition 表示當前狀態不允許此動作（handler 對應 409 Conflict）。
type ErrInvalidTransition struct {
	Current string
	Allowed []string
}

func (e *ErrInvalidTransition) Error() string {
	return fmt.Sprintf("工單目前狀態 %q 不允許此操作（需為 %v 之一）", e.Current, e.Allowed)
}

// transition 是所有工作流動作的共用骨架：
//
//	(transaction) 行鎖載入工單 → 驗證 from 狀態 → 更新 state + 跑 extra 副作用 + 寫流轉軌跡。
//
// 全部包在一個 transaction（§13）：state 與子表寫入 all-or-nothing。
//
// #8 並發安全：載入與狀態檢查改在 transaction 內以 SELECT ... FOR UPDATE 行鎖進行，
// 避免「交易外讀狀態、交易內無條件更新」造成兩個並發請求重複轉移（TOCTOU），
// 例如同時 settle 重複建立結算單與計費明細。
func (s *JobWorkflowService) transition(
	ctx context.Context, jobID, actor string,
	allowedFrom []string, to, ctype, content string,
	extra func(tx *gorm.DB, job *model.ItsBizJob) error,
) (*model.ItsBizJob, error) {
	var job model.ItsBizJob
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 行鎖載入（其他並發交易在此阻塞至本交易結束）。
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", jobID).First(&job).Error; err != nil {
			return err
		}
		cur := deref(job.State)
		if !contains(allowedFrom, cur) {
			return &ErrInvalidTransition{Current: cur, Allowed: allowedFrom}
		}
		if err := tx.Model(&model.ItsBizJob{}).Where("id = ?", jobID).
			Update("state", to).Error; err != nil {
			return err
		}
		if extra != nil {
			if err := extra(tx, &job); err != nil {
				return err
			}
		}
		now := time.Now()
		circ := &model.ItsBizCirculation{
			Jobcode:         job.Jobcode,
			Storecode:       job.Storecode,
			Circulationtype: sp(ctype),
			Content:         sp(content),
			CreateBy:        sp(actor),
			CreateTime:      &now,
		}
		return tx.Create(circ).Error
	})
	if err != nil {
		return nil, err
	}
	job.State = sp(to)
	return &job, nil
}

// ──────────────────────────────────────────────────────────────────────────
// 小工具
// ──────────────────────────────────────────────────────────────────────────

func sp(s string) *string   { return &s }
func fp(f float64) *float64 { return &f }
func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func fallback(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
func contains(ss []string, v string) bool {
	for _, s := range ss {
		if s == v {
			return true
		}
	}
	return false
}
