package handler

type SendSMSRequest struct {
	Telephone string `json:"telephone" binding:"required"`
	Captcha   string `json:"captcha" binding:"required"`
}
