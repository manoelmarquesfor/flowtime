package colaborador

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func pngBase64(t *testing.T, img image.Image) string {
	t.Helper()

	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}

	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestProcessarFotoRecusaInvalidas(t *testing.T) {
	casos := map[string]string{
		"vazia":         "  ",
		"base64 errado": "@@@@",
		"não é imagem":  base64.StdEncoding.EncodeToString([]byte("texto qualquer")),
		"maior que 512": pngBase64(t, image.NewRGBA(image.Rect(0, 0, 513, 10))),
		"maior que 100KB": base64.StdEncoding.EncodeToString(
			append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, tamanhoMaximoFoto)...)),
	}

	for nome, foto := range casos {
		t.Run(nome, func(t *testing.T) {
			if _, err := processarFoto(foto); err == nil {
				t.Fatal("esperava erro")
			}
		})
	}
}

func TestProcessarFotoRecodificaEmJPEGComFundoBranco(t *testing.T) {
	transparente := image.NewNRGBA(image.Rect(0, 0, 10, 10))

	for _, foto := range []string{pngBase64(t, transparente), "data:image/png;base64," + pngBase64(t, transparente)} {
		dados, err := processarFoto(foto)
		if err != nil {
			t.Fatal(err)
		}

		img, err := jpeg.Decode(bytes.NewReader(dados))
		if err != nil {
			t.Fatalf("saída não é JPEG: %v", err)
		}

		r, g, b, _ := img.At(5, 5).RGBA()
		branco := color.White

		br, bg, bb, _ := branco.RGBA()
		if r>>8 < br>>8-5 || g>>8 < bg>>8-5 || b>>8 < bb>>8-5 {
			t.Fatalf("área transparente deveria ficar branca, veio %d %d %d", r>>8, g>>8, b>>8)
		}
	}
}
