package notifications

func MarshalNotificationBodyForTest() func(any) ([]byte, error) {
	return marshalNotificationBody
}

func SetMarshalNotificationBodyForTest(fn func(any) ([]byte, error)) {
	marshalNotificationBody = fn
}
