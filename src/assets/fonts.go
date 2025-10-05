package assets

import (
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/quasilyte/bitsweetfont"
)

var (
	font1 = bitsweetfont.New1_3()

	FontTiny = text.NewGoXFace(bitsweetfont.New1())
	Font2    = text.NewGoXFace(bitsweetfont.Scale(font1, 2))
	Font3    = text.NewGoXFace(bitsweetfont.Scale(font1, 3))
	Font1    = text.NewGoXFace(font1)
)
