/*
 * @Description: 经销商政策与返利控制器
 */
package policy

import (
	"bbrand-backend/api/models"
	"bbrand-backend/service/policy"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

type Controller struct {
	service *policy.Service
}

func New() *Controller {
	return &Controller{
		service: policy.New(),
	}
}

type ListTasksReq struct {
	g.Meta   `path:"/api/admin/policy/tasks" method:"get" tags:"政策管理" summary:"获取任务列表"`
	Page     int  `json:"page" v:"min:1#页码最小为1"`
	Size     int  `json:"size" v:"min:1#每页数量最小为1"`
	LevelId  uint `json:"level_id"`
	TaskType int  `json:"task_type"`
}

func (c *Controller) ListTasks(r *ghttp.Request) {
	var req ListTasksReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	
	list, total, err := c.service.ListTasks(req.Page, req.Size, req.LevelId, req.TaskType)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}

type SaveTaskReq struct {
	g.Meta       `path:"/api/admin/policy/task/save" method:"post" tags:"政策管理" summary:"保存任务"`
	ID           uint  `json:"id"`
	LevelID      uint  `json:"level_id" v:"required#等级ID不能为空"`
	TaskType     int   `json:"task_type" v:"required#任务类型不能为空"`
	TargetAmount int64 `json:"target_amount" v:"required#目标金额不能为空"`
	RebateRate   int   `json:"rebate_rate" v:"required#返利比例不能为空"`
	Status       int   `json:"status"`
}

func (c *Controller) SaveTask(r *ghttp.Request) {
	var req SaveTaskReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	
	task := &models.DistributorTask{
		BaseModel: models.BaseModel{ID: req.ID},
		LevelID: req.LevelID,
		TaskType: req.TaskType,
		TargetAmount: req.TargetAmount,
		RebateRate: req.RebateRate,
		Status: req.Status,
	}
	
	if err := c.service.SaveTask(task); err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "保存成功", "data": nil})
}

type ListRebatesReq struct {
	g.Meta        `path:"/api/admin/policy/rebates" method:"get" tags:"政策管理" summary:"获取返利列表"`
	Page          int  `json:"page" v:"min:1#页码最小为1"`
	Size          int  `json:"size" v:"min:1#每页数量最小为1"`
	DistributorId uint `json:"distributor_id"`
}

func (c *Controller) ListRebates(r *ghttp.Request) {
	var req ListRebatesReq
	if err := r.Parse(&req); err != nil {
		r.Response.WriteJson(g.Map{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	if req.Page == 0 { req.Page = 1 }
	if req.Size == 0 { req.Size = 10 }
	
	list, total, err := c.service.ListRebates(req.Page, req.Size, req.DistributorId)
	if err != nil {
		r.Response.WriteJson(g.Map{"code": 500, "msg": err.Error(), "data": nil})
		return
	}
	r.Response.WriteJson(g.Map{"code": 200, "msg": "success", "data": g.Map{"list": list, "total": total}})
}
