// 这是一个数据库操作示例
// 展示如何使用 GORM 进行各种数据库操作
// 本示例展示常见的 CRUD 操作

package main

import (
	"fmt"

	sqlite "github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// Book 书籍模型示例
type Book struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`        // 书名
	Author   string `json:"author"`       // 作者
	Category string `json:"category"`     // 分类
	Price    float64 `json:"price"`       // 价格
	Stock    int    `json:"stock"`        // 库存
}

// 数据库操作示例函数
func databaseExample() {
	// 连接到 SQLite 数据库（如果文件不存在，GORM 会自动创建）
	db, err := gorm.Open(sqlite.Open("example.db"), &gorm.Config{})
	if err != nil {
		fmt.Println("数据库连接失败:", err)
		return
	}
	
	// 自动迁移（创建或更新表）
	db.AutoMigrate(&Book{})
	
	// === CREATE 操作 ===
	
	// 创建单条记录
	book1 := Book{
		Title:    "Go 语言圣经",
		Author:   "Alan Donovan & Brian Kernighan",
		Category: "编程",
		Price:    89.0,
		Stock:    10,
	}
	result := db.Create(&book1)
	fmt.Println("创建成功，ID:", book1.ID, "影响行数:", result.RowsAffected)
	
	// 批量创建
	books := []Book{
		{Title: "设计模式", Author: "Gang of Four", Category: "设计", Price: 68.0, Stock: 5},
		{Title: "代码整洁之道", Author: "Robert C. Martin", Category: "编程", Price: 79.0, Stock: 8},
		{Title: "人月神话", Author: "Frederick P. Brooks Jr.", Category: "项目管理", Price: 59.0, Stock: 3},
	}
	db.Create(&books)
	fmt.Println("批量创建成功")
	
	// === READ 操作 ===
	
	// 查询单条记录（根据主键）
	var book Book
	db.First(&book, 1)  // 查询 ID 为 1 的记录
	fmt.Printf("查询结果: ID=%d, Title=%s\n", book.ID, book.Title)
	
	// 查询所有记录
	var allBooks []Book
	db.Find(&allBooks)
	fmt.Printf("共找到 %d 本书\n", len(allBooks))
	
	// 条件查询
	var progBooks []Book
	db.Where("category = ?", "编程").Find(&progBooks)
	fmt.Printf("编程类书籍有 %d 本\n", len(progBooks))
	
	// 多条件查询
	var expensiveBooks []Book
	db.Where("price > ?", 70).Where("stock > ?", 5).Find(&expensiveBooks)
	fmt.Printf("价格 > 70 且库存 > 5 的书籍有 %d 本\n", len(expensiveBooks))
	
	// 使用 OR 条件
	var specialBooks []Book
	db.Where("author = ?", "Robert C. Martin").Or("price > ?", 80).Find(&specialBooks)
	fmt.Printf("作者是 Robert C. Martin 或价格 > 80 的书籍有 %d 本\n", len(specialBooks))
	
	// 排序查询
	var sortedBooks []Book
	db.Order("price desc").Find(&sortedBooks)
	fmt.Println("按价格降序排列的前3本书:")
	for i := 0; i < 3 && i < len(sortedBooks); i++ {
		fmt.Printf("  %s: %.2f\n", sortedBooks[i].Title, sortedBooks[i].Price)
	}
	
	// 限制和偏移（分页）
	var pageBooks []Book
	pageNum := 1
	pageSize := 2
	offset := (pageNum - 1) * pageSize
	db.Offset(offset).Limit(pageSize).Find(&pageBooks)
	fmt.Printf("第 %d 页（每页 %d 条）的书籍:\n", pageNum, pageSize)
	for _, b := range pageBooks {
		fmt.Printf("  %s\n", b.Title)
	}
	
	// 统计
	var count int64
	db.Model(&Book{}).Count(&count)
	fmt.Printf("数据库中共有 %d 本书\n", count)
	
	// === UPDATE 操作 ===
	
	// 更新单个字段
	db.Model(&Book{}).Where("id = ?", 1).Update("stock", 12)
	fmt.Println("更新库存成功")
	
	// 更新多个字段
	db.Model(&Book{}).Where("title = ?", "Go 语言圣经").Updates(Book{
		Price: 85.0,
		Stock: 15,
	})
	fmt.Println("更新多个字段成功")
	
	// 使用 map 更新（只更新指定字段）
	db.Model(&Book{}).Where("category = ?", "编程").Update("stock", gorm.Expr("stock - ?", 1))
	fmt.Println("编程类书籍库存减 1")
	
	// === DELETE 操作 ===
	
	// 软删除（GORM 的标准做法）
	// 需要在模型中添加 DeletedAt 字段
	// db.Delete(&book, 1)  // 删除 ID 为 1 的记录
	
	// 硬删除（真正删除）
	// db.Unscoped().Delete(&book)
	
	// 条件删除
	// db.Where("stock < ?", 1).Delete(&Book{})
	
	fmt.Println("\n示例完成！")
}

// === 常用的 GORM 操作总结 ===
/*

查询操作：
- First(&result):        查询第一条记录
- Last(&result):         查询最后一条记录
- Find(&results):        查询所有匹配的记录
- Count(&count):         统计记录数
- Pluck("field", &values): 查询单个列

条件操作：
- Where(条件, 参数):      添加 WHERE 条件
- Or(条件, 参数):        添加 OR 条件
- Not(条件, 参数):       添加 NOT 条件
- In(field, values):    IN 查询
- Like("%value%"):      模糊查询

排序和分页：
- Order("field desc"):   排序
- Limit(n):             限制结果数
- Offset(n):            偏移

更新操作：
- Save(&model):         保存（创建或更新）
- Update("field", value): 更新单个字段
- Updates(map):         更新多个字段
- Updates(model):       使用模型更新

删除操作：
- Delete(&model):       软删除
- Unscoped().Delete():  硬删除

聚合操作：
- Count(&count):        计数
- Sum("field", &total): 求和
- Avg("field", &avg):   平均值
*/

// 注意：这是一个示例文件，包名应为 main 但函数名改为 main
// 实际项目中请参考项目的数据库实现
