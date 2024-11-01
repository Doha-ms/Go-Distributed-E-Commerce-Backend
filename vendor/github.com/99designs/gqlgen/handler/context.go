package handler

import "context"

type key string

const (
	initpayload key = "ws_initpayload_context"
)

type InitPayload map[string]interface{}

func (payload InitPayload) GetString(key string) string {
	if payload == nil {
		return ""
	}

	if value, ok := payload[key]; ok {
		res, _ := value.(string)
		return res
	}

	return ""
}

func (payload InitPayload) Authorization() string {
	if value := payload.GetString("Authorization"); value != "" {
		return value
	}

	if value := payload.GetString("authorization"); value != "" {
		return value
	}

	return ""
}

func withInitPayload(ctx context.Context, payload InitPayload) context.Context {
	return context.WithValue(ctx, initpayload, payload)
}

func GetInitPayload(ctx context.Context) InitPayload {
	payload, ok := ctx.Value(initpayload).(InitPayload)
	if !ok {
		return nil
	}

	return payload
}
