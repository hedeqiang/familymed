package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/handler"
	"github.com/hedeqiang/familymed/internal/middleware"
	"github.com/hedeqiang/familymed/pkg/response"
)

// RegisterFamilyRoutes 注册家庭路由
func RegisterFamilyRoutes(v1 *gin.RouterGroup) {
	medicineHandler := handler.NewMedicineHandler()
	locationHandler := handler.NewLocationHandler()

	family := v1.Group("/family")
	family.Use(middleware.JWTAuth())
	{
		family.POST("", func(c *gin.Context) {
			response.Success(c, gin.H{
				"message": "Create family - to be implemented",
			})
		})

		// 家庭药品管理
		familyMedicines := family.Group("/:family_id/medicines")
		{
			// 获取药品列表
			familyMedicines.GET("", medicineHandler.GetMedicineList)
			// 添加药品
			familyMedicines.POST("", medicineHandler.AddMedicine)
			// 获取即将过期的药品
			familyMedicines.GET("/expiring", medicineHandler.GetExpiringMedicines)
			// 获取药品详情
			familyMedicines.GET("/:medicine_id", medicineHandler.GetMedicineDetail)
			// 更新药品
			familyMedicines.PUT("/:medicine_id", medicineHandler.UpdateMedicine)
			// 删除药品
			familyMedicines.DELETE("/:medicine_id", medicineHandler.DeleteMedicine)
		}

		// 家庭位置管理
		familyLocations := family.Group("/:family_id/locations")
		{
			// 获取位置列表
			familyLocations.GET("", locationHandler.GetLocationList)
			// 获取位置树
			familyLocations.GET("/tree", locationHandler.GetLocationTree)
			// 添加位置
			familyLocations.POST("", locationHandler.CreateLocation)
			// 获取位置详情
			familyLocations.GET("/:location_id", locationHandler.GetLocationDetail)
			// 更新位置
			familyLocations.PUT("/:location_id", locationHandler.UpdateLocation)
			// 删除位置
			familyLocations.DELETE("/:location_id", locationHandler.DeleteLocation)
		}
	}
}
