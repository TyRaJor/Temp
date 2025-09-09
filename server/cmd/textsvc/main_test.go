package main

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	textv1 "github.com/example/textsvc/proto/gen/go/proto/text/v1"
	"github.com/stretchr/testify/assert"
)

func TestTransform(t *testing.T) {
	server := &textServer{}
	ctx := context.Background()

	// 测试用例表
	testCases := []struct {
		name     string
		input    string
		operation textv1.Operation
		expected string
	}{
		{
			name:     "Uppercase transformation",
			input:    "hello world",
			operation: textv1.Operation_OPERATION_UPPERCASE,
			expected: "HELLO WORLD",
		},
		{
			name:     "Lowercase transformation",
			input:    "HELLO WORLD",
			operation: textv1.Operation_OPERATION_LOWERCASE,
			expected: "hello world",
		},
		{
			name:     "Reverse transformation",
			input:    "hello",
			operation: textv1.Operation_OPERATION_REVERSE,
			expected: "olleh",
		},
		{
			name:     "Reverse transformation with Chinese",
			input:    "你好世界",
			operation: textv1.Operation_OPERATION_REVERSE,
			expected: "界世好你",
		},
		{
			name:     "Unspecified operation (no-op)",
			input:    "Hello World",
			operation: textv1.Operation_OPERATION_UNSPECIFIED,
			expected: "Hello World",
		},
		{
			name:     "Empty string",
			input:    "",
			operation: textv1.Operation_OPERATION_UPPERCASE,
			expected: "",
		},
	}

	// 运行每个测试用例
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 创建请求
			req := connect.NewRequest(&textv1.TransformRequest{
				Text:      tc.input,
				Operation: tc.operation,
			})

			// 调用被测试的方法
			resp, err := server.Transform(ctx, req)

			// 验证结果
			assert.NoError(t, err)
			assert.NotNil(t, resp)
			assert.Equal(t, tc.expected, resp.Msg.Text)
		})
	}
}