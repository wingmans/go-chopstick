package main

import "io"

type brokenReport struct{}

func (brokenReport) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
