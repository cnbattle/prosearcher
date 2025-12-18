import service from '@/utils/request'

export const postAiPPLX = (data) => {
  return service({
    url: '/ai/pplx',
    method: 'post',
    data,
    donNotShowLoading: true,
  })
}

export const genMessage = (data) => {
  return service({
    url: '/ai/genMessage',
    method: 'post',
    data
  })
}

export const requestAnalyzeText = (data) => {
  return service({
    url: '/ai/analyzeText',
    method: 'post',
    data
  })
}


export const requestHighlights = (data) => {
  return service({
    url: '/ai/highlights',
    method: 'post',
    data
  })
}
