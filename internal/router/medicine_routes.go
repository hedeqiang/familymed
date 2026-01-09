package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/handler"
	"github.com/hedeqiang/familymed/internal/middleware"
)

// RegisterMedicineRoutes 注册药品路由
func RegisterMedicineRoutes(v1 *gin.RouterGroup) {
	medicineHandler := handler.NewMedicineHandler()

	medicines := v1.Group("/medicines")
	medicines.Use(middleware.JWTAuth())
	{
		// OCR识别药品
		medicines.POST("/recognize", medicineHandler.RecognizeMedicine)
		// 搜索药品基础库
		medicines.GET("/search", medicineHandler.SearchMedicine)
		// 根据条形码查询
		medicines.GET("/barcode", medicineHandler.GetMedicineByBarcode)
	}
}
