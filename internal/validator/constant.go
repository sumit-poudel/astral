package validator

const MAX_UPLOAD_SIZE = 5 << 20                         // 5 MB
const MAX_FORM_SIZE = (2 * MAX_UPLOAD_SIZE) + (1 << 20) // two 5 MB files + multipart overhead
