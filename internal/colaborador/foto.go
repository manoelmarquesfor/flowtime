package colaborador

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png" // registra o PNG no image.Decode
	"net/http"
	"strings"

	"github.com/manoelmarquesfor/flowtime/internal/errs"
)

const (
	// O front reduz a foto para 256x256 antes de enviar; os limites daqui só barram o que não veio dele.
	tamanhoMaximoFoto  = 100 * 1024
	dimensaoMaximaFoto = 512
	qualidadeJPEG      = 85
)

// processarFoto valida a foto em base64 e a devolve recodificada em JPEG.
// Recodificar garante o formato servido e descarta metadados, como a localização GPS do EXIF.
func processarFoto(fotoBase64 string) ([]byte, error) {
	fotoBase64 = strings.TrimSpace(fotoBase64)
	if fotoBase64 == "" {
		return nil, errs.NewValidationError("Foto obrigatória")
	}

	// Aceita também o formato data URL, que é o que o canvas do navegador gera.
	if _, dados, ok := strings.Cut(fotoBase64, ";base64,"); ok && strings.HasPrefix(fotoBase64, "data:") {
		fotoBase64 = dados
	}

	if base64.StdEncoding.DecodedLen(len(fotoBase64)) > tamanhoMaximoFoto {
		return nil, errs.NewValidationError(fmt.Sprintf("Foto deve ter no máximo %d KB", tamanhoMaximoFoto/1024))
	}

	dados, err := base64.StdEncoding.DecodeString(fotoBase64)
	if err != nil {
		return nil, errs.NewValidationError("Foto em base64 inválida")
	}

	tipo := http.DetectContentType(dados)
	if tipo != "image/jpeg" && tipo != "image/png" {
		return nil, errs.NewValidationError("Foto deve ser JPEG ou PNG")
	}

	// Lê só o cabeçalho antes de decodificar, para não alocar a memória de uma imagem gigante.
	config, _, err := image.DecodeConfig(bytes.NewReader(dados))
	if err != nil {
		return nil, errs.NewValidationError("Foto inválida")
	}

	if config.Width > dimensaoMaximaFoto || config.Height > dimensaoMaximaFoto {
		return nil, errs.NewValidationError(fmt.Sprintf("Foto deve ter no máximo %dx%d pixels", dimensaoMaximaFoto, dimensaoMaximaFoto))
	}

	img, _, err := image.Decode(bytes.NewReader(dados))
	if err != nil {
		return nil, errs.NewValidationError("Foto inválida")
	}

	// JPEG não tem transparência: sem o fundo branco, as áreas transparentes de um PNG ficariam pretas.
	fundo := image.NewRGBA(img.Bounds())
	draw.Draw(fundo, fundo.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(fundo, fundo.Bounds(), img, img.Bounds().Min, draw.Over)

	var saida bytes.Buffer
	if err := jpeg.Encode(&saida, fundo, &jpeg.Options{Quality: qualidadeJPEG}); err != nil {
		return nil, errs.NewInternalError("Erro ao gravar a foto: " + err.Error())
	}

	return saida.Bytes(), nil
}
