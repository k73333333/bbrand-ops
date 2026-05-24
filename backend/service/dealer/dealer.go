package dealer

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

type Service struct{}

var Service = new(Service)

func (s *Service) List(ctx context.Context, name, phone string, status, page, size int) ([]map[string]interface{}, int, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}

	query := g.DB().Model("dealer")

	if name != "" {
		query = query.WhereLike("name", "%"+name+"%")
	}
	if phone != "" {
		query = query.WhereLike("phone", "%"+phone+"%")
	}
	if status >= 0 {
		query = query.Where("status", status)
	}

	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	list, err := query.Page(page, size).Order("id DESC").All()
	if err != nil {
		return nil, 0, err
	}

	return list.ToList(), total, nil
}

func (s *Service) Info(ctx context.Context, id int) (map[string]interface{}, error) {
	result, err := g.DB().Model("dealer").Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.Map(), nil
}

func (s *Service) Create(ctx context.Context, data g.Map) error {
	_, err := g.DB().Model("dealer").Insert(data)
	return err
}

func (s *Service) Update(ctx context.Context, id int, data g.Map) error {
	delete(data, "id")
	_, err := g.DB().Model("dealer").Where("id", id).Update(data)
	return err
}

func (s *Service) Delete(ctx context.Context, id int) error {
	_, err := g.DB().Model("dealer").Where("id", id).Delete()
	return err
}

func (s *Service) ApplyList(ctx context.Context, status, page, size int) ([]map[string]interface{}, int, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}

	query := g.DB().Model("dealer_apply")

	if status >= 0 {
		query = query.Where("status", status)
	}

	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	list, err := query.Page(page, size).Order("created_at DESC").All()
	if err != nil {
		return nil, 0, err
	}

	return list.ToList(), total, nil
}

func (s *Service) ApplyInfo(ctx context.Context, id int) (map[string]interface{}, error) {
	result, err := g.DB().Model("dealer_apply").Where("id", id).One()
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.Map(), nil
}

func (s *Service) ApplyCreate(ctx context.Context, data g.Map) error {
	_, err := g.DB().Model("dealer_apply").Insert(data)
	return err
}

func (s *Service) ApplyAudit(ctx context.Context, id, status int, auditUser, auditRemark string) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Model("dealer_apply").Where("id", id).Update(g.Map{
			"status":        status,
			"audit_user":    auditUser,
			"audit_time":    time.Now(),
			"audit_remark":  auditRemark,
		})
		if err != nil {
			return err
		}

		if status == 1 {
			applyInfo, err := tx.Model("dealer_apply").Where("id", id).One()
			if err != nil {
				return err
			}
			if applyInfo != nil {
				_, err = tx.Model("dealer").Insert(g.Map{
					"name":     applyInfo.GetString("company_name", applyInfo.GetString("name")),
					"contact":  applyInfo.GetString("name"),
					"phone":    applyInfo.GetString("phone"),
					"email":    applyInfo.GetString("email"),
					"address":  applyInfo.GetString("address"),
					"province": applyInfo.GetString("province"),
					"city":     applyInfo.GetString("city"),
					"district": applyInfo.GetString("district"),
					"status":   1,
				})
				if err != nil {
					return err
				}
			}
		}

		return nil
	})
}
