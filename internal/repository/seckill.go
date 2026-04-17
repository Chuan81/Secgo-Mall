package repository

import "github.com/Chuan81/secgo-mall/internal/model"

// CreateSeckill 创建秒杀活动
func CreateSeckill(s *model.Seckill) error {
	return DB.Create(s).Error
}

// GetSeckillByID 根据ID获取秒杀活动
func GetSeckillByID(id uint) (*model.Seckill, error) {
	var seckill model.Seckill

	// 这里我们使用First方法来获取单个秒杀活动，如果没有找到会返回错误
	if err := DB.First(&seckill, id).Error; err != nil {
		return nil, err
	}

	// 如果找到了秒杀活动，返回秒杀活动信息
	return &seckill, nil
}

// GetActiveSeckillList 获取秒杀活动列表
func GetActiveSeckillList() ([]*model.Seckill, error) {
	var list []*model.Seckill

	// 寻找status值为1(即正在活跃的秒杀活动)
	err := DB.Where("status = ?", 1).Find(&list).Error
	return list, err
}

// GetAllSeckillList 获取所有秒杀活动列表
func GetAllSeckillList() ([]*model.Seckill, error) {
	var list []*model.Seckill
	err := DB.Find(&list).Error
	return list, err
}

// UpdateSeckillStatus 更新秒杀活动状态
// status值 0: 未开始, 1: 进行中, 2: 已结束
func UpdateSeckillStatus(id uint, status int) error {
	return DB.Model(&model.Seckill{}).Where("id = ?", id).Update("status", status).Error
}

func GetActiveSeckillListPaginated(page, size int) ([]*model.Seckill, int64, error) {
	var list []*model.Seckill
	var total int64

	query := DB.Where("status = ?", 1)
	query.Model(&model.Seckill{}).Count(&total)

	offset := (page - 1) * size
	err := query.Offset(offset).Limit(size).Find(&list).Error
	return list, total, err
}

func GetAllSeckillListPaginated(page, size int) ([]*model.Seckill, int64, error) {
	var list []*model.Seckill
	var total int64

	query := DB.Model(&model.Seckill{})
	query.Count(&total)

	offset := (page - 1) * size
	err := query.Offset(offset).Limit(size).Order("created_at DESC").Find(&list).Error
	return list, total, err
}
