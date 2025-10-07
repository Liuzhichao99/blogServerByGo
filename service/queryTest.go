package service

import (
	"server/global"
	"server/model/database"
	"server/model/request"


)

type QueryTestService struct {
}

func (queryTestService *QueryTestService) QueryTest(id int) (queryTests []database.QueryTest, err error) {
	 err = global.DB.Where("id = ?",id).Limit(5).Find(&queryTests).Error //单一固定条件查询可以用，global.DB.筛选条件直接查
	if err != nil {
		return nil, err
	}
	return queryTests, nil
}

func (queryTestService *QueryTestService) QueryTest2(req request.QueryTestRequest) (queryTests []database.QueryTest, err error) {
	db := global.DB.Model(&database.QueryTest{}) // 基础查询,多条件判断 做筛选可以用DB.Model(&database.QueryTest{})方法

	if req.Name != "" {
		db = db.Where("name LIKE ?", "%"+req.Name+"%") // 根据名称模糊查询
	}
	
	if req.Id != nil {
		db = db.Where("id = ?", *req.Id) // 根据 ID 精确查询
	}

	 err = db.Limit(5).Find(&queryTests).Error
	if err != nil {
		return nil, err
	}
	return queryTests, nil
}

func (queryTestService *QueryTestService) QueryTest3(req request.QueryTestRequest) (row int64, err error) {
	// 构建要插入的数据
	newRecord := database.QueryTest{
		Name : req.Name,
	}

	result := global.DB.Create(&newRecord) // 使用 GORM 的 Create 方法插入新记录

	if result.Error != nil {
		return 0, result.Error // 如果插入失败，返回错误
	}

	return result.RowsAffected, nil // 返回受影响的行数

}


func (queryTestService *QueryTestService) QueryTest4(req request.QueryTestRequest) (int64,  error) {
	db := global.DB.Model(&database.QueryTest{}) // 基础查询,多条件判断 做筛选可以用DB.Model(&database.QueryTest{})方法

	
	if req.Id != nil {
		db = db.Where("id = ?", *req.Id) // 根据 ID 精确查询
	}

	result := db.Update("name",req.Name)

	err := result.Error

	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

func (queryTestService *QueryTestService) QueryTest5(req request.QueryTestRequest) (row int64, err error) {
	db := global.DB.Model(&database.QueryTest{}) // 基础查询,多条件判断 做筛选可以用DB.Model(&database.QueryTest{})方法

	if req.Name != "" {
		db = db.Where("name LIKE ?", "%"+req.Name+"%") // 根据名称模糊查询
	}
	
	if req.Id != nil {
		db = db.Where("id = ?", *req.Id) // 根据 ID 精确查询
	}

	 result := db.Delete(&database.QueryTest{})
	 row = result.RowsAffected
	 err = result.Error
	if err != nil {
		return 0, err
	}
	return row, nil
}