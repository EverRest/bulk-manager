package rabbitmq

import "m-bulk-manager-go/internal/application/dto"

func MarshalInformMessageForTest() func(dto.InformMessage) ([]byte, error) {
	return marshalInformMessage
}

func SetMarshalInformMessageForTest(fn func(dto.InformMessage) ([]byte, error)) {
	marshalInformMessage = fn
}
