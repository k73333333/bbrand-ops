/*
 * @Description: 经销商政策与等级定价服务模块，处理任务、返利等逻辑
 */
package policy

import (
	"bbrand-backend/api/models"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type Service struct{}

func New() *Service {
	return &Service{}
}

// ListTasks 获取经销商任务指标列表
func (s *Service) ListTasks(page, size int, levelId uint, taskType int) ([]models.DistributorTask, int, error) {
	var list []models.DistributorTask
	query := g.DB().Model("distributor_tasks") // 假设表名
	if levelId > 0 {
		query = query.Where("level_id = ?", levelId)
	}
	if taskType > 0 {
		query = query.Where("task_type = ?", taskType)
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

// SaveTask 保存（新增/更新）经销商任务
func (s *Service) SaveTask(task *models.DistributorTask) error {
	if task.ID > 0 {
		task.UpdatedAt = time.Now()
		_, err := g.DB().Model("distributor_tasks").Where("id = ?", task.ID).Update(task)
		return err
	}
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	_, err := g.DB().Model("distributor_tasks").Insert(task)
	return err
}

// ListRebates 获取返利列表
func (s *Service) ListRebates(page, size int, distributorId uint) ([]models.DistributorRebate, int, error) {
	var list []models.DistributorRebate
	query := g.DB().Model("distributor_rebates")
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

// CalculateRebate 模拟触发达标返利计算逻辑（此处简化为直接写入记录）
func (s *Service) CalculateRebate(distributorId uint, taskId uint, period string, achievedAmount int64) error {
	var task models.DistributorTask
	err := g.DB().Model("distributor_tasks").Where("id = ?", taskId).Scan(&task)
	if err != nil {
		return err
	}
	
	// 计算返利：实际完成金额 * 返利比例 / 10000
	rebateAmount := (achievedAmount * int64(task.RebateRate)) / 10000

	rebate := models.DistributorRebate{
		DistributorID:  distributorId,
		TaskID:         taskId,
		Period:         period,
		AchievedAmount: achievedAmount,
		RebateAmount:   rebateAmount,
		Status:         0, // 待发放
	}
	rebate.CreatedAt = time.Now()
	rebate.UpdatedAt = time.Now()
	
	_, err = g.DB().Model("distributor_rebates").Insert(rebate)
	return err
}
