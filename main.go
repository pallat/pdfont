package main

import (
	"bytes"
	_ "embed"
	"log"

	"github.com/signintech/gopdf"
)

//go:embed super_kindly.ttf
var myFont []byte

func main() {
	pdf := gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	err := pdf.AddTTFFontByReader("super_kindly", bytes.NewReader(myFont))
	if err != nil {
		log.Print(err.Error())
		return
	}

	err = pdf.SetFont("super_kindly", "", 14)
	if err != nil {
		log.Print(err.Error())
		return
	}
	pdf.Cell(nil, "test pdf")
	pdf.WritePdf("hello.pdf")

}
