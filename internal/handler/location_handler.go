package handler

import (
	"github.com/hedeqiang/familymed/internal/entity"
	"github.com/hedeqiang/familymed/internal/dto/request"

	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/service"
	"github.com/hedeqiang/familymed/pkg/response"
)

// LocationHandler 位置处理器
type LocationHandler struct {
	locationService service.LocationService
}

// NewLocationHandler 创建位置处理器
func NewLocationHandler() *LocationHandler {
	return &LocationHandler{
		locationService: service.NewLocationService(),
	}
}

// CreateLocation 创建位置
// @Summary 创建位置
// @Description 在家庭中创建新的位置
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param request body request.CreateLocationRequest true "位置信息"
// @Success 200 {object} response.Response{data=model.Location}
// @Router /api/v1/family/{family_id}/locations [post]
func (h *LocationHandler) CreateLocation(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	var req request.CreateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的请求参数: "+err.Error())
		return
	}

	location, err := h.locationService.CreateLocation(&req, uint(familyID))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "创建位置失败: "+err.Error())
		return
	}

	response.Success(c, location)
}

// UpdateLocation 更新位置
// @Summary 更新位置信息
// @Description 更新已有位置的信息
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param location_id path uint true "位置ID"
// @Param request body request.UpdateLocationRequest true "更新内容"
// @Success 200 {object} response.Response
// @Router /api/v1/family/{family_id}/locations/{location_id} [put]
func (h *LocationHandler) UpdateLocation(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	locationIDStr := c.Param("location_id")
	locationID, err := strconv.ParseUint(locationIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的位置ID")
		return
	}

	var req request.UpdateLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的请求参数: "+err.Error())
		return
	}

	if err := h.locationService.UpdateLocation(uint(locationID), &req, uint(familyID)); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "更新位置失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}

// DeleteLocation 删除位置
// @Summary 删除位置
// @Description 删除指定位置(不能有子位置)
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param location_id path uint true "位置ID"
// @Success 200 {object} response.Response
// @Router /api/v1/family/{family_id}/locations/{location_id} [delete]
func (h *LocationHandler) DeleteLocation(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	locationIDStr := c.Param("location_id")
	locationID, err := strconv.ParseUint(locationIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的位置ID")
		return
	}

	if err := h.locationService.DeleteLocation(uint(locationID), uint(familyID)); err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "删除位置失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}

// GetLocationDetail 获取位置详情
// @Summary 获取位置详情
// @Description 获取指定位置的详细信息
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param location_id path uint true "位置ID"
// @Success 200 {object} response.Response{data=model.Location}
// @Router /api/v1/family/{family_id}/locations/{location_id} [get]
func (h *LocationHandler) GetLocationDetail(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	locationIDStr := c.Param("location_id")
	locationID, err := strconv.ParseUint(locationIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的位置ID")
		return
	}

	location, err := h.locationService.GetLocationByID(uint(locationID), uint(familyID))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeNotFound, "位置不存在: "+err.Error())
		return
	}

	response.Success(c, location)
}

// GetLocationList 获取位置列表
// @Summary 获取家庭位置列表
// @Description 获取家庭的所有位置(平铺列表)
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Param parent_id query uint false "父位置ID(获取子位置)"
// @Success 200 {object} response.Response{data=[]entity.Location}
// @Router /api/v1/family/{family_id}/locations [get]
func (h *LocationHandler) GetLocationList(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	// 检查是否指定了父ID
	parentIDStr := c.Query("parent_id")
	var locations []entity.Location

	if parentIDStr == "" {
		// 获取所有位置
		locations, err = h.locationService.GetLocationsByFamilyID(uint(familyID))
	} else {
		// 获取指定父ID的子位置
		parentID, parseErr := strconv.ParseUint(parentIDStr, 10, 32)
		if parseErr != nil {
			response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的父位置ID")
			return
		}
		parentIDUint := uint(parentID)
		locations, err = h.locationService.GetLocationsByParentID(uint(familyID), &parentIDUint)
	}

	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "获取位置列表失败: "+err.Error())
		return
	}

	response.Success(c, locations)
}

// GetLocationTree 获取位置树
// @Summary 获取位置树形结构
// @Description 获取家庭的位置树形结构
// @Tags location
// @Accept json
// @Produce json
// @Param family_id path uint true "家庭ID"
// @Success 200 {object} response.Response{data=[]dto.LocationWithChildren}
// @Router /api/v1/family/{family_id}/locations/tree [get]
func (h *LocationHandler) GetLocationTree(c *gin.Context) {
	familyIDStr := c.Param("family_id")
	familyID, err := strconv.ParseUint(familyIDStr, 10, 32)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeInvalidParams, "无效的家庭ID")
		return
	}

	tree, err := h.locationService.GetLocationTree(uint(familyID))
	if err != nil {
		response.ErrorWithMsg(c, response.CodeServerError, "获取位置树失败: "+err.Error())
		return
	}

	response.Success(c, tree)
}
