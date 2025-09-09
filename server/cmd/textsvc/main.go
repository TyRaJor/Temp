package main


import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"unicode"

	"connectrpc.com/connect"
	"github.com/rs/cors"
	textv1 "github.com/example/textsvc/proto/gen/go/proto/text/v1"
	textv1connect "github.com/example/textsvc/proto/gen/go/proto/text/v1/textv1connect"
	
)

type textServer struct{}

func (s *textServer) Transform(ctx context.Context, req *connect.Request[textv1.TransformRequest]) (*connect.Response[textv1.TransformResponse], error) {
	input := req.Msg.GetText()
	switch req.Msg.GetOperation() {
	case textv1.Operation_OPERATION_UPPERCASE:
		input = strings.ToUpper(input)
	case textv1.Operation_OPERATION_LOWERCASE:
		input = strings.ToLower(input)
	case textv1.Operation_OPERATION_REVERSE:
		runes := []rune(input)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		input = string(runes)
	case 4: // OPERATION_TITLECASE (手动添加，因为proto代码未重新生成)
		words := strings.Fields(input)
		for i, word := range words {
			if len(word) > 0 {
				firstRune := []rune(word)[0]
				restRunes := []rune(word)[1:]
				words[i] = string(unicode.ToUpper(firstRune)) + string(restRunes)
			}
		}
		input = strings.Join(words, " ")
	default:
		// no-op
	}
	res := connect.NewResponse(&textv1.TransformResponse{Text: input})
	return res, nil
}

func main() {
	addr := ":8080"
	if v := os.Getenv("PORT"); v != "" {
		addr = ":" + v
	}

	mux := http.NewServeMux()

	// 使用生成的 Connect 处理器（支持 Connect、gRPC、gRPC-Web + JSON/Protobuf）
	path, handler := textv1connect.NewTextServiceHandler(&textServer{})
	mux.Handle(path, handler)

	// 简单 CORS 允许前端本地端口访问
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, c.Handler(mux)); err != nil {
		log.Fatal(err)
	}
}
