import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'

const serviceDownload = axios.create({
  baseURL: import.meta.env.VITE_BASE_API,
  timeout: 180000,
  responseType: 'blob', 
})

// HTTP request interceptor
serviceDownload.interceptors.request.use(
  config => {
    const userStore = useUserStore()
    config.headers = {
      'x-token': userStore.token,
      'x-user-id': userStore.userInfo.ID,
      // ...config.headers
    }
    return config
  },
  error => {
    ElMessage({
      showClose: true,
      message: error.message, // Use error.message for the error text
      type: 'error'
    })
    return Promise.reject(error)
  }
)

export default serviceDownload
