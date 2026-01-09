// api/location.js - 位置相关API
const request = require('../utils/request.js')

/**
 * 获取位置列表
 * @param {number} familyId - 家庭ID
 * @param {number} parentId - 父位置ID
 */
function getLocationList(familyId, parentId) {
  const params = parentId ? { parent_id: parentId } : {}
  return request.get(`/family/${familyId}/locations`, params)
}

/**
 * 获取位置树
 * @param {number} familyId - 家庭ID
 */
function getLocationTree(familyId) {
  return request.get(`/family/${familyId}/locations/tree`)
}

/**
 * 创建位置
 * @param {number} familyId - 家庭ID
 * @param {Object} data - 位置信息
 */
function createLocation(familyId, data) {
  return request.post(`/family/${familyId}/locations`, data)
}

/**
 * 获取位置详情
 * @param {number} familyId - 家庭ID
 * @param {number} locationId - 位置ID
 */
function getLocationDetail(familyId, locationId) {
  return request.get(`/family/${familyId}/locations/${locationId}`)
}

/**
 * 更新位置
 * @param {number} familyId - 家庭ID
 * @param {number} locationId - 位置ID
 * @param {Object} data - 位置信息
 */
function updateLocation(familyId, locationId, data) {
  return request.put(`/family/${familyId}/locations/${locationId}`, data)
}

/**
 * 删除位置
 * @param {number} familyId - 家庭ID
 * @param {number} locationId - 位置ID
 */
function deleteLocation(familyId, locationId) {
  return request.delete(`/family/${familyId}/locations/${locationId}`)
}

module.exports = {
  getLocationList,
  getLocationTree,
  createLocation,
  getLocationDetail,
  updateLocation,
  deleteLocation
}
