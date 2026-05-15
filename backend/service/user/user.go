package user

import (
	"errors"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
)

type UserInfo struct {
	Id        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	RoleId    uint      `json:"role_id"`
	RoleName  string    `json:"role_name"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Service struct{}

func New() *Service {
	return &Service{}
}

func (s *Service) Login(username, password string) (*UserInfo, error) {
	var user UserInfo
	err := g.DB().Model("user").
		Where("username = ?", username).
		LeftJoin("role", "user.role_id = role.id").
		Fields("user.*, role.name as role_name").
		One(&user)
	if err != nil {
		return nil, err
	}
	if user.Id == 0 {
		return nil, errors.New("用户名或密码错误")
	}
	
	hashedPassword := gmd5.MustEncrypt(password)
	if user.Password != hashedPassword {
		return nil, errors.New("用户名或密码错误")
	}
	
	if user.Status != 1 {
		return nil, errors.New("账号已禁用")
	}
	
	return &user, nil
}

func (s *Service) Register(username, password, email, phone string) (uint, error) {
	count, err := g.DB().Model("user").Where("username = ?", username).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("用户名已存在")
	}
	
	hashedPassword := gmd5.MustEncrypt(password)
	
	result, err := g.DB().Model("user").Insert(g.Map{
		"username":  username,
		"password":  hashedPassword,
		"email":     email,
		"phone":     phone,
		"role_id":   2,
		"status":    1,
		"created_at": g.Time(),
		"updated_at": g.Time(),
	})
	if err != nil {
		return 0, err
	}
	
	return result.LastInsertId(), nil
}

func (s *Service) List(page, size int, keyword string) ([]UserInfo, int, error) {
	var list []UserInfo
	query := g.DB().Model("user").
		LeftJoin("role", "user.role_id = role.id").
		Fields("user.*, role.name as role_name")
	
	if keyword != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	
	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}
	
	err = query.Page(page, size).Order("created_at DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}
	
	return list, total, nil
}

func (s *Service) Info(id uint) (*UserInfo, error) {
	var user UserInfo
	err := g.DB().Model("user").
		Where("id = ?", id).
		LeftJoin("role", "user.role_id = role.id").
		Fields("user.*, role.name as role_name").
		One(&user)
	if err != nil {
		return nil, err
	}
	if user.Id == 0 {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

func (s *Service) Create(username, password, email, phone string, roleId uint, status int) (uint, error) {
	count, err := g.DB().Model("user").Where("username = ?", username).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("用户名已存在")
	}
	
	hashedPassword := gmd5.MustEncrypt(password)
	
	result, err := g.DB().Model("user").Insert(g.Map{
		"username":   username,
		"password":   hashedPassword,
		"email":      email,
		"phone":      phone,
		"role_id":    roleId,
		"status":     status,
		"created_at": g.Time(),
		"updated_at": g.Time(),
	})
	if err != nil {
		return 0, err
	}
	
	return result.LastInsertId(), nil
}

func (s *Service) Update(id uint, username, password, email, phone string, roleId uint, status int) error {
	data := g.Map{}
	if username != "" {
		data["username"] = username
	}
	if password != "" {
		data["password"] = gmd5.MustEncrypt(password)
	}
	if email != "" {
		data["email"] = email
	}
	if phone != "" {
		data["phone"] = phone
	}
	if roleId > 0 {
		data["role_id"] = roleId
	}
	if status >= 0 {
		data["status"] = status
	}
	data["updated_at"] = g.Time()
	
	if len(data) == 1 {
		return errors.New("没有需要更新的字段")
	}
	
	_, err := g.DB().Model("user").Where("id = ?", id).Update(data)
	return err
}

func (s *Service) Delete(id uint) error {
	_, err := g.DB().Model("user").Where("id = ?", id).Delete()
	return err
}

func (s *Service) AssignRole(userId, roleId uint) error {
	_, err := g.DB().Model("user").Where("id = ?", userId).Update(g.Map{
		"role_id":    roleId,
		"updated_at": g.Time(),
	})
	return err
}
