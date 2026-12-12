import type { Dictionary } from '../types'

const zhTW: Dictionary = {
  brand: {
    name: '書月閣',
  },
  common: {
    cancel: '取消',
    submit: '送出',
    logout: '登出',
    language: '語言',
  },
  errors: {
    generic: '發生錯誤，請再試一次。',
    invalidRequest: '請求格式不正確。',
    network: '無法連線到伺服器。',
  },
  login: {
    title: '歡迎回來',
    subtitle: '登入後，從上次停下的地方繼續寫。',
    username: '帳號',
    password: '密碼',
    submit: '登入',
    submitting: '登入中...',
    success: '登入成功',
    invalidCredentials: '帳號或密碼錯誤。',
    footnote: '一個安靜寫小說的地方。',
  },
  sidebar: {
    tagline: '寫作工作室',
    nav: {
      home: '首頁',
    },
  },
  home: {
    kicker: '首頁',
    title: '今晚，寫下一頁。',
    subtitle: '你的故事、章節與草稿，都在這裡。',
    novelsTitle: '我的小說',
    novelsBody: '你的小說會列在這裡。',
    chaptersTitle: '最近的章節',
    chaptersBody: '從上次停下的地方繼續。',
  },
  pager: {
    range: '第 {from}–{to} 筆，共 {total} 筆',
    prev: '‹ 上一頁',
    next: '下一頁 ›',
    first: '第一頁',
    last: '最後一頁',
    page: '第 {page} / {pages} 頁',
  },
  notification: {
    closeError: '關閉錯誤訊息',
    closeSuccess: '關閉成功訊息',
  },
}

export default zhTW
