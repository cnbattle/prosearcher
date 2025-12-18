<template>
  <div>
    <div class="grid w-full grid-cols-12 gap-2">
      <div class="h-full col-span-3">
        <div class="box-border w-full h-full px-4 py-8 bg-white rounded-lg shadow-lg">
          <div class="px-6 text-center bg-white user-card shrink-0">
            <div class="flex justify-center">
              <SelectImage
                v-model="userStore.userInfo.headerImg"
                file-type="image"
              />
            </div>
            <div class="py-6 text-center">
              <p
                v-if="!editFlag"
                class="flex items-center justify-center gap-4 text-3xl"
              >
                {{ userStore.userInfo.nickName }}
                <el-icon
                  class="text-sm cursor-pointer"
                  color="#66b1ff"
                  @click="openEdit"
                >
                  <edit />
                </el-icon>
              </p>
              <p
                v-if="editFlag"
                class="flex items-center justify-center gap-4"
              >
                <el-input v-model="nickName" />
                <el-icon
                  class="cursor-pointer"
                  color="#67c23a"
                  @click="enterEdit"
                >
                  <check />
                </el-icon>
                <el-icon
                  class="cursor-pointer"
                  color="#f23c3c"
                  @click="closeEdit"
                >
                  <close />
                </el-icon>
              </p>
            </div>
            <div class="w-full h-full text-left">
              <div class="flex justify-center">
                <el-button @click="showPassword = true">Change Password</el-button>
              </div>
              <!-- <ul class="inline-block w-full h-full">
                <li class="flex items-center info-list">
                    <el-icon>
                      <Message />
                    </el-icon>
                    <div class="ml-2">
                      {{ userStore.userInfo.email }}
                    </div>
                  </li>
              </ul> -->
              <!-- <el-row :gutter="20"> -->
                <!-- <el-col class="mb-2" :xs="24" :sm="24" :md="24" :lg="24" :xl="8">
                  <el-button @click="changeEmailFlag = true">Modify Email</el-button>
                </el-col> -->
                <!-- <el-col class="mb-2" :xs="24" :sm="24" :md="24" :lg="24" :xl="8">
                </el-col> -->
              <!-- </el-row>               -->
            </div>
          </div>
        </div>
      </div>
      <div class="col-span-9">
        <div class="box-border h-full px-4 py-8 bg-white rounded-lg shadow-lg">
          <el-form :model="formData" ref="elFormRef" label-position="right" label-width="140px">
            <el-form-item label="Email Signature:" prop="emailSignature">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.emailSignature"  />
            </el-form-item>
            <el-form-item label="Education:" prop="education">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.education"  />
            </el-form-item>
            <el-form-item label="Work Experience:" prop="workExperience">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.workExperience" />
            </el-form-item>
            <el-form-item label="Family:" prop="family">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.family" />
            </el-form-item>
            <el-form-item label="Hobbies:" prop="hobbies">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.hobbies" />
            </el-form-item>
            <el-form-item label="Other:" prop="other">
              <el-input type="textarea" :autosize="{ minRows: 3, maxRows: 6 }" v-model="formData.other" />
            </el-form-item>
            <el-form-item>
            <el-button type="primary" @click="save">Save</el-button>
        </el-form-item>
      </el-form>
        </div>
      </div>
    </div>

    <el-dialog
      v-model="showPassword"
      title="Modify Password"
      width="600px"
      @close="clearPassword"
    >
      <el-form
        ref="modifyPwdForm"
        :model="pwdModify"
        :rules="rules"
        label-width="140px"
      >
        <el-form-item
          :minlength="6"
          label="Current Password"
          prop="password"
        >
          <el-input
            v-model="pwdModify.password"
            show-password
          />
        </el-form-item>
        <el-form-item
          :minlength="6"
          label="New Password"
          prop="newPassword"
        >
          <el-input
            v-model="pwdModify.newPassword"
            show-password
          />
        </el-form-item>
        <el-form-item
          :minlength="6"
          label="Confirm Password"
          prop="confirmPassword"
        >
          <el-input
            v-model="pwdModify.confirmPassword"
            show-password
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="showPassword = false">Cancel</el-button>
          <el-button
            type="primary"
            @click="savePassword"
          >Confirm</el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog
      v-model="changePhoneFlag"
      title="Bind Mobile Phone"
      width="600px"
    >
      <el-form :model="phoneForm">
        <el-form-item
          label="Mobile Number"
          label-width="120px"
        >
          <el-input
            v-model="phoneForm.phone"
            placeholder="Please enter your mobile number"
            autocomplete="off"
          />
        </el-form-item>
        <el-form-item
          label="Verification Code"
          label-width="120px"
        >
          <div class="flex w-full gap-4">
            <el-input
              v-model="phoneForm.code"
              class="flex-1"
              autocomplete="off"
              placeholder="Please enter the verification code received on your mobile"
              style="width:300px"
            />
            <el-button
              type="primary"
              :disabled="time>0"
              @click="getCode"
            >{{ time>0?`(${time}s) Retry after`:'Get Verification Code' }}</el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="closeChangePhone">Cancel</el-button>
          <el-button
            type="primary"
            @click="changePhone"
          >Change</el-button>
        </span>
      </template>
    </el-dialog>

    <el-dialog
      v-model="changeEmailFlag"
      title="Change Email"
      width="600px"
    >
      <el-form :model="emailForm">
        <el-form-item
          label="Email"
          label-width="120px"
        >
          <el-input
            v-model="emailForm.email"
            placeholder="Please enter your email"
            autocomplete="off"
          />
        </el-form-item>
        <el-form-item
          label="Verification Code"
          label-width="120px"
        >
          <div class="flex w-full gap-4">
            <el-input
              v-model="emailForm.code"
              class="flex-1"
              placeholder="Please enter the verification code received by email"
              autocomplete="off"
              style="width:300px"
            />
            <el-button
              type="primary"
              :disabled="emailTime>0"
              @click="getEmailCode"
            >{{ emailTime>0?`(${emailTime}s) Retry after`:'Get Verification Code' }}</el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="closeChangeEmail">Cancel</el-button>
          <el-button
            type="primary"
            @click="changeEmail"
          >Change</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { setSelfInfo, updateUserInfo, changePassword } from '@/api/user.js'
import { reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import SelectImage from '@/components/selectImage/selectImage.vue'

defineOptions({
  name: 'Person',
})

const rules = reactive({
  password: [
    { required: true, message: 'Please enter the password', trigger: 'blur' },
    { min: 6, message: 'Minimum 6 characters', trigger: 'blur' },
  ],
  newPassword: [
    { required: true, message: 'Please enter the new password', trigger: 'blur' },
    { min: 6, message: 'Minimum 6 characters', trigger: 'blur' },
  ],
  confirmPassword: [
    { required: true, message: 'Please enter the confirm password', trigger: 'blur' },
    { min: 6, message: 'Minimum 6 characters', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== pwdModify.value.newPassword) {
          callback(new Error('Passwords do not match'))
        } else {
          callback()
        }
      },
      trigger: 'blur',
    },
  ],
})

const userStore = useUserStore()
const modifyPwdForm = ref(null)
const showPassword = ref(false)
const pwdModify = ref({})
const nickName = ref('')
const editFlag = ref(false)
const savePassword = async() => {
  modifyPwdForm.value.validate((valid) => {
    if (valid) {
      changePassword({
        password: pwdModify.value.password,
        newPassword: pwdModify.value.newPassword,
      }).then((res) => {
        if (res.code === 0) {
          ElMessage.success('Password change successful!')
        }
        showPassword.value = false
      })
    } else {
      return false
    }
  })
}

const clearPassword = () => {
  pwdModify.value = {
    password: '',
    newPassword: '',
    confirmPassword: '',
  }
  modifyPwdForm.value.clearValidate()
}

watch(() => userStore.userInfo.headerImg, async(val) => {
  const res = await setSelfInfo({ headerImg: val })
  if (res.code === 0) {
    userStore.ResetUserInfo({ headerImg: val })
    ElMessage({
      type: 'success',
      message: 'Set up for success',
    })
  }
})

const openEdit = () => {
  nickName.value = userStore.userInfo.nickName
  editFlag.value = true
}

const closeEdit = () => {
  nickName.value = ''
  editFlag.value = false
}

const enterEdit = async() => {
  const res = await setSelfInfo({
    nickName: nickName.value
  })
  if (res.code === 0) {
    userStore.ResetUserInfo({ nickName: nickName.value })
    ElMessage({
      type: 'success',
      message: 'Set up for success',
    })
  }
  nickName.value = ''
  editFlag.value = false
}

const editIntroductionFlag = ref(false)

const openIntroductionEdit = () => {
  nickName.value = userStore.userInfo.introduction
  editIntroductionFlag.value = true
}

const closeIntroductionEdit = () => {
  nickName.value = ''
  editIntroductionFlag.value = false
}

const enterIntroductionEdit = async() => {
  const res = await setSelfInfo({
    introduction: nickName.value
  })
  if (res.code === 0) {
    userStore.ResetUserInfo({ introduction: nickName.value })
    ElMessage({
      type: 'success',
      message: 'Set up for success',
    })
  }
  nickName.value = ''
  editIntroductionFlag.value = false
}

const handleClick = (tab, event) => {
  console.log(tab, event)
}

const changePhoneFlag = ref(false)
const time = ref(0)
const phoneForm = reactive({
  phone: '',
  code: ''
})

const getCode = async() => {
  time.value = 60
  let timer = setInterval(() => {
    time.value--
    if (time.value <= 0) {
      clearInterval(timer)
      timer = null
    }
  }, 1000)
}

const closeChangePhone = () => {
  changePhoneFlag.value = false
  phoneForm.phone = ''
  phoneForm.code = ''
}

const changePhone = async() => {
  const res = await setSelfInfo({ phone: phoneForm.phone })
  if (res.code === 0) {
    ElMessage.success('Successfully modified')
    userStore.ResetUserInfo({ phone: phoneForm.phone })
    closeChangePhone()
  }
}

const changeEmailFlag = ref(false)
const emailTime = ref(0)
const emailForm = reactive({
  email: '',
  code: ''
})

const getEmailCode = async() => {
  emailTime.value = 60
  let timer = setInterval(() => {
    emailTime.value--
    if (emailTime.value <= 0) {
      clearInterval(timer)
      timer = null
    }
  }, 1000)
}

const closeChangeEmail = () => {
  changeEmailFlag.value = false
  emailForm.email = ''
  emailForm.code = ''
}

const changeEmail = async() => {
  const res = await setSelfInfo({ email: emailForm.email })
  if (res.code === 0) {
    ElMessage.success('Successfully modified')
    userStore.ResetUserInfo({ email: emailForm.email })
    closeChangeEmail()
  }
}

const init = ()=>{
  userStore.GetUserInfo().then(res =>{
    console.log('GetUserInfo',res.data.userInfo)
    let userInfo = res.data.userInfo
    formData.value = {
      emailSignature: userInfo.emailSignature,
      education: userInfo.education,
      workExperience: userInfo.workExperience,
      family: userInfo.family,
      hobbies: userInfo.hobbies,
      other: userInfo.other,
    }
  })
}
init()

const formData = ref({
    emailSignature: '',
    education: '',
    workExperience: '',
    family: '',
    hobbies: '',
    other: '',
})

const save = async() => {        
  const res = await updateUserInfo(formData.value)
  if (res.code === 0) {
    ElMessage({
      type: 'success',
      message: 'Successfully Saved'
    })
  }
}

</script>

<style lang="scss">
.borderd {
  @apply border-b-2 border-solid border-gray-100 border-t-0 border-r-0 border-l-0;
    &:last-child{
      @apply border-b-0;
    }
 }

.info-list{
  @apply w-full whitespace-nowrap overflow-hidden text-ellipsis py-3 text-lg text-gray-700
}

</style>
