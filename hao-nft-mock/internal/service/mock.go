package service

import "fmt"

func SendSMS(telephone, captcha string) error {
	fmt.Printf("Sending SMS to %s with captcha %s", telephone, captcha)
	return nil
}
