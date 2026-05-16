/*
 * @Description: 订单及风控服务模块，处理线上提单与风控拦截逻辑
 */
package order

import (
	"bbrand-backend/api/models"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

type OrderItemReq struct {
	SkuID     uint  `json:"sku_id"`
	Quantity  int   `json:"quantity"`
	UnitPrice int64 `json:"unit_price"`
}

// SubmitOrder 线上提单核心逻辑（包含风控拦截校验）
func (s *Service) SubmitOrder(ctx g.Ctx, distributorId uint, items []OrderItemReq, remark string) error {
	return g.DB().Transaction(ctx, func(ctx g.Ctx, tx gdb.TX) error {
		// 1. 黑名单校验
		var blacklist models.Blacklist
		err := tx.Model("blacklists").Where("distributor_id = ? AND status = 1", distributorId).Scan(&blacklist)
		if err == nil && blacklist.ID > 0 {
			// 记录风控拦截日志
			s.logRisk(tx, distributorId, 0, "触发黑名单管控: "+blacklist.Reason, items)
			return errors.New("账号处于黑名单中，禁止提单")
		}

		// 2. 价格异常/低价拦截校验
		// 获取风控规则中类型为1(低价拦截)的配置
		var lowPriceRule models.RiskControlRule
		err = tx.Model("risk_control_rules").Where("rule_type = 1 AND status = 1").Scan(&lowPriceRule)
		if err == nil && lowPriceRule.ID > 0 {
			// 假设 rule_value 是全局最低允许的单价或折扣，这里简化为所有单品单价不能低于 config 的绝对值(分)
			minPrice := gconv.Int64(lowPriceRule.RuleValue)
			for _, item := range items {
				if item.UnitPrice < minPrice {
					reason := fmt.Sprintf("SKU[%d]单价[%d]低于平台底价拦截线[%d]", item.SkuID, item.UnitPrice, minPrice)
					s.logRisk(tx, distributorId, lowPriceRule.ID, reason, items)
					if lowPriceRule.ActionType == 1 {
						return errors.New("触发低价拦截: " + reason)
					}
					// 若 action_type 为2可转人工审核（此处逻辑暂略，可将订单状态设为待审核）
				}
			}
		}

		// 3. 计算总金额并生成订单
		var totalAmount int64 = 0
		orderNo := fmt.Sprintf("PO%d%d", time.Now().Unix(), distributorId)

		var orderItems []models.OrderItem
		for _, item := range items {
			subTotal := item.UnitPrice * int64(item.Quantity)
			totalAmount += subTotal

			orderItem := models.OrderItem{
				SkuID:     item.SkuID,
				Quantity:  item.Quantity,
				UnitPrice: item.UnitPrice,
				SubTotal:  subTotal,
			}
			orderItem.CreatedAt = time.Now()
			orderItem.UpdatedAt = time.Now()
			orderItems = append(orderItems, orderItem)
		}

		// 4. 保存主订单
		order := models.PurchaseOrder{
			OrderNo:       orderNo,
			DistributorID: distributorId,
			TotalAmount:   totalAmount,
			PayStatus:     0,
			OrderStatus:   0, // 待审核
			Remark:        remark,
		}
		order.CreatedAt = time.Now()
		order.UpdatedAt = time.Now()

		orderId, err := tx.Model("purchase_orders").InsertAndGetId(order)
		if err != nil {
			return err
		}

		// 5. 保存订单明细
		for i := range orderItems {
			orderItems[i].OrderID = uint(orderId)
		}
		_, err = tx.Model("order_items").Insert(orderItems)
		return err
	})
}

// logRisk 记录风控拦截日志
func (s *Service) logRisk(tx gdb.TX, distributorId uint, ruleId uint, reason string, snapshotData interface{}) {
	snapshotBytes, _ := json.Marshal(snapshotData)
	logEntry := models.OrderRiskLog{
		DistributorID:   distributorId,
		RuleID:          ruleId,
		InterceptReason: reason,
		OrderSnapshot:   string(snapshotBytes),
	}
	logEntry.CreatedAt = time.Now()
	logEntry.UpdatedAt = time.Now()
	tx.Model("order_risk_logs").Insert(logEntry)
}

// ListOrders 获取订单列表
func (s *Service) ListOrders(page, size int, distributorId uint) ([]models.PurchaseOrder, int, error) {
	var list []models.PurchaseOrder
	query := g.DB().Model("purchase_orders")
	if distributorId > 0 {
		query = query.Where("distributor_id = ?", distributorId)
	}

	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	err = query.Page(page, size).Order("id DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListRiskLogs 获取风控日志列表
func (s *Service) ListRiskLogs(page, size int) ([]models.OrderRiskLog, int, error) {
	var list []models.OrderRiskLog
	query := g.DB().Model("order_risk_logs")

	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	err = query.Page(page, size).Order("id DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
