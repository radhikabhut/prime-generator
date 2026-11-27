package cli

import (
	"io"
	"os"
	"prime-generator/handler"
)

type CLI struct {
	handler *handler.Handler
	in      io.Reader
	out     io.Writer
}

func NewCLI(h *handler.Handler) *CLI {
	return &CLI{
		handler: h,
		in:      os.Stdin,
		out:     os.Stdout,
	}
}

// SetIO allows customizing input and output streams (useful for testing).
func (c *CLI) SetIO(in io.Reader, out io.Writer) {
	c.in = in
	c.out = out
}
