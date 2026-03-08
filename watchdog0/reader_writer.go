package main

import (
	"fmt"
	"os"
)

//defines an io.Reader from stdin
type StdReader struct {}
//defines an io.Writer to stdout
type StdWriter struct {}

func (stdReader *StdReader) Read(b []byte) (int, error){
	fmt.Print("-> ")
	return os.Stdin.Read(b)
}
func (stdWriter *StdWriter) Write(b []byte) (int, error){
	fmt.Print("out-> ")
	return os.Stdout.Write(b)
}

func _main(){
	// do stuff with ther reader and writer.
}
