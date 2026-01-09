// api/auth.js - 认证相关API
const request = require('../utils/request.js')

/**
 * 微信登录
 * @param {string} code - 微信登录code
 */
function login(code) {
  return request.post('/auth/login', { code })
}

/**
 * 获取用户信息
 */
function getUserProfile() {
  return request.get('/user/profile')
}

/**
 * 更新用户信息
 * @param {Object} data - 用户信息
 */
function updateUserProfile(data) {
  return request.put('/user/profile', data)
}

module.exports = {
  login,
  getUserProfile,
  updateUserProfile
}
