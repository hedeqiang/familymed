// api/medicine.js - 药品相关API
const request = require('../utils/request.js')

/**
 * OCR识别药品
 * @param {string} filePath - 图片路径
 */
function recognizeMedicine(filePath) {
  return request.upload('/medicines/recognize', filePath, {
    name: 'image',
    showLoading: true
  })
}

/**
 * 搜索药品库
 * @param {string} keyword - 关键词
 * @param {number} limit - 返回数量
 */
function searchMedicine(keyword, limit = 10) {
  return request.get('/medicines/search', {
    keyword,
    limit
  })
}

/**
 * 根据条形码查询药品
 * @param {string} barcode - 条形码
 */
function getMedicineByBarcode(barcode) {
  return request.get('/medicines/barcode', { barcode })
}

/**
 * 获取家庭药品列表
 * @param {number} familyId - 家庭ID
 * @param {Object} params - 查询参数
 */
function getMedicineList(familyId, params = {}) {
  const {
    locationId,
    memberId,
    status,
    keyword,
    page = 1,
    pageSize = 20
  } = params

  return request.get(`/family/${familyId}/medicines`, {
    location_id: locationId,
    member_id: memberId,
    status,
    keyword,
    page,
    page_size: pageSize
  })
}

/**
 * 获取即将过期的药品
 * @param {number} familyId - 家庭ID
 * @param {number} days - 天数
 */
function getExpiringMedicines(familyId, days = 30) {
  return request.get(`/family/${familyId}/medicines/expiring`, { days })
}

/**
 * 添加药品
 * @param {number} familyId - 家庭ID
 * @param {Object} data - 药品信息
 */
function addMedicine(familyId, data) {
  return request.post(`/family/${familyId}/medicines`, data)
}

/**
 * 获取药品详情
 * @param {number} familyId - 家庭ID
 * @param {number} medicineId - 药品ID
 */
function getMedicineDetail(familyId, medicineId) {
  return request.get(`/family/${familyId}/medicines/${medicineId}`)
}

/**
 * 更新药品
 * @param {number} familyId - 家庭ID
 * @param {number} medicineId - 药品ID
 * @param {Object} data - 药品信息
 */
function updateMedicine(familyId, medicineId, data) {
  return request.put(`/family/${familyId}/medicines/${medicineId}`, data)
}

/**
 * 删除药品
 * @param {number} familyId - 家庭ID
 * @param {number} medicineId - 药品ID
 */
function deleteMedicine(familyId, medicineId) {
  return request.delete(`/family/${familyId}/medicines/${medicineId}`)
}

module.exports = {
  recognizeMedicine,
  searchMedicine,
  getMedicineByBarcode,
  getMedicineList,
  getExpiringMedicines,
  addMedicine,
  getMedicineDetail,
  updateMedicine,
  deleteMedicine
}
