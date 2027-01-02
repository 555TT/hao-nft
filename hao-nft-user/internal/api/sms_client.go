package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hao-nft-user/conf"
	"net/http"

	"github.com/gin-gonic/gin"
)

type sendSMSRequest struct {
	Telephone string `json:"telephone" binding:"required"`
	Captcha   string `json:"captcha" binding:"required"`
}

func SendSms(ctx *gin.Context, telephone string, captcha string) error {
	body, err := json.Marshal(sendSMSRequest{
		Telephone: telephone,
		Captcha:   captcha,
	})
	if err != nil {
		return err
	}
	smsClinet, err := conf.LoadSmsClinet()
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		smsClinet.Config.BaseURL+"/mock/sms/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Access-Key", smsClinet.Config.AccessKey)
	resp, err := smsClinet.Clinet.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send SMS, status code: %d", resp.StatusCode)
	}
	defer resp.Body.Close()
	return nil
}
