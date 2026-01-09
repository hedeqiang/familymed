// config/api.js - API 配置
const ENV = 'dev' // dev/prod

const API_CONFIG = {
  dev: {
    baseURL: 'http://localhost:8080/api/v1',
    timeout: 10000
  },
  prod: {
    baseURL: 'https://api.familymed.com/api/v1',
    timeout: 10000
  }
}

module.exports = API_CONFIG[ENV]
