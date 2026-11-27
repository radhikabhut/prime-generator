package view

import "prime-generator/handler"

type View struct {
	handler *handler.Handler
}

func NewView(handler *handler.Handler) *View {
	return &View{
		handler: handler,
	}
}
