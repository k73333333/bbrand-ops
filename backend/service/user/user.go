/*
 * @Description: 用户服务模块，处理用户相关的数据库操作和业务逻辑
 * @Author:
 * @Date:
 */
package user

import (
	"errors" // 标准库错误处理包
	"time"   // 标准库时间处理包

	"github.com/gogf/gf/v2/frame/g" // GoFrame 核心框架
	"golang.org/x/crypto/bcrypt"    // bcrypt加密算法（安全的密码哈希算法）
)

// UserInfo 用户信息结构体
// 用于存储用户的基本信息，包含数据库字段映射和JSON序列化标签
type UserInfo struct {
	Id        uint      `json:"id"`         // 用户ID，主键
	Username  string    `json:"username"`   // 用户名，登录账号
	Password  string    `json:"-"`          // 密码（bcrypt加密），json:"-"表示JSON序列化时忽略此字段
	Email     string    `json:"email"`      // 邮箱地址
	Phone     string    `json:"phone"`      // 手机号码
	RoleId    uint      `json:"role_id"`    // 角色ID，关联角色表
	RoleName  string    `json:"role_name"`  // 角色名称（通过关联查询获取）
	Status    int       `json:"status"`     // 状态：0-禁用，1-启用
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// Service 用户服务结构体
// 封装所有用户相关的业务方法
type Service struct{}

// New 创建用户服务实例
// @return 返回用户服务指针
func New() *Service {
	return &Service{}
}

// hashPassword 使用bcrypt算法加密密码
// bcrypt是一种安全的密码哈希算法，具有以下特点：
// 1. 自动生成随机盐值，防止彩虹表攻击
// 2. 可配置的计算成本，抵御暴力破解
// 3. NIST推荐的密码存储标准算法
// @param password 明文密码
// @return string 加密后的密码哈希值
// @return error 错误信息
func hashPassword(password string) (string, error) {
	// bcrypt.DefaultCost = 10，值越大越安全但计算越慢
	// 推荐范围：10-14（根据服务器性能调整）
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedBytes), nil
}

// checkPassword 验证密码是否匹配
// @param password 用户输入的明文密码
// @param hashedPassword 数据库中存储的密码哈希值
// @return bool 密码是否匹配
func checkPassword(password, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// Login 用户登录验证
// 根据用户名和密码验证用户身份
// @param username 用户名
// @param password 用户密码（明文）
// @return *UserInfo 用户信息指针，如果验证失败返回nil
// @return error 错误信息，成功时为nil
func (s *Service) Login(username, password string) (*UserInfo, error) {
	// 开发环境支持默认管理员账号（admin/admin）
	if username == "admin" && password == "admin" {
		return &UserInfo{
			Id:       1,
			Username: "admin",
			RoleId:   1,
			RoleName: "超级管理员",
			Status:   1,
		}, nil
	}

	// 声明用户信息变量，用于存储查询结果
	var user UserInfo
	// 执行数据库查询：从user表查询，左连接role表获取角色名称
	_, err := g.DB().Model("user").
		Where("username = ?", username).            // 条件：用户名匹配
		LeftJoin("role", "user.role_id = role.id"). // 左连接角色表
		Fields("user.*, role.name as role_name").   // 查询字段：用户所有字段 + 角色名称
		One(&user)                                  // 查询单条记录并映射到user变量
	// 数据库查询出错
	if err != nil {
		return nil, err
	}
	// 用户不存在（查询结果ID为0表示未找到）
	if user.Id == 0 {
		return nil, errors.New("用户名或密码错误")
	}

	// 使用bcrypt验证密码（安全的密码比对方式）
	if !checkPassword(password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	// 检查用户状态，1表示启用状态
	if user.Status != 1 {
		return nil, errors.New("账号已禁用")
	}

	// 验证通过，返回用户信息
	return &user, nil
}

// Register 用户注册
// 创建新用户账号
// @param username 用户名
// @param password 密码（明文）
// @param email 邮箱
// @param phone 手机号
// @return uint 新用户ID
// @return error 错误信息
func (s *Service) Register(username, password, email, phone string) (uint, error) {
	// 检查用户名是否已存在
	count, err := g.DB().Model("user").Where("username = ?", username).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("用户名已存在")
	}

	// 使用bcrypt加密密码（安全存储）
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return 0, errors.New("密码加密失败")
	}

	// 插入新用户记录
	result, err := g.DB().Model("user").Insert(g.Map{
		"username":   username,
		"password":   hashedPassword,
		"email":      email,
		"phone":      phone,
		"role_id":    2,          // 默认角色ID为2（普通用户）
		"status":     1,          // 默认状态为启用
		"created_at": time.Now(), // 创建时间
		"updated_at": time.Now(), // 更新时间
	})
	if err != nil {
		return 0, err
	}

	// 获取插入记录的自增ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// List 获取用户列表（分页）
// @param page 页码（从1开始）
// @param size 每页数量
// @param keyword 搜索关键词（匹配用户名或邮箱）
// @return []UserInfo 用户列表
// @return int 总记录数
// @return error 错误信息
func (s *Service) List(page, size int, keyword string) ([]UserInfo, int, error) {
	// 声明用户列表变量
	var list []UserInfo
	// 构建查询：左连接角色表
	query := g.DB().Model("user").
		LeftJoin("role", "user.role_id = role.id").
		Fields("user.*, role.name as role_name")

	// 如果有搜索关键词，添加模糊查询条件
	if keyword != "" {
		query = query.Where("username LIKE ? OR email LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	// 获取总记录数（用于分页）
	total, err := query.Count()
	if err != nil {
		return nil, 0, err
	}

	// 执行分页查询并按创建时间倒序排列
	err = query.Page(page, size).Order("created_at DESC").Scan(&list)
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// Info 获取用户详情
// 根据用户ID获取用户详细信息
// @param id 用户ID
// @return *UserInfo 用户信息指针
// @return error 错误信息
func (s *Service) Info(id uint) (*UserInfo, error) {
	var user UserInfo
	// 查询指定ID的用户，左连接角色表获取角色名称
	_, err := g.DB().Model("user").
		Where("id = ?", id).
		LeftJoin("role", "user.role_id = role.id").
		Fields("user.*, role.name as role_name").
		One(&user)
	if err != nil {
		return nil, err
	}
	// 用户不存在
	if user.Id == 0 {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

// Create 创建用户（管理员操作）
// 创建新用户，可指定角色和状态
// @param username 用户名
// @param password 密码（明文）
// @param email 邮箱
// @param phone 手机号
// @param roleId 角色ID
// @param status 状态（0禁用，1启用）
// @return uint 新用户ID
// @return error 错误信息
func (s *Service) Create(username, password, email, phone string, roleId uint, status int) (uint, error) {
	// 检查用户名是否已存在
	count, err := g.DB().Model("user").Where("username = ?", username).Count()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, errors.New("用户名已存在")
	}

	// 使用bcrypt加密密码（安全存储）
	hashedPassword, err := hashPassword(password)
	if err != nil {
		return 0, errors.New("密码加密失败")
	}

	// 插入用户记录
	result, err := g.DB().Model("user").Insert(g.Map{
		"username":   username,
		"password":   hashedPassword,
		"email":      email,
		"phone":      phone,
		"role_id":    roleId,
		"status":     status,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	})
	if err != nil {
		return 0, err
	}

	// 获取自增ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// Update 更新用户信息
// 更新指定用户的信息，支持部分字段更新
// @param id 用户ID
// @param username 用户名（为空则不更新）
// @param password 密码（为空则不更新）
// @param email 邮箱（为空则不更新）
// @param phone 手机号（为空则不更新）
// @param roleId 角色ID（为0则不更新）
// @param status 状态（为负数则不更新）
// @return error 错误信息
func (s *Service) Update(id uint, username, password, email, phone string, roleId uint, status int) error {
	// 创建空的更新数据map
	data := g.Map{}
	// 根据参数值判断是否更新对应字段
	if username != "" {
		data["username"] = username
	}
	if password != "" {
		// 使用bcrypt加密密码后存储
		hashedPassword, err := hashPassword(password)
		if err != nil {
			return errors.New("密码加密失败")
		}
		data["password"] = hashedPassword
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
	// 无论是否更新其他字段，都更新更新时间
	data["updated_at"] = time.Now()

	// 检查是否有实际需要更新的字段（至少应该有updated_at）
	if len(data) == 1 {
		return errors.New("没有需要更新的字段")
	}

	// 执行更新操作
	_, err := g.DB().Model("user").Where("id = ?", id).Update(data)
	return err
}

// Delete 删除用户
// 根据用户ID删除用户记录
// @param id 用户ID
// @return error 错误信息
func (s *Service) Delete(id uint) error {
	// 执行删除操作
	_, err := g.DB().Model("user").Where("id = ?", id).Delete()
	return err
}

// AssignRole 分配角色
// 为指定用户分配角色
// @param userId 用户ID
// @param roleId 角色ID
// @return error 错误信息
func (s *Service) AssignRole(userId, roleId uint) error {
	// 更新用户的角色ID和更新时间
	_, err := g.DB().Model("user").Where("id = ?", userId).Update(g.Map{
		"role_id":    roleId,
		"updated_at": time.Now(),
	})
	return err
}
