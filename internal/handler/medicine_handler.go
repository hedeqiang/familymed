package handler

import (
	"github.com/hedeqiang/familymed/internal/dto/request"

	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/service"
	"github.com/hedeqiang/familymed/pkg/response"
)

// MedicineHandler 药品处理器
type MedicineHandler struct {
	medicineService service.MedicineService
}

// NewMedicineHandler 创建药品处理器
func NewMedicineHandler() *MedicineHandler {
	return &MedicineHandler{
		medicineService: service.NewMedicineService(),
	}
}

// RecognizeMedicine OCR识别药品
// @Summary OCR识别药品信息
// @Description 通过图片URL识别药品信息
// @Tags medicine
// @Accept json
// @Produce json
// @Security Bearer
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Param request body request.MedicineRecognizeRequest true "识别请求"
// @Success 200 {object} response.Response{data=response.MedicineRecognizeResponse}
// @Router /medicines/recognize [post]
func (h *MedicineHandler) RecognizeMedicine(c *gin.Context) {
	var req request.MedicineRecognizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的请求参数: "+err.Error())
		return
	}

	result, err := h.medicineService.RecognizeMedicine(req.ImageURL)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineRecognizeFailed, "药品识别失败: "+err.Error())
		return
	}

	response.Success(c, result)
}

// SearchMedicine 搜索药品基础库
// @Summary 搜索药品基础库
// @Description 根据关键词搜索药品基础库
// @Tags medicine
// @Accept json
// @Produce json
// @Param keyword query string true "搜索关键词"
// @Param limit query int false "返回数量限制" default(10)
// @Security Bearer
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Success 200 {object} response.Response{data=[]entity.Medicine}
// @Security Bearer
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Router /medicines/search [get]
func (h *MedicineHandler) SearchMedicine(c *gin.Context) {
	keyword := c.Query("keyword")
	if keyword == "" {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "搜索关键词不能为空")
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	medicines, err := h.medicineService.SearchMedicineByName(keyword, limit)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "搜索失败: "+err.Error())
		return
	}

	response.Success(c, medicines)
}

// GetMedicineByBarcode 根据条形码获取药品信息
// @Summary 根据条形码获取药品信息
// @Description 从药品基础库查找条形码对应的药品
// @Tags medicine
// @Accept json
// @Produce json
// @Param barcode query string true "条形码"
// @Security Bearer
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Failure 404 {object} response.Response "药品不存在"
// @Success 200 {object} response.Response{data=entity.Medicine}
// @Router /medicines/barcode [get]
func (h *MedicineHandler) GetMedicineByBarcode(c *gin.Context) {
	barcode := c.Query("barcode")
	if barcode == "" {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "条形码不能为空")
		return
	}

	medicine, err := h.medicineService.FindMedicineByBarcode(barcode)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineNotFound, "未找到对应药品")
		return
	}

	response.Success(c, medicine)
}

// AddMedicine 添加药品
// @Summary 添加药品到家庭药箱
// @Description 添加新的药品记录
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param request body request.AddMedicineRequest true "药品信息"
// @Success 200 {object} response.Response{data=entity.UserMedicine}
// @Router /family/{family_id}/medicines [post]
func (h *MedicineHandler) AddMedicine(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	var req request.AddMedicineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的请求参数: "+err.Error())
		return
	}

	medicine, err := h.medicineService.AddMedicine(&req, uint(familyID))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineCreateFailed, "添加药品失败: "+err.Error())
		return
	}

	response.Success(c, medicine)
}

// UpdateMedicine 更新药品信息
// @Summary 更新药品信息
// @Description 更新已有药品的信息
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param medicine_id path uint true "药品ID"
// @Param request body request.UpdateMedicineRequest true "更新内容"
// @Success 200 {object} response.Response
// @Router /family/{family_id}/medicines/{medicine_id} [put]
func (h *MedicineHandler) UpdateMedicine(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	medicineIDStr := c.Param("medicine_id")
	medicineID, err := strconv.ParseUint(medicineIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的药品ID")
		return
	}

	var req request.UpdateMedicineRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的请求参数: "+err.Error())
		return
	}

	if err := h.medicineService.UpdateMedicine(uint(medicineID), &req, uint(familyID)); err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineUpdateFailed, "更新药品失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteMedicine 删除药品
// @Summary 删除药品
// @Description 删除指定药品(软删除)
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param medicine_id path uint true "药品ID"
// @Success 200 {object} response.Response
// @Router /family/{family_id}/medicines/{medicine_id} [delete]
func (h *MedicineHandler) DeleteMedicine(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	medicineIDStr := c.Param("medicine_id")
	medicineID, err := strconv.ParseUint(medicineIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的药品ID")
		return
	}

	if err := h.medicineService.DeleteMedicine(uint(medicineID), uint(familyID)); err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineDeleteFailed, "删除药品失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}

// GetMedicineDetail 获取药品详情
// @Summary 获取药品详情
// @Description 获取指定药品的详细信息
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param medicine_id path uint true "药品ID"
// @Success 200 {object} response.Response{data=entity.UserMedicine}
// @Router /family/{family_id}/medicines/{medicine_id} [get]
func (h *MedicineHandler) GetMedicineDetail(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	medicineIDStr := c.Param("medicine_id")
	medicineID, err := strconv.ParseUint(medicineIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的药品ID")
		return
	}

	medicine, err := h.medicineService.GetMedicineByID(uint(medicineID), uint(familyID))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeMedicineNotFound, "药品不存在: "+err.Error())
		return
	}

	response.Success(c, medicine)
}

// GetMedicineList 获取药品列表
// @Summary 获取家庭药品列表
// @Description 获取家庭的药品列表,支持多条件筛选
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param location_id query uint false "位置ID"
// @Param member_id query uint false "成员ID"
// @Param status query int false "状态: 1正常 2即将过期 3已过期"
// @Param keyword query string false "搜索关键词"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} response.Response{data=object{list=[]entity.UserMedicine,total=int64,page=int,page_size=int}}
// @Router /family/{family_id}/medicines [get]
func (h *MedicineHandler) GetMedicineList(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	var req request.MedicineListRequest
	req.FamilyID = uint(familyID)

	// 解析查询参数
	if locationIDStr := c.Query("location_id"); locationIDStr != "" {
		locationID, err := strconv.ParseUint(locationIDStr, 10, 32)
		if err == nil {
			locationIDUint := uint(locationID)
			req.LocationID = &locationIDUint
		}
	}

	if memberIDStr := c.Query("member_id"); memberIDStr != "" {
		memberID, err := strconv.ParseUint(memberIDStr, 10, 32)
		if err == nil {
			memberIDUint := uint(memberID)
			req.MemberID = &memberIDUint
		}
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status, err := strconv.ParseInt(statusStr, 10, 8)
		if err == nil {
			statusInt8 := int8(status)
			req.Status = &statusInt8
		}
	}

	req.Keyword = c.Query("keyword")

	// 分页参数
	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	if page <= 0 {
		page = 1
	}
	req.Page = page

	pageSizeStr := c.DefaultQuery("page_size", "20")
	pageSize, _ := strconv.Atoi(pageSizeStr)
	if pageSize <= 0 {
		pageSize = 20
	}
	req.PageSize = pageSize

	medicines, total, err := h.medicineService.GetMedicineList(&req)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "获取药品列表失败: "+err.Error())
		return
	}

	response.Success(c, gin.H{
		"list":      medicines,
		"total":     total,
		"page":      req.Page,
		"page_size": req.PageSize,
	})
}

// GetExpiringMedicines 获取即将过期的药品
// @Summary 获取即将过期的药品
// @Description 获取指定天数内即将过期的药品列表
// @Tags medicine
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param days query int false "天数" default(30)
// @Success 200 {object} response.Response{data=[]entity.UserMedicine}
// @Router /family/{family_id}/medicines/expiring [get]
func (h *MedicineHandler) GetExpiringMedicines(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		days = 30
	}

	medicines, err := h.medicineService.GetExpiringMedicines(uint(familyID), days)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "获取过期药品失败: "+err.Error())
		return
	}

	response.Success(c, medicines)
}
