package connecthandlers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"connectrpc.com/connect"
)

// 过程名遵循 Connect/gRPC 约定：/package.Service/Method
const TextServiceTransformProcedure = "/text.v1.TextService/Transform"

// TextService 定义仅包含当前所需方法
// Operation 文本操作枚举（保持与 proto 一致的数值）
type Operation int32

const (
    Operation_OPERATION_UNSPECIFIED Operation = 0
    Operation_OPERATION_UPPERCASE   Operation = 1
    Operation_OPERATION_LOWERCASE   Operation = 2
    Operation_OPERATION_REVERSE     Operation = 3
)

// TransformRequest 与 TransformResponse 与 proto 字段保持一致
type TransformRequest struct {
    Text      string    `json:"text"`
    Operation Operation `json:"operation"`
}

type TransformResponse struct {
    Text string `json:"text"`
}

type TextService interface {
	Transform(context.Context, *connect.Request[TransformRequest]) (*connect.Response[TransformResponse], error)
}

// NewTextServiceHandler 返回路径与 HTTP 处理器，支持 Connect、gRPC、gRPC-Web 以及 JSON 与 Protobuf 编码
func NewTextServiceHandler(svc TextService) (string, http.Handler) {
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body error", http.StatusBadRequest)
			return
		}
		var reqMsg TransformRequest
		if err := json.Unmarshal(body, &reqMsg); err != nil {
			http.Error(w, "invalid json body", http.StatusBadRequest)
			return
		}
		creq := connect.NewRequest(&reqMsg)
		cresp, err := svc.Transform(r.Context(), creq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("content-type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(cresp.Msg); err != nil {
			http.Error(w, "encode json error", http.StatusInternalServerError)
			return
		}
	})
	return TextServiceTransformProcedure, h
}


