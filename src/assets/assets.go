package assets

import (
	"embed"
	"io"

	resource "github.com/quasilyte/ebitengine-resource"
)

//go:embed all:_data
var gameAssets embed.FS

const (
	SoundGroupEffect uint = iota
	SoundGroupMusic
)

func MakeOpenAssetFunc() func(path string) io.ReadCloser {
	return func(path string) io.ReadCloser {
		f, err := gameAssets.Open("_data/" + path)
		if err != nil {
			panic(err)
		}
		return f
	}
}

func RegisterResources(loader *resource.Loader) {
	registerImageResources(loader)
	registerAudioResources(loader)
	registerShaderResources(loader)
}

func VolumeMultiplier(level int) float64 {
	switch level {
	case 1:
		return 0.01
	case 2:
		return 0.15
	case 3:
		return 0.45
	case 4:
		return 0.8
	case 5:
		return 1.0
	default:
		return 0
	}
}
