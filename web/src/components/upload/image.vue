<template>
  <div>
    <el-upload
      :action="`${path}/fileUploadAndDownload/upload?noSave=${noSave}`"
      :show-file-list="false"
      :on-success="handleImageSuccess"
      :before-upload="beforeImageUpload"
      :multiple="false"
    >
      <el-button type="primary">Upload</el-button>
    </el-upload>
  </div>
</template>

<script setup>
import ImageCompress from '@/utils/image'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'

// Define component options
defineOptions({
  name: 'UploadImage',
})

// Emit event on success
const emit = defineEmits(['on-success'])

// Define component props
const props = defineProps({
  imageUrl: {
    type: String,
    default: ''
  },
  fileSize: {
    type: Number,
    default: 2048 // 2MB, compress if exceeds
  },
  maxWH: {
    type: Number,
    default: 1920 // Maximum width and height of the image
  },
  noSave: {
    type: String,
    default: '0' // Whether to save to database 0: save, 1: do not save
  }
})
const noSave = ref(props.noSave)

// Base API path
const path = ref(import.meta.env.VITE_BASE_API)

// Use user store from Pinia
const userStore = useUserStore()

// Function to check file before upload
const beforeImageUpload = (file) => {
  const isJPG = file.type === 'image/jpeg'
  const isPng = file.type === 'image/png'
  if (!isJPG && !isPng) {
    ElMessage.error('Avatar image can only be in JPG or PNG format!')
    return false
  }

  const isRightSize = file.size / 1024 < props.fileSize
  if (!isRightSize) {
    // Compress the image
    const compress = new ImageCompress(file, props.fileSize, props.maxWH)
    return compress.compress()
  }
  return isRightSize
}

// Function to handle successful image upload
const handleImageSuccess = (res) => {
  const { data } = res
  if (data.file) {
    emit('on-success', data.file.url)
  }
}

</script>

<style lang="scss" scoped>
.image-uploader {
  border: 1px dashed #d9d9d9;
  width: 180px;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
}
.image-uploader:hover {
  border-color: #409eff;
}
.image-uploader-icon {
  font-size: 28px;
  color: #8c939d;
  width: 178px;
  height: 178px;
  line-height: 178px;
  text-align: center;
}
.image {
  width: 178px;
  height: 178px;
  display: block;
}
</style>