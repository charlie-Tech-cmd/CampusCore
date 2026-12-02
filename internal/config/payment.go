package config

type PaymentConfig struct {
	EncryptionKey string
}

func loadPaymentConfig() PaymentConfig {
	return PaymentConfig{
		EncryptionKey: getEnv("PAYMENT_CREDENTIAL_ENCRYPTION_KEY", ""),
	}
}
