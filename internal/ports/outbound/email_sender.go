package outbound

import "context"

type EmailSender interface {
	SendOTP(ctx context.Context, toEmail string, otp string) error
}
